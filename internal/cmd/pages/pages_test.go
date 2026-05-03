package pages

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/antiwork/gumroad-cli/internal/api"
	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/antiwork/gumroad-cli/internal/testutil"
)

func mustClient(t *testing.T, opts cmdutil.Options) *api.Client {
	t.Helper()
	return cmdutil.NewAPIClient(opts, "test-token")
}

func mustNow(t *testing.T) time.Time {
	t.Helper()
	return time.Now()
}

func pageHandler(t *testing.T, slug, title string, published bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{
			"page": map[string]any{
				"slug":               slug,
				"title":              title,
				"published":          published,
				"url":                "https://gumroad.com/pg/" + slug,
				"content_html":       "<p>x</p>",
				"product_permalinks": []string{},
			},
		})
	}
}

func TestList_RendersTable(t *testing.T) {
	srv := testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/pages") {
			t.Errorf("unexpected request path: %s", r.URL.Path)
		}
		testutil.JSON(t, w, map[string]any{
			"pages": []map[string]any{
				{"slug": "abc12345", "title": "Brutalist", "published": true, "url": "https://gumroad.com/pg/abc12345"},
				{"slug": "def67890", "title": "Hero", "published": false, "url": "https://gumroad.com/pg/def67890"},
			},
		})
	})
	_ = srv

	cmd := newListCmd()
	cmd.SetArgs([]string{})
	stdout, _ := testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})
	if !strings.Contains(stdout, "abc12345") || !strings.Contains(stdout, "Brutalist") {
		t.Fatalf("expected table to include both rows; got: %s", stdout)
	}
}

func TestView_FetchesByPath(t *testing.T) {
	var observed string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		observed = r.URL.Path
		pageHandler(t, "abc12345", "Brutalist", true)(w, r)
	})

	cmd := newViewCmd()
	cmd.SetArgs([]string{"abc12345"})
	stdout, _ := testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})
	if !strings.Contains(observed, "/pages/abc12345") {
		t.Fatalf("expected GET /pages/abc12345, got %s", observed)
	}
	if !strings.Contains(stdout, "Brutalist") || !strings.Contains(stdout, "abc12345") {
		t.Fatalf("expected page details in stdout; got: %s", stdout)
	}
}

func TestCreate_RequiresTitleAndContent(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("should not call API without required flags")
	})

	cmd := newCreateCmd()
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "--title") {
		t.Fatalf("expected --title required error, got: %v", err)
	}
}

func TestCreate_PostsContentAndMode(t *testing.T) {
	var (
		observedMode    string
		observedContent string
		observedTitle   string
	)
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		observedMode = r.Form.Get("mode")
		observedContent = r.Form.Get("content_html")
		observedTitle = r.Form.Get("title")
		pageHandler(t, "newslug1", "Demo", false)(w, r)
	})

	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "p.html")
	body := "<section><h1>Hi</h1></section>"
	if err := os.WriteFile(htmlPath, []byte(body), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("write file: %v", err)
	}

	cmd := newCreateCmd()
	cmd.SetArgs([]string{"--title", "Demo", "--content", "@" + htmlPath, "--mode", "lossy"})
	if _, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	}); observedTitle != "Demo" {
		t.Fatalf("expected title=Demo, got %q", observedTitle)
	}
	if observedContent != body {
		t.Fatalf("expected content forwarded verbatim, got %q", observedContent)
	}
	if observedMode != "lossy" {
		t.Fatalf("expected mode=lossy, got %q", observedMode)
	}
}

func macwhisperProductHandler(t *testing.T, observedPath *string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if observedPath != nil {
			*observedPath = r.URL.Path
		}
		testutil.JSON(t, w, map[string]any{
			"product": map[string]any{
				"name":            "MacWhisper",
				"description":     "<p>Privacy-first Mac dictation app powered by Whisper.</p>",
				"price":           5900,
				"currency":        "eur",
				"formatted_price": "€59",
				"covers": []map[string]any{
					{"id": "cover1", "url": "https://example.com/macwhisper-hero.png"},
				},
				"variants": []map[string]any{
					{
						"title": "Tier",
						"options": []map[string]any{
							{"name": "Free", "price_difference": 0, "description": "Limited features"},
							{"name": "Pro", "price_difference": 0, "description": "Full personal use"},
							{"name": "Business", "price_difference": 4000, "description": "Commercial use"},
						},
					},
				},
			},
		})
	}
}

func chdirTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	prevDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(prevDir) })
	return dir
}

func TestInit_PreBakesProductIntoStarterAndWritesGuides(t *testing.T) {
	var observedPath string
	testutil.Setup(t, macwhisperProductHandler(t, &observedPath))

	dir := chdirTemp(t)

	cmd := newInitCmd()
	cmd.SetArgs([]string{"macwhisper"})
	_, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if !strings.Contains(observedPath, "/products/macwhisper") {
		t.Fatalf("expected GET /v2/products/macwhisper, got %q", observedPath)
	}

	pageBody, err := os.ReadFile(filepath.Join(dir, "gumroad-page.html"))
	if err != nil {
		t.Fatalf("expected gumroad-page.html written: %v", err)
	}
	body := string(pageBody)
	for _, want := range []string{
		"MacWhisper",
		"https://example.com/macwhisper-hero.png",
		"Privacy-first Mac dictation app",
		"Free",
		"Pro",
		"Business",
		"€59",
		"€99",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected starter to include %q; got: %s", want, body)
		}
	}
	for _, banned := range []string{
		"{{product.name}}",
		"{{product.price}}",
		"{{product.description}}",
		"{{product.checkout_url}}",
		"gumroad-button",
	} {
		if strings.Contains(body, banned) {
			t.Fatalf("starter must not contain %q; got: %s", banned, body)
		}
	}
	for _, wantToken := range []string{
		"{{product.variants[0].checkout_url}}",
		"{{product.variants[1].checkout_url}}",
		"{{product.variants[2].checkout_url}}",
	} {
		if !strings.Contains(body, wantToken) {
			t.Fatalf("expected per-variant checkout token %q; got: %s", wantToken, body)
		}
	}

	guideBody, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatalf("expected CLAUDE.md written: %v", err)
	}
	if !strings.Contains(string(guideBody), "Designing Gumroad Pages") {
		t.Fatalf("expected CLAUDE.md to include prompting guide header")
	}

	cursorBody, err := os.ReadFile(filepath.Join(dir, ".cursor", "rules", "gumroad-pages.mdc"))
	if err != nil {
		t.Fatalf("expected .cursor/rules/gumroad-pages.mdc written: %v", err)
	}
	if !strings.Contains(string(cursorBody), "alwaysApply: true") {
		t.Fatalf("expected Cursor rule frontmatter; got: %s", cursorBody)
	}
}

func TestInit_PrintsNextCommandsWithPermalinkPreFilled(t *testing.T) {
	testutil.Setup(t, macwhisperProductHandler(t, nil))
	chdirTemp(t)

	cmd := testutil.WithOptions(newInitCmd(), testutil.TestOptions(testutil.Quiet(false)))
	cmd.SetArgs([]string{"macwhisper"})
	stdout, _ := testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	for _, want := range []string{
		"gumroad pages preview @gumroad-page.html",
		"gumroad pages create",
		"--product macwhisper",
		"--publish",
		`"MacWhisper"`,
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("expected next-command output to include %q; got: %s", want, stdout)
		}
	}
}

func TestInit_AppendsCLAUDEWhenAlreadyPresent(t *testing.T) {
	testutil.Setup(t, macwhisperProductHandler(t, nil))
	dir := chdirTemp(t)

	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("# Existing\n"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("seed CLAUDE.md: %v", err)
	}

	cmd := newInitCmd()
	cmd.SetArgs([]string{"macwhisper"})
	_, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	body, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if !strings.Contains(string(body), "# Existing") {
		t.Fatalf("expected existing content preserved; got: %s", body)
	}
	if !strings.Contains(string(body), "Designing Gumroad Pages") {
		t.Fatalf("expected guide appended; got: %s", body)
	}
}

func TestInit_RequiresPositionalPermalink(t *testing.T) {
	testutil.Setup(t, macwhisperProductHandler(t, nil))
	chdirTemp(t)

	cmd := newInitCmd()
	cmd.SetArgs(nil)
	_, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err == nil {
			t.Fatal("expected error when no permalink is given")
		}
	})
}

