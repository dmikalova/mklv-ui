package theme

import (
	"bytes"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/static"
)

const testFavicon = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">
  <!-- A comment that the page does not need. -->
  <rect width="32" height="32" fill="{{primary-container}}" />
  <path d="M4 4h8" stroke="{{on-primary-container}}" />
</svg>
`

func testBundle(t *testing.T, mode Mode) *Bundle {
	t.Helper()
	b, err := NewBundle(Config{
		Default: "default",
		Mode:    mode,
		Variant: Fidelity,
		Cookie:  Cookie{Name: "kf-theme", Domain: "keyforge.cards"},
		Themes: []Spec{
			{Name: "default", Label: "Default", Seed: "#f5a623", Neutral: "#2b1d33"},
			{Name: "dis", Label: "Dis", Seed: "#ae295a", Secondary: "#494b4b"},
		},
		Favicon: testFavicon,
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func read(t *testing.T, fsys fs.FS, name string) string {
	t.Helper()
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestBundleSystemMode(t *testing.T) {
	t.Parallel()
	b := testBundle(t, System)
	if b.BaseMode() != Dark {
		t.Errorf("base mode = %q, want dark", b.BaseMode())
	}
	css := read(t, b.FS(), "theme.css")
	for _, want := range []string{
		":root,\n[data-theme=\"default\"] {",
		"[data-theme=\"dis\"][data-mode=\"light\"] {",
		"@media (prefers-color-scheme: light) {\n  :root:not([data-mode]) {\n    color-scheme: light;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("CSS does not contain %q", want)
		}
	}
	js := read(t, b.FS(), "theme.js")
	for _, want := range []string{
		`"base": "dark",`,
		`"mode": "system",`,
		`"modes": ["dark", "light"],`,
		`"favicons": {`,
		`"dis-light": "/static/mklv-theme/favicon/dis-light.svg?v=`,
		"mklv:theme",
		"favicon,",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("script does not contain %q", want)
		}
	}
	if got := len(b.Themes()); got != 4 {
		t.Errorf("got %d themes, want 4", got)
	}
}

func TestBundleFaviconURLsHaveTheVersion(t *testing.T) {
	t.Parallel()
	b := testBundle(t, System)
	files := static.New(nil, b.Mount())
	name := b.Favicon("dis", Light)
	if name != "mklv-theme/favicon/dis-light.svg" {
		t.Fatalf("Favicon = %q", name)
	}
	url := files.Asset(name)
	js := read(t, b.FS(), "theme.js")
	if !strings.Contains(js, `"dis-light": "`+url+`"`) {
		t.Errorf("script does not link %s", url)
	}
	rec := httptest.NewRecorder()
	files.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != static.CacheVersioned {
		t.Errorf("GET %s: %d %q", url, rec.Code, rec.Header().Get("Cache-Control"))
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("<rect")) ||
		bytes.Contains(rec.Body.Bytes(), []byte("{{")) {
		t.Errorf("favicon is not filled: %s", rec.Body.String())
	}
	if b.DefaultFavicon() != "mklv-theme/favicon/default-dark.svg" {
		t.Errorf("DefaultFavicon = %q", b.DefaultFavicon())
	}
	if b.Favicon("nope", Dark) != "" {
		t.Error("Favicon of an unknown theme is not empty")
	}
}

func TestBundleDarkDefault(t *testing.T) {
	t.Parallel()
	b := testBundle(t, Dark)
	css := read(t, b.FS(), "theme.css")
	if strings.Contains(css, "@media (prefers-color-scheme") {
		t.Error("a dark-only bundle has a system media query")
	}
	if strings.Contains(read(t, b.FS(), "theme.js"), `"dis-light"`) {
		t.Error("a dark-only bundle has light favicons")
	}
}

func TestBundleRejectsBadConfigs(t *testing.T) {
	t.Parallel()
	for name, cfg := range map[string]Config{
		"mode not built": {
			Default: "default", Mode: Light, Modes: []Mode{Dark},
			Cookie: Cookie{Name: "c"},
			Themes: []Spec{{Name: "default", Seed: "#f5a623"}},
		},
		"no default theme": {
			Default: "nope", Mode: System, Cookie: Cookie{Name: "c"},
			Themes: []Spec{{Name: "default", Seed: "#f5a623"}},
		},
		"bad favicon role": {
			Default: "default", Mode: Dark, Cookie: Cookie{Name: "c"},
			Themes:  []Spec{{Name: "default", Seed: "#f5a623"}},
			Favicon: "{{not-a-role}}",
		},
		"bad seed": {
			Default: "default", Mode: Dark, Cookie: Cookie{Name: "c"},
			Themes: []Spec{{Name: "default", Seed: "orange"}},
		},
	} {
		if _, err := NewBundle(cfg); err == nil {
			t.Errorf("%s: NewBundle accepted it", name)
		}
	}
}

func TestInlineSVG(t *testing.T) {
	t.Parallel()
	got := InlineSVG(testFavicon)
	for _, want := range []string{
		`fill="var(--primary-container)"`,
		`stroke="var(--on-primary-container)"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("inline SVG does not contain %q", want)
		}
	}
	if strings.Contains(got, "<!--") || strings.Contains(got, "{{") {
		t.Errorf("inline SVG keeps a comment or a placeholder: %s", got)
	}
	if testBundle(t, Dark).Mark() != got {
		t.Error("Mark is not the inline favicon")
	}
}
