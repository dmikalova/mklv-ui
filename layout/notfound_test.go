package layout_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/layout"
)

// home is a main view: a search page with a bar, a canonical path and the
// query of the request.
func home(s *layout.Site) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.Header().Set("ETag", `"home"`)
		w.WriteHeader(http.StatusOK)

		q := r.URL.Query().Get("q")
		page := layout.Page{
			Title:  "Search",
			Path:   "/",
			Middle: layout.SearchBar(layout.Bar{Query: q, Example: "t:action"}),
			Wide:   true,
		}

		_ = layout.Shell(s, page).Render(r.Context(), w)
	})
}

func TestNotFoundView(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Account = &layout.Account{
		Me:     "https://login.example/api/me",
		SignIn: "https://login.example/?return=",
		Views:  "https://login.example/api/view",
	}

	req := httptest.NewRequest(http.MethodGet, "/d/some-typo-name", nil)
	req.Header.Set("If-None-Match", `"home"`)
	req.URL.RawQuery = "q=" + layout.PathWords("some-typo-name")

	rec := httptest.NewRecorder()
	layout.NotFoundView(home(s)).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status %d, want 404", rec.Code)
	}

	h := rec.Header()
	if cc := h.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control %q, want no-store", cc)
	}

	if h.Get("ETag") != "" {
		t.Error("the 404 has an ETag")
	}

	html := rec.Body.String()
	contains(t, html,
		"<title>Page not found · KeyForge card gallery</title>",
		`<meta name="robots" content="noindex">`,
		`<div class="mk-middle mk-wide"><form id="bar"`,
		`>some typo name</textarea>`,
		`<p class="mk-not-found-note">Page not found</p>`,
		`data-not-found`,
	)

	for _, no := range []string{"canonical", "og:url", "nofollow"} {
		if strings.Contains(html, no) {
			t.Errorf("the 404 page has %s", no)
		}
	}

	if strings.Index(
		html,
		`<p class="mk-not-found-note"`,
	) < strings.Index(
		html,
		`id="mk-content"`,
	) {
		t.Error("the notice is not at the top of the content")
	}
}

func TestNotFoundViewKeepsAnError(t *testing.T) {
	t.Parallel()

	fail := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})

	rec := httptest.NewRecorder()
	layout.NotFoundView(fail).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want 500", rec.Code)
	}
}

func TestNotFoundViewImplicitStatus(t *testing.T) {
	t.Parallel()

	view := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !layout.IsNotFound(r.Context()) {
			t.Error("IsNotFound is false in the view")
		}

		_, _ = io.WriteString(w, "<p>home</p>")
	})

	rec := httptest.NewRecorder()
	layout.NotFoundView(view).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status %d, want 404", rec.Code)
	}
}

func TestShellIsNotA404(t *testing.T) {
	t.Parallel()

	html := render(t, layout.Shell(testSite(t), layout.Page{Path: "/"}))

	for _, no := range []string{`<p class="mk-not-found-note"`, "data-not-found", `content="noindex"`} {
		if strings.Contains(html, no) {
			t.Errorf("a normal page has %s", no)
		}
	}
}

func TestPathWords(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"some-typo-name":                 "some typo name",
		"/d/Some_Typo Name":              "d some typo name",
		"<script>alert(1)</script>":      "script alert 1 script",
		"/Ærembald's-Kühn":               "ærembald s kühn",
		"/":                              "",
		"/wp-login.php":                  "",
		"/.env":                          "",
		"a/b/c/d/e/f/g/h/i/j":            "a b c d e f g h",
		strings.Repeat("abcdefghij-", 9): strings.TrimSpace(strings.Repeat("abcdefghij ", 7)),
	} {
		if got := layout.PathWords(in); got != want {
			t.Errorf("PathWords(%q) = %q, want %q", in, got, want)
		}
	}
}