func TestInit_NoVariantsRendersSingleBuyButton(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{
			"product": map[string]any{
				"name":            "Single",
				"description":     "",
				"price":           1500,
				"currency":        "usd",
				"formatted_price": "$15",
				"covers":          []map[string]any{},
				"variants":        []map[string]any{},
			},
		})
	})
	dir := chdirTemp(t)

	cmd := newInitCmd()
	cmd.SetArgs([]string{"single"})
	_, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	body, _ := os.ReadFile(filepath.Join(dir, "gumroad-page.html"))
	got := string(body)
	if !strings.Contains(got, `href="{{product.checkout_url}}"`) {
		t.Fatalf("expected fallback Buy button to use {{product.checkout_url}} token (env-aware on render); got: %s", got)
	}
	if !strings.Contains(got, "Buy for $15") {
		t.Fatalf("expected single Buy button with formatted price; got: %s", got)
	}
	if strings.Contains(got, "Choose your tier") {
		t.Fatalf("did not expect pricing grid heading for variantless product; got: %s", got)
	}
}

func TestPlainTextDescription_StripsHTMLAndTruncates(t *testing.T) {
	out := plainTextDescription("<p><strong>Hello</strong> world</p>\n<p>line 2</p>")
	if out != "Hello world line 2" {
		t.Fatalf("unexpected stripped output: %q", out)
	}
	long := strings.Repeat("abcdefghij ", 60)
	got := plainTextDescription(long)
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("expected truncation ellipsis; got %q", got)
	}
	if len(got) > 285 {
		t.Fatalf("expected truncated to ~280 chars; got %d", len(got))
	}
}

func TestFormatPrice_KnownAndUnknownCurrencies(t *testing.T) {
	cases := []struct {
		amount   int
		currency string
		want     string
	}{
		{5900, "eur", "€59"},
		{5950, "usd", "$59.50"},
		{1000, "JPY", "¥1000"},
		{12000, "krw", "₩12000"},
		{4200, "xyz", "XYZ 42"},
	}
	for _, tc := range cases {
		got := formatPrice(tc.amount, tc.currency)
		if got != tc.want {
			t.Fatalf("formatPrice(%d, %q) = %q, want %q", tc.amount, tc.currency, got, tc.want)
		}
	}
}

func TestRenderSidebar_Empty(t *testing.T) {
	out := renderSidebar(nil)
	if !strings.Contains(out, "No issues") {
		t.Fatalf("expected empty-state message, got: %s", out)
	}
}

func TestRenderSidebar_WithErrors(t *testing.T) {
	out := renderSidebar([]sanitizeError{
		{Tag: "script", Line: 14, Reason: "disallowed tag"},
		{Tag: "div", Attr: "onclick", Line: 3, Reason: "disallowed attribute"},
	})
	if !strings.Contains(out, "&lt;script&gt;") || !strings.Contains(out, "[onclick]") {
		t.Fatalf("expected escaped error rows, got: %s", out)
	}
}

func TestPromptingGuide_ContainsSafetyKeywords(t *testing.T) {
	for _, want := range []string{"{{product.checkout_url}}", "gumroad-product-embed", "Sanitizer gotchas", "Banned"} {
		if !strings.Contains(PromptingGuide, want) {
			t.Fatalf("PromptingGuide missing required term %q", want)
		}
	}
	for _, banned := range []string{"gumroad-button", "data-gumroad-overlay-checkout"} {
		if strings.Contains(PromptingGuide, banned) {
			t.Fatalf("PromptingGuide must not recommend %q (logo-injecting widget)", banned)
		}
	}
}

func TestPromptingGuide_ListsAllSupportedTokens(t *testing.T) {
	tokens := []string{
		"{{product.name}}",
		"{{product.description}}",
		"{{product.url}}",
		"{{product.checkout_url}}",
		"{{product.price}}",
		"{{product.price_cents}}",
		"{{product.rating}}",
		"{{product.review_count}}",
		"{{product.thumbnail_url}}",
		"{{product.cover_url}}",
		"{{product.covers[N].url}}",
		"{{product.variants[N].name}}",
		"{{product.variants[N].price}}",
		"{{product.variants[N].description}}",
		"{{product.variants[N].checkout_url}}",
		"{{seller.name}}",
		"{{seller.username}}",
		"{{seller.avatar_url}}",
	}
	for _, want := range tokens {
		if !strings.Contains(PromptingGuide, want) {
			t.Fatalf("PromptingGuide missing token %q", want)
		}
	}
}

