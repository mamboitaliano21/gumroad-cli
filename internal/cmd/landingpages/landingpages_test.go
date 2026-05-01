package landingpages

import (
	"net/http"
	"strings"
	"testing"

	"github.com/antiwork/gumroad-cli/internal/testutil"
)

func TestNewLandingPagesCmd_RegistersSubcommands(t *testing.T) {
	cmd := NewLandingPagesCmd()
	if cmd.Use != "landing-pages" {
		t.Errorf("Use=%q, want landing-pages", cmd.Use)
	}

	want := map[string]bool{"list": false, "view <slug>": false, "create": false, "update <slug>": false, "delete <slug>": false}
	for _, sub := range cmd.Commands() {
		if _, ok := want[sub.Use]; ok {
			want[sub.Use] = true
		}
	}
	for use, found := range want {
		if !found {
			t.Errorf("missing subcommand %q", use)
		}
	}
}

func landingPagesHandler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{
			"landing_pages": []map[string]any{
				{
					"id":       "lp_ext_1",
					"slug":     "abc12345",
					"name":     "Spring Sale",
					"url":      "https://gumroad.com/l/dynphp?lp=abc12345",
					"position": 0,
				},
				{
					"id":       "lp_ext_2",
					"slug":     "xyz98765",
					"name":     "Summer Promo",
					"url":      "https://gumroad.com/l/dynphp?lp=xyz98765",
					"position": 1,
				},
			},
		})
	}
}

func landingPageHandler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{
			"landing_page": map[string]any{
				"id":                 "lp_ext_1",
				"slug":               "abc12345",
				"url":                "https://gumroad.com/l/dynphp?lp=abc12345",
				"product_id":         "prod_ext_1",
				"product_permalink":  "dynphp",
				"name":               "Spring Sale",
				"description":        "<p>Limited time</p>",
				"custom_summary":     "Save big this spring",
				"custom_button_text": "Buy now",
				"position":           0,
			},
		})
	}
}

// --- List ---

func TestList_ProductRequired(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach API without --product")
	})

	cmd := newListCmd()
	cmd.SetArgs([]string{})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "--product") {
		t.Fatalf("expected --product required, got: %v", err)
	}
}

func TestList_CorrectEndpoint(t *testing.T) {
	var gotPath string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		testutil.JSON(t, w, map[string]any{
			"landing_pages": []map[string]any{
				{"id": "lp1", "slug": "abc12345", "name": "Spring", "url": "u", "position": 0},
			},
		})
	})

	cmd := newListCmd()
	cmd.SetArgs([]string{"--product", "p1"})
	out := testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if gotPath != "/products/p1/landing_pages" {
		t.Errorf("got path %q", gotPath)
	}
	if !strings.Contains(out, "abc12345") {
		t.Errorf("missing slug in output: %q", out)
	}
}

func TestList_Table(t *testing.T) {
	testutil.Setup(t, landingPagesHandler(t))

	cmd := newListCmd()
	cmd.SetArgs([]string{"--product", "p1"})
	out := testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	for _, want := range []string{"SLUG", "NAME", "URL", "POSITION", "abc12345", "Spring Sale", "xyz98765", "Summer Promo"} {
		if !strings.Contains(out, want) {
			t.Errorf("table missing %q in:\n%s", want, out)
		}
	}
}

func TestList_Plain(t *testing.T) {
	testutil.Setup(t, landingPagesHandler(t))

	cmd := testutil.Command(newListCmd(), testutil.PlainOutput())
	cmd.SetArgs([]string{"--product", "p1"})
	out := testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 plain rows, got %d:\n%s", len(lines), out)
	}
	if !strings.HasPrefix(lines[0], "abc12345\t") {
		t.Errorf("first row missing slug prefix: %q", lines[0])
	}
}

func TestList_Empty(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{"landing_pages": []map[string]any{}})
	})

	cmd := newListCmd()
	cmd.SetArgs([]string{"--product", "p1"})
	out := testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if !strings.Contains(out, "No landing pages") {
		t.Errorf("expected empty message, got: %q", out)
	}
}

// --- View ---

func TestView_RequiresSlug(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach API without slug arg")
	})

	cmd := newViewCmd()
	cmd.SetArgs([]string{})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing slug arg")
	}
}

func TestView_CorrectEndpoint(t *testing.T) {
	var gotPath string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		testutil.JSON(t, w, map[string]any{
			"landing_page": map[string]any{
				"id": "lp1", "slug": "abc12345", "url": "u", "product_permalink": "dynphp",
				"name": "Spring", "position": 0,
			},
		})
	})

	cmd := newViewCmd()
	cmd.SetArgs([]string{"abc12345"})
	out := testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if gotPath != "/landing_pages/abc12345" {
		t.Errorf("got path %q, want /landing_pages/abc12345", gotPath)
	}
	if !strings.Contains(out, "Spring") {
		t.Errorf("missing name in output: %q", out)
	}
}

