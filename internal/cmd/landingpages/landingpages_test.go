package landingpages

import (
	"net/http"
	"strings"
	"testing"

	"github.com/antiwork/gumroad-cli/internal/testutil"
)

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