func TestUpdate_RequiresAtLeastOneFlag(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("should not call API without any flags")
	})

	cmd := newUpdateCmd()
	cmd.SetArgs([]string{"abc12345"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected error when no flags changed")
	}
}

func TestUpdate_PostsTitle(t *testing.T) {
	var observedTitle string
	var observedMethod string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		observedMethod = r.Method
		_ = r.ParseForm()
		observedTitle = r.Form.Get("title")
		testutil.JSON(t, w, map[string]any{"page": map[string]any{"slug": "abc12345"}})
	})

	cmd := newUpdateCmd()
	cmd.SetArgs([]string{"abc12345", "--title", "Renamed"})
	if _, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	}); observedMethod != http.MethodPut {
		t.Fatalf("expected PUT, got %s", observedMethod)
	}
	if observedTitle != "Renamed" {
		t.Fatalf("expected title=Renamed, got %q", observedTitle)
	}
}

func TestDelete_SkipsConfirmationWithYes(t *testing.T) {
	var observedMethod string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		observedMethod = r.Method
		testutil.JSON(t, w, map[string]any{"page": nil, "message": "deleted"})
	})

	cmd := testutil.Command(newDeleteCmd(), testutil.Yes(true))
	cmd.SetArgs([]string{"abc12345"})
	if _, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	}); observedMethod != http.MethodDelete {
		t.Fatalf("expected DELETE, got %s", observedMethod)
	}
}

func TestRefresh_PopulatesStateFromAPI(t *testing.T) {
	var observedPath string
	srv := testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		observedPath = r.URL.Path
		testutil.JSON(t, w, map[string]any{
			"html":   "<p>hi</p>",
			"errors": []map[string]any{{"tag": "script", "line": 1, "reason": "disallowed tag"}},
		})
	})
	_ = srv

	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "p.html")
	if err := os.WriteFile(htmlPath, []byte("<p>hi</p><script>x</script>"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("write file: %v", err)
	}

	opts := testutil.TestOptions()
	client := mustClient(t, opts)

	state := &previewState{}
	if err := refresh(client, htmlPath, state); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if !strings.HasSuffix(observedPath, "/pages/sanitize") {
		t.Fatalf("expected sanitize endpoint, got %s", observedPath)
	}
	body, errs, rev := state.snapshot()
	if rev != 1 {
		t.Fatalf("expected revision=1 after first refresh, got %d", rev)
	}
	if !strings.Contains(body, "<p>hi</p>") {
		t.Fatalf("expected sanitized html stored, got: %s", body)
	}
	if len(errs) != 1 || errs[0].Tag != "script" {
		t.Fatalf("expected one script error, got: %v", errs)
	}
}

func TestRefresh_ForwardsProductPermalinksWhenSet(t *testing.T) {
	var observedPermalinks string
	srv := testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		observedPermalinks = r.Form.Get("product_permalinks")
		testutil.JSON(t, w, map[string]any{"html": "ok", "errors": []any{}})
	})
	_ = srv

	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "p.html")
	if err := os.WriteFile(htmlPath, []byte("<p>{{product.name}}</p>"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("write file: %v", err)
	}
	opts := testutil.TestOptions()
	client := mustClient(t, opts)

	state := &previewState{productPermalinks: "macwhisper,si"}
	if err := refresh(client, htmlPath, state); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if observedPermalinks != "macwhisper,si" {
		t.Fatalf("expected product_permalinks=macwhisper,si, got %q", observedPermalinks)
	}
}

func TestRefresh_OmitsProductPermalinksWhenEmpty(t *testing.T) {
	var observedForm url.Values
	srv := testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		observedForm = r.Form
		testutil.JSON(t, w, map[string]any{"html": "ok", "errors": []any{}})
	})
	_ = srv

	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "p.html")
	if err := os.WriteFile(htmlPath, []byte("<p>plain</p>"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("write file: %v", err)
	}
	opts := testutil.TestOptions()
	client := mustClient(t, opts)

	state := &previewState{}
	if err := refresh(client, htmlPath, state); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if _, present := observedForm["product_permalinks"]; present {
		t.Fatalf("expected product_permalinks to be absent when empty, got %v", observedForm["product_permalinks"])
	}
}

func TestPreviewCmd_AcceptsProductsFlag(t *testing.T) {
	cmd := newPreviewCmd()
	flag := cmd.Flag("products")
	if flag == nil {
		t.Fatal("expected --products flag on preview command")
	}
	if flag.DefValue != "" {
		t.Fatalf("expected --products default to be empty, got %q", flag.DefValue)
	}
}