func TestView_RendersAllFields(t *testing.T) {
	testutil.Setup(t, landingPageHandler(t))

	cmd := newViewCmd()
	cmd.SetArgs([]string{"abc12345"})
	out := testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	for _, want := range []string{"Spring Sale", "abc12345", "https://gumroad.com/l/dynphp?lp=abc12345", "dynphp", "Save big this spring", "Buy now"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in output:\n%s", want, out)
		}
	}
}

func TestView_OmitsEmptyOptionalFields(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{
			"landing_page": map[string]any{
				"id": "lp1", "slug": "abc12345", "url": "u", "product_permalink": "dynphp",
				"name": "", "custom_summary": "", "custom_button_text": "", "position": 0,
			},
		})
	})

	cmd := newViewCmd()
	cmd.SetArgs([]string{"abc12345"})
	out := testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if strings.Contains(out, "Summary:") {
		t.Errorf("Summary line should be omitted when empty:\n%s", out)
	}
	if strings.Contains(out, "Button:") {
		t.Errorf("Button line should be omitted when empty:\n%s", out)
	}
}

func TestView_Plain(t *testing.T) {
	testutil.Setup(t, landingPageHandler(t))

	cmd := testutil.Command(newViewCmd(), testutil.PlainOutput())
	cmd.SetArgs([]string{"abc12345"})
	out := testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if !strings.Contains(out, "abc12345\t") {
		t.Errorf("plain output missing tab-separated slug: %q", out)
	}
}

func TestView_APIError(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		testutil.JSON(t, w, map[string]any{"success": false, "message": "Landing page not found"})
	})

	cmd := newViewCmd()
	cmd.SetArgs([]string{"missing12"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for 404 response")
	}
}

// --- Create ---

func TestCreate_ProductRequired(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach API without --product")
	})

	cmd := newCreateCmd()
	cmd.SetArgs([]string{"--name", "Spring"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "--product") {
		t.Fatalf("expected --product required, got: %v", err)
	}
}

func TestCreate_CorrectEndpointAndMethod(t *testing.T) {
	var gotMethod, gotPath string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		testutil.JSON(t, w, map[string]any{
			"landing_page": map[string]any{"id": "lp1", "slug": "abc12345", "url": "u", "name": ""},
		})
	})

	cmd := newCreateCmd()
	cmd.SetArgs([]string{"--product", "p1"})
	testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if gotMethod != "POST" || gotPath != "/products/p1/landing_pages" {
		t.Errorf("got %s %s, want POST /products/p1/landing_pages", gotMethod, gotPath)
	}
}

func TestCreate_PassesAllOverrides(t *testing.T) {
	var gotName, gotDesc, gotSummary, gotButton, gotPosition string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm failed: %v", err)
		}
		gotName = r.PostForm.Get("name")
		gotDesc = r.PostForm.Get("description")
		gotSummary = r.PostForm.Get("custom_summary")
		gotButton = r.PostForm.Get("custom_button_text")
		gotPosition = r.PostForm.Get("position")
		testutil.JSON(t, w, map[string]any{
			"landing_page": map[string]any{"id": "lp1", "slug": "abc12345", "url": "u", "name": gotName},
		})
	})

	cmd := newCreateCmd()
	cmd.SetArgs([]string{
		"--product", "p1",
		"--name", "Spring Sale",
		"--description", "<p>Limited time</p>",
		"--custom-summary", "Save big",
		"--custom-button-text", "Buy now",
		"--position", "3",
	})
	testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	for _, c := range []struct{ field, got, want string }{
		{"name", gotName, "Spring Sale"},
		{"description", gotDesc, "<p>Limited time</p>"},
		{"custom_summary", gotSummary, "Save big"},
		{"custom_button_text", gotButton, "Buy now"},
		{"position", gotPosition, "3"},
	} {
		if c.got != c.want {
			t.Errorf("%s: got %q, want %q", c.field, c.got, c.want)
		}
	}
}

func TestCreate_OmitsUnsetFlags(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm failed: %v", err)
		}
		for _, key := range []string{"name", "description", "custom_summary", "custom_button_text", "position"} {
			if _, ok := r.PostForm[key]; ok {
				t.Errorf("did not pass --%s but request had key %q", key, key)
			}
		}
		testutil.JSON(t, w, map[string]any{
			"landing_page": map[string]any{"id": "lp1", "slug": "abc12345", "url": "u"},
		})
	})

	cmd := newCreateCmd()
	cmd.SetArgs([]string{"--product", "p1"})
	testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})
}

func TestCreate_RejectsNegativePosition(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach API")
	})

	cmd := newCreateCmd()
	cmd.SetArgs([]string{"--product", "p1", "--position", "-1"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "--position") {
		t.Fatalf("expected position validation error, got: %v", err)
	}
}

func TestCreate_PrintsCreatedSlugAndURL(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{
			"landing_page": map[string]any{
				"id": "lp1", "slug": "abc12345",
				"url": "https://gumroad.com/l/dynphp?lp=abc12345", "name": "Spring",
			},
		})
	})

	cmd := newCreateCmd()
	cmd.SetArgs([]string{"--product", "p1", "--name", "Spring"})
	out := testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if !strings.Contains(out, "abc12345") {
		t.Errorf("output missing slug: %q", out)
	}
	if !strings.Contains(out, "https://gumroad.com/l/dynphp?lp=abc12345") {
		t.Errorf("output missing URL: %q", out)
	}
}

