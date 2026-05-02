package pages

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/antiwork/gumroad-cli/internal/output"
	"github.com/spf13/cobra"
)

func newCreateCmd() *cobra.Command {
	var (
		title    string
		content  string
		products []string
		mode     string
		publish  bool
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new Page",
		Args:  cmdutil.ExactArgs(0),
		Long: `Create a Page from raw HTML.

The HTML is sanitized server-side. By default the request runs in strict mode:
any disallowed tag, attribute, or URL scheme aborts the create with an error
list (so an LLM can self-correct). Pass --lossy to silently strip and publish.`,
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)
			if title == "" {
				return cmdutil.MissingFlagError(c, "--title")
			}
			if content == "" {
				return cmdutil.MissingFlagError(c, "--content")
			}

			html, err := readContent(content)
			if err != nil {
				return err
			}

			params := url.Values{}
			params.Set("title", title)
			params.Set("content_html", html)
			params.Set("mode", normalizeMode(mode))
			if publish {
				params.Set("published", "true")
			}
			for _, p := range products {
				for _, slug := range strings.Split(p, ",") {
					slug = strings.TrimSpace(slug)
					if slug != "" {
						params.Add("product_permalinks[]", slug)
					}
				}
			}

			return cmdutil.RunRequestDecoded[pageDetailResponse](opts,
				"Creating page...", "POST", cmdutil.JoinPath("pages"), params,
				func(resp pageDetailResponse) error {
					p := resp.Page
					if opts.PlainOutput {
						return output.PrintPlain(opts.Out(), [][]string{{p.Slug, p.Title, p.URL}})
					}
					if opts.Quiet {
						return nil
					}
					s := opts.Style()
					return output.Writef(opts.Out(), "%s %s\n%s\n",
						s.Bold("Created page:"), p.Title, p.URL)
				})
		},
	}

	cmd.Flags().StringVar(&title, "title", "", "Page title (required)")
	cmd.Flags().StringVar(&content, "content", "", "HTML content. Use @file.html to read from a file or @- for stdin (required)")
	cmd.Flags().StringSliceVar(&products, "product", nil, "Product permalinks to associate (repeatable, comma-separated)")
	cmd.Flags().StringVar(&mode, "mode", "strict", "Sanitization mode: strict | lossy")
	cmd.Flags().BoolVar(&publish, "publish", false, "Publish immediately (defaults to draft)")

	return cmd
}

func normalizeMode(m string) string {
	if strings.EqualFold(m, "lossy") {
		return "lossy"
	}
	return "strict"
}

func readContent(spec string) (string, error) {
	if spec == "" {
		return "", fmt.Errorf("empty content")
	}
	if !strings.HasPrefix(spec, "@") {
		return spec, nil
	}
	target := strings.TrimPrefix(spec, "@")
	if target == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("could not read stdin: %w", err)
		}
		return string(data), nil
	}
	data, err := os.ReadFile(target)
	if err != nil {
		return "", fmt.Errorf("could not read %s: %w", target, err)
	}
	return string(data), nil
}