func TestUpdate_PostsContentInLossyMode(t *testing.T) {
	var observedMode string
	var observedContent string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		observedMode = r.Form.Get("mode")
		observedContent = r.Form.Get("content_html")
		testutil.JSON(t, w, map[string]any{"page": map[string]any{"slug": "abc"}})
	})

	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "p.html")
	if err := os.WriteFile(htmlPath, []byte("<h1>x</h1>"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("write file: %v", err)
	}
	cmd := newUpdateCmd()
	cmd.SetArgs([]string{"abc12345", "--content", "@" + htmlPath, "--mode", "lossy"})
	if _, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	}); observedMode != "lossy" {
		t.Fatalf("expected lossy, got %q", observedMode)
	}
	if !strings.Contains(observedContent, "<h1>x</h1>") {
		t.Fatalf("expected content forwarded, got %q", observedContent)
	}
}

func TestUpdate_TogglePublish(t *testing.T) {
	var observedPublish string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		observedPublish = r.Form.Get("published")
		testutil.JSON(t, w, map[string]any{"page": map[string]any{"slug": "abc"}})
	})
	cmd := newUpdateCmd()
	cmd.SetArgs([]string{"abc12345", "--publish", "true"})
	if _, _ = testutil.CaptureOutput(func() {
		_ = cmd.Execute()
	}); observedPublish != "true" {
		t.Fatalf("expected published=true, got %q", observedPublish)
	}
}

func TestNormalizeMode_DefaultsToStrict(t *testing.T) {
	if normalizeMode("") != "strict" {
		t.Fatalf("expected strict default")
	}
	if normalizeMode("LoSsY") != "lossy" {
		t.Fatalf("expected case-insensitive lossy match")
	}
}

func TestNormalizeBool_RecognizesCommonAffirmatives(t *testing.T) {
	for _, in := range []string{"true", "TRUE", "yes", "1", "on"} {
		if normalizeBool(in) != "true" {
			t.Fatalf("expected %q to normalize to true", in)
		}
	}
	if normalizeBool("nope") != "false" {
		t.Fatalf("expected non-affirmative to normalize to false")
	}
}

func TestPreviewState_NoUpdateOnSameMtime(t *testing.T) {
	state := &previewState{}
	now := mustNow(t)
	if !state.update("a", nil, now) {
		t.Fatal("first update should advance revision")
	}
	if state.update("b", nil, now) {
		t.Fatal("same mtime should not advance revision")
	}
	body, _, rev := state.snapshot()
	if rev != 1 || body != "a" {
		t.Fatalf("expected revision=1 and body=a, got rev=%d body=%q", rev, body)
	}
}

func TestRenderPreview_IncludesHotReloadScript(t *testing.T) {
	out := renderPreview("<h1>x</h1>", nil, 7)
	if !strings.Contains(out, "/revision") {
		t.Fatalf("preview output missing hot-reload script; got: %s", out)
	}
	if !strings.Contains(out, "<h1>x</h1>") {
		t.Fatalf("preview output missing the body content; got: %s", out)
	}
}

func TestNewPagesCmd_RegistersAllSubcommands(t *testing.T) {
	cmd := NewPagesCmd()
	want := []string{"list", "view", "create", "update", "delete", "preview", "init"}
	got := map[string]bool{}
	for _, sub := range cmd.Commands() {
		got[strings.SplitN(sub.Use, " ", 2)[0]] = true
	}
	for _, name := range want {
		if !got[name] {
			t.Fatalf("expected subcommand %q to be registered; got %v", name, got)
		}
	}
}

func TestPreviewMux_RootRendersBody(t *testing.T) {
	state := &previewState{}
	state.update("<h1>brutalist</h1>", nil, mustNow(t))

	mux := previewMux(state)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "<h1>brutalist</h1>") {
		t.Fatalf("expected body to contain rendered content; got %s", rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("expected text/html content-type, got %s", rec.Header().Get("Content-Type"))
	}
}