func TestCreate_Quiet(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{
			"landing_page": map[string]any{"id": "lp1", "slug": "abc12345", "url": "u", "name": ""},
		})
	})

	cmd := testutil.Command(newCreateCmd(), testutil.Quiet(true))
	cmd.SetArgs([]string{"--product", "p1"})
	out := testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if strings.TrimSpace(out) != "" {
		t.Errorf("--quiet should suppress output, got: %q", out)
	}
}

func TestCreate_Plain(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.JSON(t, w, map[string]any{
			"landing_page": map[string]any{
				"id": "lp1", "slug": "abc12345",
				"url": "https://gumroad.com/l/dynphp?lp=abc12345", "name": "Spring",
			},
		})
	})

	cmd := testutil.Command(newCreateCmd(), testutil.PlainOutput())
	cmd.SetArgs([]string{"--product", "p1", "--name", "Spring"})
	out := testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if !strings.Contains(out, "abc12345\tSpring\t") {
		t.Errorf("plain output not tab-separated: %q", out)
	}
}

// --- Update ---

func TestUpdate_RequiresSlug(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach API")
	})

	cmd := newUpdateCmd()
	cmd.SetArgs([]string{})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing slug arg")
	}
}

func TestUpdate_RequiresAtLeastOneField(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach API")
	})

	cmd := newUpdateCmd()
	cmd.SetArgs([]string{"abc12345"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected at-least-one-field error, got nil")
	}
}

func TestUpdate_CorrectEndpointAndMethod(t *testing.T) {
	var gotMethod, gotPath, gotName string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		gotName = r.PostForm.Get("name")
		testutil.JSON(t, w, map[string]any{
			"landing_page": map[string]any{"id": "lp1", "slug": "abc12345"},
		})
	})

	cmd := newUpdateCmd()
	cmd.SetArgs([]string{"abc12345", "--name", "Renamed"})
	testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if gotMethod != "PUT" || gotPath != "/landing_pages/abc12345" {
		t.Errorf("got %s %s, want PUT /landing_pages/abc12345", gotMethod, gotPath)
	}
	if gotName != "Renamed" {
		t.Errorf("got name=%q, want Renamed", gotName)
	}
}

func TestUpdate_OnlySendsChangedFlags(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if _, ok := r.PostForm["description"]; ok {
			t.Errorf("description should not be sent when --description was not passed")
		}
		if _, ok := r.PostForm["position"]; ok {
			t.Errorf("position should not be sent when --position was not passed")
		}
		if r.PostForm.Get("custom_summary") != "Updated" {
			t.Errorf("expected custom_summary=Updated, got %q", r.PostForm.Get("custom_summary"))
		}
		testutil.JSON(t, w, map[string]any{
			"landing_page": map[string]any{"id": "lp1", "slug": "abc12345"},
		})
	})

	cmd := newUpdateCmd()
	cmd.SetArgs([]string{"abc12345", "--custom-summary", "Updated"})
	testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})
}

func TestUpdate_RejectsNegativePosition(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach API")
	})

	cmd := newUpdateCmd()
	cmd.SetArgs([]string{"abc12345", "--position", "-1"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "--position") {
		t.Fatalf("expected position validation error, got: %v", err)
	}
}

// --- Delete ---

func TestDelete_RequiresSlug(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach API")
	})

	cmd := newDeleteCmd()
	cmd.SetArgs([]string{})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing slug arg")
	}
}

func TestDelete_RequiresConfirmation(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach API without confirmation")
	})

	cmd := testutil.Command(newDeleteCmd(), testutil.NoInput(true))
	cmd.SetArgs([]string{"abc12345"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error without confirmation")
	}
	if !strings.Contains(err.Error(), "--yes") {
		t.Errorf("error should mention --yes: %v", err)
	}
}

func TestDelete_WithYes(t *testing.T) {
	var gotMethod, gotPath string
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		testutil.JSON(t, w, map[string]any{"landing_page": map[string]any{"id": "lp1", "slug": "abc12345"}})
	})

	cmd := testutil.Command(newDeleteCmd(), testutil.Yes(true))
	cmd.SetArgs([]string{"abc12345"})
	testutil.CaptureStdout(func() {
		if err := cmd.Execute(); err != nil {
			t.Fatalf("execute: %v", err)
		}
	})

	if gotMethod != "DELETE" || gotPath != "/landing_pages/abc12345" {
		t.Errorf("got %s %s, want DELETE /landing_pages/abc12345", gotMethod, gotPath)
	}
}

func TestDelete_APIError(t *testing.T) {
	testutil.Setup(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		testutil.JSON(t, w, map[string]any{"success": false, "message": "Not found"})
	})

	cmd := testutil.Command(newDeleteCmd(), testutil.Yes(true))
	cmd.SetArgs([]string{"missing12"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for 404")
	}
}
