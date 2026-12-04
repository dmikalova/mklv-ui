package static_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/dmikalova/mklv-ui/static"
)

func site() fstest.MapFS {
	return fstest.MapFS{
		"css/app.css":          {Data: []byte("body{}")},
		"js/app.js":            {Data: []byte("console.log(1)")},
		"img/favicon.svg":      {Data: []byte("<svg></svg>")},
		"manifest.webmanifest": {Data: []byte("{}")},
	}
}

func lib() fstest.MapFS {
	return fstest.MapFS{"js/tz.js": {Data: []byte("tz()")}}
}

func get(h http.Handler, url string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))

	return w
}

func TestAsset(t *testing.T) {
	f := static.New(site(), static.Mount("mklv-ui/", lib()))

	css := f.Asset("css/app.css")
	if !strings.HasPrefix(css, "/static/css/app.css?v=") ||
		len(css) != len("/static/css/app.css?v=")+10 {
		t.Errorf("Asset = %q", css)
	}

	if got := f.Asset("mklv-ui/js/tz.js"); !strings.HasPrefix(got, "/static/mklv-ui/js/tz.js?v=") {
		t.Errorf("mounted Asset = %q", got)
	}

	if got := f.Asset("nope.css"); got != "/static/nope.css" {
		t.Errorf("missing Asset = %q", got)
	}

	if !f.HasAsset("js/app.js") || !f.HasAsset("mklv-ui/js/tz.js") || f.HasAsset("js/tz.js") {
		t.Error("HasAsset is wrong")
	}

	if f.Version("css/app.css") == f.Version("js/app.js") {
		t.Error("two files have one version")
	}

	if f.Base() != "/static/" {
		t.Errorf("Base = %q", f.Base())
	}
}

// TestHandler checks the cache lifetimes: a year for the current version, an
// hour for any other URL, and 404 for a name that is not a file.
func TestHandler(t *testing.T) {
	f := static.New(site(), static.Mount("mklv-ui/", lib()))
	h := http.NewServeMux()
	h.Handle("GET /static/", f.Handler())

	cases := []struct {
		url, cache string
		code       int
		body       string
	}{
		{f.Asset("css/app.css"), static.CacheVersioned, http.StatusOK, "body{}"},
		{"/static/css/app.css", static.CacheOther, http.StatusOK, "body{}"},
		{"/static/css/app.css?v=old", static.CacheOther, http.StatusOK, "body{}"},
		{f.Asset("mklv-ui/js/tz.js"), static.CacheVersioned, http.StatusOK, "tz()"},
		{"/static/nope.css", "", http.StatusNotFound, ""},
		{"/static/css/", "", http.StatusNotFound, ""},
		{"/static/js/tz.js", "", http.StatusNotFound, ""},
	}

	for _, c := range cases {
		w := get(h, c.url)
		if w.Code != c.code {
			t.Errorf("GET %s = %d, want %d", c.url, w.Code, c.code)

			continue
		}

		if got := w.Header().Get("Cache-Control"); c.cache != "" && got != c.cache {
			t.Errorf("GET %s: Cache-Control = %q, want %q", c.url, got, c.cache)
		}

		if c.body != "" && w.Body.String() != c.body {
			t.Errorf("GET %s: body = %q", c.url, w.Body.String())
		}
	}

	if got := get(
		h,
		f.Asset("css/app.css"),
	).Header().
		Get("Content-Type"); got != "text/css; charset=utf-8" {
		t.Errorf("CSS Content-Type = %q", got)
	}
}

func TestBase(t *testing.T) {
	f := static.New(site(), static.Base("/assets/"))
	if got := f.Asset("js/app.js"); !strings.HasPrefix(got, "/assets/js/app.js?v=") {
		t.Errorf("Asset = %q", got)
	}

	if w := get(f.Handler(), "/assets/js/app.js"); w.Code != http.StatusOK {
		t.Errorf("GET = %d", w.Code)
	}
}

func TestFile(t *testing.T) {
	f := static.New(site())

	w := get(f.File("img/favicon.svg"), "/favicon.svg")
	if w.Code != http.StatusOK || w.Body.String() != "<svg></svg>" {
		t.Errorf("GET /favicon.svg = %d %q", w.Code, w.Body.String())
	}

	if got := w.Header().Get("Cache-Control"); got != static.CacheOther {
		t.Errorf("Cache-Control = %q", got)
	}

	if got := w.Header().Get("Content-Type"); got != "image/svg+xml" {
		t.Errorf("Content-Type = %q", got)
	}

	w = get(f.File("manifest.webmanifest"), "/manifest.webmanifest")
	if got := w.Header().Get("Content-Type"); got != "application/manifest+json" {
		t.Errorf("manifest Content-Type = %q", got)
	}
}

func TestContentType(t *testing.T) {
	if got := static.ContentType("a.WEBMANIFEST"); got != "application/manifest+json" {
		t.Errorf("ContentType = %q", got)
	}

	if got := static.ContentType("a.unknownext"); got != "" {
		t.Errorf("ContentType = %q", got)
	}
}

func TestPanics(t *testing.T) {
	cases := map[string]func(){
		"missing file": func() { static.New(site()).File("nope") },
		"bad base":     func() { static.New(site(), static.Base("static")) },
		"bad prefix":   func() { static.New(site(), static.Mount("/x", lib())) },
		"empty prefix": func() { static.New(site(), static.Mount("", lib())) },
		"same name": func() {
			static.New(site(), static.Mount("x/", lib()), static.Mount("x/", lib()))
		},
	}

	for name, fn := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()

			fn()
		})
	}
}

func TestNilTree(t *testing.T) {
	f := static.New(nil, static.Mount("mklv-ui/", lib()))
	if !f.HasAsset("mklv-ui/js/tz.js") {
		t.Error("the mount is missing")
	}
}

func TestBytes(t *testing.T) {
	f := static.New(site(), static.Mount("mklv-ui/", lib()))

	if b, ok := f.Bytes("mklv-ui/js/tz.js"); !ok || string(b) != "tz()" {
		t.Errorf("Bytes = %q, %v", b, ok)
	}

	if _, ok := f.Bytes("nope.js"); ok {
		t.Error("Bytes found a missing file")
	}
}