func TestPreviewMux_RevisionReturnsCounter(t *testing.T) {
	state := &previewState{}
	state.update("<p>a</p>", nil, mustNow(t).Add(time.Second))
	state.update("<p>b</p>", nil, mustNow(t).Add(2*time.Second))

	mux := previewMux(state)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/revision", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var got map[string]uint64
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode revision body: %v", err)
	}
	if got["revision"] != 2 {
		t.Fatalf("expected revision=2, got %v", got)
	}
}

func TestPreviewMux_NotFoundForUnknownPath(t *testing.T) {
	state := &previewState{}
	mux := previewMux(state)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestRefresh_DoesNotRaceWithConcurrentUpdates(t *testing.T) {
	srv := testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{
			"html":   "<p>x</p>",
			"errors": []map[string]any{},
		})
	})
	_ = srv

	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "p.html")
	if err := os.WriteFile(htmlPath, []byte("<p>x</p>"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("write file: %v", err)
	}

	opts := testutil.TestOptions()
	client := mustClient(t, opts)
	state := &previewState{}

	const iters = 80
	const goroutines = 4
	base := time.Now()

	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < iters; j++ {
				_ = refresh(client, htmlPath, state)
			}
		}()
		go func(i int) {
			defer wg.Done()
			for j := 0; j < iters; j++ {
				state.update("<p>concurrent</p>", nil, base.Add(time.Duration(i*iters+j+1)*time.Microsecond))
			}
		}(i)
	}
	wg.Wait()
}

func TestShouldRefresh_RaceFreeUnderConcurrentAccess(t *testing.T) {
	state := &previewState{}
	now := mustNow(t)
	state.update("<p>x</p>", nil, now)

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_ = state.shouldRefresh(now)
			}
		}()
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				state.update("<p>y</p>", nil, now.Add(time.Duration(i*j+1)*time.Microsecond))
			}
		}(i)
	}
	wg.Wait()
}

