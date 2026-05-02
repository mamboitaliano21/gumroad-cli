package pages

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/antiwork/gumroad-cli/internal/api"
	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/antiwork/gumroad-cli/internal/config"
	"github.com/antiwork/gumroad-cli/internal/output"
	"github.com/spf13/cobra"
)

type sanitizeError struct {
	Tag    string `json:"tag"`
	Attr   string `json:"attr,omitempty"`
	Line   int    `json:"line"`
	Reason string `json:"reason"`
}

type sanitizeResponse struct {
	Success bool            `json:"success"`
	HTML    string          `json:"html"`
	Errors  []sanitizeError `json:"errors"`
	Message string          `json:"message"`
}

type previewState struct {
	mu                sync.RWMutex
	html              string
	errors            []sanitizeError
	mtime             time.Time
	revision          uint64
	productPermalinks string
}

func (s *previewState) snapshot() (string, []sanitizeError, uint64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.html, s.errors, s.revision
}

func (s *previewState) shouldRefresh(mtime time.Time) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return !mtime.Equal(s.mtime)
}

func (s *previewState) update(htmlBody string, errors []sanitizeError, mtime time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if mtime.Equal(s.mtime) {
		return false
	}
	s.mtime = mtime
	s.html = htmlBody
	s.errors = errors
	atomic.AddUint64(&s.revision, 1)
	return true
}

func newPreviewCmd() *cobra.Command {
	var port int
	var products string

	cmd := &cobra.Command{
		Use:   "preview <@file.html>",
		Short: "Hot-reload preview server with live sanitizer feedback",
		Long: `Watch an HTML file, POST it through the Gumroad sanitizer on every change,
and serve a wrapped chromeless preview at http://localhost:7373 with a sidebar
of any stripped tags or attributes. The killer feature for the LLM iteration
loop — every save shows you exactly what the production renderer will accept.

Pass --products <permalink>[,<permalink>...] to expand {{product.X}} and
{{seller.X}} tokens against real products in preview, matching what the
production renderer will do at /pg/<slug>. Without --products, tokens
resolve to empty strings and the preview shows the structural HTML only.`,
		Args: cmdutil.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)

			path := strings.TrimPrefix(args[0], "@")
			if path == "" {
				return cmdutil.UsageErrorf(c, "missing path; pass @file.html")
			}
			if _, err := os.Stat(path); err != nil {
				return fmt.Errorf("could not stat %s: %w", path, err)
			}

			token, err := config.Token()
			if err != nil {
				return err
			}
			client := cmdutil.NewAPIClient(opts, token)

			state := &previewState{productPermalinks: products}
			if err := refresh(client, path, state); err != nil {
				return err
			}

			ctx := opts.Context
			if ctx == nil {
				ctx = c.Context()
			}

			go watch(ctx, client, path, state, opts)

			mux := previewMux(state)

			server := &http.Server{
				Addr:              fmt.Sprintf(":%d", port),
				Handler:           mux,
				ReadHeaderTimeout: 5 * time.Second,
			}

			if err := output.Writef(opts.Out(), "✓ Watching %s\n✓ Serving http://localhost:%d (Ctrl+C to stop)\n", path, port); err != nil {
				return err
			}

			errCh := make(chan error, 1)
			go func() { errCh <- server.ListenAndServe() }()

			select {
			case <-ctx.Done():
				_ = server.Close()
				return nil
			case err := <-errCh:
				if errors.Is(err, http.ErrServerClosed) {
					return nil
				}
				return err
			}
		},
	}

	cmd.Flags().IntVar(&port, "port", 7373, "Local preview port")
	cmd.Flags().StringVar(&products, "products", "", "Comma-separated product permalinks for token interpolation")

	return cmd
}

func previewMux(state *previewState) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		htmlBody, errs, rev := state.snapshot()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(renderPreview(htmlBody, errs, rev)))
	})
	mux.HandleFunc("/revision", func(w http.ResponseWriter, r *http.Request) {
		_, _, rev := state.snapshot()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]uint64{"revision": rev})
	})
	return mux
}

func watch(ctx interface{ Done() <-chan struct{} }, client *api.Client, path string, state *previewState, opts cmdutil.Options) {
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := refresh(client, path, state); err != nil {
				_, _ = fmt.Fprintf(opts.Err(), "preview refresh error: %v\n", err)
			}
		}
	}
}

func refresh(client *api.Client, path string, state *previewState) error {
	stat, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !state.shouldRefresh(stat.ModTime()) {
		return nil
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	params := url.Values{}
	params.Set("content_html", string(body))
	params.Set("mode", "lossy")
	if state.productPermalinks != "" {
		params.Set("product_permalinks", state.productPermalinks)
	}
	raw, err := client.Post("/pages/sanitize", params)
	if err != nil {
		return err
	}
	var resp sanitizeResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf("could not parse sanitize response: %w", err)
	}
	state.update(resp.HTML, resp.Errors, stat.ModTime())
	return nil
}

func renderPreview(body string, errs []sanitizeError, revision uint64) string {
	sidebar := renderSidebar(errs)
	script := fmt.Sprintf(`
<script>
  (function () {
    const current = %d;
    setInterval(async () => {
      try {
        const r = await fetch('/revision', { cache: 'no-store' });
        const j = await r.json();
        if (j.revision !== current) location.reload();
      } catch (_) {}
    }, 800);
  })();
</script>`, revision)

	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>gumroad pages preview</title>
  <script src="https://cdn.tailwindcss.com"></script>
  <style>
    .gp-sidebar { position: fixed; top: 0; right: 0; bottom: 0; width: 320px; padding: 16px; overflow: auto;
                  background: #111; color: #eee; font: 12px/1.4 ui-monospace, SFMono-Regular, Menlo, monospace;
                  border-left: 1px solid #444; z-index: 999999; }
    .gp-sidebar h2 { font-weight: bold; margin-bottom: 8px; }
    .gp-error { padding: 6px 8px; margin-bottom: 6px; border-left: 2px solid #f59e0b; background: #1f1f1f; }
    .gp-empty { color: #4ade80; }
    .gp-canvas { margin-right: 320px; }
  </style>
</head>
<body>
<div class="gp-canvas">` + body + `</div>
<aside class="gp-sidebar">
  <h2>Sanitizer report</h2>
  ` + sidebar + `
  <p style="margin-top:16px; color:#888;">Saved: rev ` + fmt.Sprintf("%d", revision) + `</p>
</aside>` + script + `
</body>
</html>`
}

func renderSidebar(errs []sanitizeError) string {
	if len(errs) == 0 {
		return `<p class="gp-empty">No issues — sanitizer accepts every tag and attribute as-is.</p>`
	}
	var b strings.Builder
	for _, e := range errs {
		var attrPart string
		if e.Attr != "" {
			attrPart = fmt.Sprintf(" [%s]", html.EscapeString(e.Attr))
		}
		fmt.Fprintf(&b, `<div class="gp-error">line %d &lt;%s&gt;%s — %s</div>`,
			e.Line, html.EscapeString(e.Tag), attrPart, html.EscapeString(e.Reason))
	}
	return b.String()
}