func TestWatch_StopsOnContextCancel(t *testing.T) {
	srv := testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{"html": "<p>x</p>", "errors": []map[string]any{}})
	})
	_ = srv

	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "p.html")
	if err := os.WriteFile(htmlPath, []byte("<p>x</p>"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("write file: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	state := &previewState{}
	opts := testutil.TestOptions()
	client := mustClient(t, opts)

	done := make(chan struct{})
	go func() {
		watch(ctx, client, htmlPath, state, opts)
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("watch did not return after context cancel")
	}
}

func TestWatch_LogsRefreshErrors(t *testing.T) {
	srv := testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	_ = srv

	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "p.html")
	if err := os.WriteFile(htmlPath, []byte("<p>x</p>"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("write file: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	state := &previewState{}

	errBuf := &strings.Builder{}
	opts := testutil.TestOptions(testutil.Stderr(errBuf))
	client := mustClient(t, opts)

	done := make(chan struct{})
	go func() {
		watch(ctx, client, htmlPath, state, opts)
		close(done)
	}()
	time.Sleep(700 * time.Millisecond)
	cancel()
	<-done
	if !strings.Contains(errBuf.String(), "preview refresh error") {
		t.Fatalf("expected refresh error message in stderr, got %q", errBuf.String())
	}
}

func TestRefresh_NoOpWhenMtimeUnchanged(t *testing.T) {
	calls := 0
	srv := testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		testutil.JSON(t, w, map[string]any{"html": "<p>hi</p>", "errors": []map[string]any{}})
	})
	_ = srv

	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "p.html")
	if err := os.WriteFile(htmlPath, []byte("<p>hi</p>"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("write file: %v", err)
	}

	opts := testutil.TestOptions()
	client := mustClient(t, opts)

	state := &previewState{}
	if err := refresh(client, htmlPath, state); err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	if err := refresh(client, htmlPath, state); err != nil {
		t.Fatalf("second refresh: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected exactly one upstream call (mtime unchanged), got %d", calls)
	}
}

func TestRefresh_ReturnsErrorWhenPathMissing(t *testing.T) {
	opts := testutil.TestOptions()
	client := mustClient(t, opts)
	state := &previewState{}
	err := refresh(client, filepath.Join(t.TempDir(), "does-not-exist.html"), state)
	if err == nil {
		t.Fatal("expected stat error for missing file")
	}
}

func TestPreviewCmd_RejectsEmptyPath(t *testing.T) {
	cmd := newPreviewCmd()
	cmd.SetArgs([]string{"@"})
	_, stderr := testutil.CaptureOutput(func() {
		_ = cmd.Execute()
	})
	if !strings.Contains(stderr, "missing path") {
		t.Fatalf("expected usage error about missing path, got %q", stderr)
	}
}

func TestPreviewCmd_RejectsMissingFile(t *testing.T) {
	cmd := newPreviewCmd()
	cmd.SetArgs([]string{"@" + filepath.Join(t.TempDir(), "nope.html")})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected stat error for missing file")
	}
}

func TestPreviewCmd_StartsAndStopsCleanly(t *testing.T) {
	srv := testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{"html": "<p>hi</p>", "errors": []map[string]any{}})
	})
	_ = srv

	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "p.html")
	if err := os.WriteFile(htmlPath, []byte("<p>hi</p>"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("write file: %v", err)
	}

	port := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cmd := newPreviewCmd()
	cmd.SetContext(ctx)
	cmd = testutil.Command(cmd)
	cmd.SetArgs([]string{"--port", port, "@" + htmlPath})

	errCh := make(chan error, 1)
	go func() {
		_, _ = testutil.CaptureOutput(func() {
			errCh <- cmd.Execute()
		})
	}()

	if err := waitForPort(port, 2*time.Second); err != nil {
		cancel()
		t.Fatalf("preview server did not bind: %v", err)
	}

	resp, err := http.Get("http://localhost:" + port + "/")
	if err != nil {
		t.Fatalf("preview GET: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "<p>hi</p>") {
		t.Fatalf("preview body unexpected: %d %s", resp.StatusCode, body)
	}

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("preview cmd returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("preview cmd did not return after cancel")
	}
}

func freePort(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	addr := srv.Listener.Addr().String()
	srv.Close()
	idx := strings.LastIndex(addr, ":")
	if idx < 0 {
		t.Fatalf("unexpected addr: %s", addr)
	}
	return addr[idx+1:]
}

func waitForPort(port string, d time.Duration) error {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		resp, err := http.Get("http://localhost:" + port + "/revision")
		if err == nil {
			resp.Body.Close()
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return io.EOF
}

func TestReadContent_ReadsLiteralWhenNoAtPrefix(t *testing.T) {
	got, err := readContent("<h1>literal</h1>")
	if err != nil {
		t.Fatalf("readContent literal: %v", err)
	}
	if got != "<h1>literal</h1>" {
		t.Fatalf("expected literal passthrough, got %q", got)
	}
}

func TestReadContent_RejectsEmptyString(t *testing.T) {
	if _, err := readContent(""); err == nil {
		t.Fatal("expected error on empty content")
	}
}

func TestReadContent_ReadsStdin(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = old })

	go func() {
		defer w.Close()
		_, _ = io.WriteString(w, "<p>from-stdin</p>")
	}()

	got, err := readContent("@-")
	if err != nil {
		t.Fatalf("readContent stdin: %v", err)
	}
	if got != "<p>from-stdin</p>" {
		t.Fatalf("expected stdin passthrough, got %q", got)
	}
}

func TestReadContent_ReturnsErrorForMissingFile(t *testing.T) {
	if _, err := readContent("@" + filepath.Join(t.TempDir(), "nope.html")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestList_EmptyResponseShowsNoneFound(t *testing.T) {
	srv := testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{"pages": []map[string]any{}})
	})
	_ = srv

	cmd := newListCmd()
	cmd.SetArgs([]string{})
	stdout, _ := testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})
	if !strings.Contains(stdout, "No pages found.") {
		t.Fatalf("expected empty-state message, got %q", stdout)
	}
}

func TestList_PlainOutputEmitsRows(t *testing.T) {
	srv := testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{
			"pages": []map[string]any{
				{"slug": "abc", "title": "T", "published": true, "url": "u"},
			},
		})
	})
	_ = srv

	cmd := testutil.Command(newListCmd(), testutil.PlainOutput())
	cmd.SetArgs([]string{})
	stdout, _ := testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})
	if !strings.Contains(stdout, "abc") || !strings.Contains(stdout, "yes") {
		t.Fatalf("expected plain rows, got %q", stdout)
	}
}

func TestView_PlainOutput(t *testing.T) {
	testutil.Setup(t, pageHandler(t, "abc12345", "T", false))
	cmd := testutil.Command(newViewCmd(), testutil.PlainOutput())
	cmd.SetArgs([]string{"abc12345"})
	stdout, _ := testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})
	if !strings.Contains(stdout, "abc12345") || !strings.Contains(stdout, "draft") {
		t.Fatalf("expected plain row, got %q", stdout)
	}
}

func TestView_PrintsLinkedProducts(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{
			"page": map[string]any{
				"slug":               "abc",
				"title":              "T",
				"published":          true,
				"url":                "https://gumroad.com/pg/abc",
				"content_html":       "<p>x</p>",
				"product_permalinks": []string{"prod1", "prod2"},
			},
		})
	})
	cmd := newViewCmd()
	cmd.SetArgs([]string{"abc"})
	stdout, _ := testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})
	if !strings.Contains(stdout, "prod1") || !strings.Contains(stdout, "prod2") {
		t.Fatalf("expected linked products listed, got %q", stdout)
	}
}

func TestUpdate_ReplacesProductList(t *testing.T) {
	var observed []string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		observed = r.Form["product_permalinks[]"]
		testutil.JSON(t, w, map[string]any{"page": map[string]any{"slug": "abc"}})
	})

	cmd := newUpdateCmd()
	cmd.SetArgs([]string{"abc", "--product", "p1,p2", "--product", "p3"})
	_, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})
	if len(observed) != 3 || observed[0] != "p1" || observed[1] != "p2" || observed[2] != "p3" {
		t.Fatalf("expected p1,p2,p3 sent, got %v", observed)
	}
}

func TestUpdate_ClearsProductsWhenAllValuesEmpty(t *testing.T) {
	var observed []string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		observed = r.Form["product_permalinks[]"]
		testutil.JSON(t, w, map[string]any{"page": map[string]any{"slug": "abc"}})
	})

	cmd := newUpdateCmd()
	cmd.SetArgs([]string{"abc", "--product", ""})
	_, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})
	if len(observed) != 1 || observed[0] != "" {
		t.Fatalf("expected single empty value to clear, got %v", observed)
	}
}

func TestUpdate_PropagatesContentReadError(t *testing.T) {
	cmd := newUpdateCmd()
	cmd.SetArgs([]string{"abc", "--content", "@" + filepath.Join(t.TempDir(), "nope.html")})
	_, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err == nil {
			t.Fatal("expected error from missing content file")
		}
	})
}

func TestDelete_AbortsOnConfirmationError(t *testing.T) {
	called := false
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		called = true
		testutil.JSON(t, w, map[string]any{})
	})

	cmd := testutil.Command(newDeleteCmd(), testutil.NoInput(true))
	cmd.SetArgs([]string{"abc12345"})
	_, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err == nil {
			t.Fatal("expected error when --no-input forbids the prompt")
		}
	})
	if called {
		t.Fatal("API should not be called when confirmation is impossible")
	}
}

func TestInit_FailsWithoutForceWhenFileExists(t *testing.T) {
	apiCalls := 0
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		apiCalls++
		macwhisperProductHandler(t, nil)(w, r)
	})
	dir := chdirTemp(t)

	if err := os.WriteFile(filepath.Join(dir, "gumroad-page.html"), []byte("existing"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("seed: %v", err)
	}

	cmd := newInitCmd()
	cmd.SetArgs([]string{"macwhisper"})
	_, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err == nil {
			t.Fatal("expected error without --force")
		}
	})

	body, _ := os.ReadFile(filepath.Join(dir, "gumroad-page.html"))
	if string(body) != "existing" {
		t.Fatalf("expected file untouched, got %q", body)
	}
	if apiCalls != 0 {
		t.Fatalf("expected API skipped on overwrite-block path, got %d calls", apiCalls)
	}
}

func TestInit_ForceOverwritesExistingFileWithFreshFetch(t *testing.T) {
	testutil.Setup(t, macwhisperProductHandler(t, nil))
	dir := chdirTemp(t)

	if err := os.WriteFile(filepath.Join(dir, "gumroad-page.html"), []byte("old"), 0o644); err != nil { //nolint:gosec // G306: test scaffold
		t.Fatalf("seed: %v", err)
	}

	cmd := newInitCmd()
	cmd.SetArgs([]string{"macwhisper", "--force"})
	_, _ = testutil.CaptureOutput(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	body, _ := os.ReadFile(filepath.Join(dir, "gumroad-page.html"))
	if !strings.Contains(string(body), "MacWhisper") {
		t.Fatalf("expected starter body with real product name, got %q", body)
	}
}
