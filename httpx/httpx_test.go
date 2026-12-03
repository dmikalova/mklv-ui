package httpx_test

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/dmikalova/mklv-ui/httpx"
)

func ok(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

func serve(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	return w
}

// TestHeadersDefaults checks the default headers, and that HSTS is only on
// an HTTPS request.
func TestHeadersDefaults(t *testing.T) {
	h := httpx.Headers(http.HandlerFunc(ok))

	plain := serve(h, httptest.NewRequest(http.MethodGet, "/", nil)).Header()

	want := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
		"X-Frame-Options":        "DENY",
	}
	for k, v := range want {
		if got := plain.Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}

	if got := plain.Get("Strict-Transport-Security"); got != "" {
		t.Errorf("HSTS on plain HTTP: %q", got)
	}

	proxied := httptest.NewRequest(http.MethodGet, "/", nil)
	proxied.Header.Set("X-Forwarded-Proto", "https")

	direct := httptest.NewRequest(http.MethodGet, "/", nil)
	direct.TLS = &tls.ConnectionState{}

	for name, r := range map[string]*http.Request{"proxied": proxied, "direct": direct} {
		got := serve(h, r).Header().Get("Strict-Transport-Security")
		if got != "max-age=63072000; includeSubDomains" {
			t.Errorf("%s HTTPS: HSTS = %q", name, got)
		}
	}
}

// TestHeadersOptions checks that the options change, add and turn off the
// headers.
func TestHeadersOptions(t *testing.T) {
	h := httpx.Headers(http.HandlerFunc(ok),
		httpx.WithReferrer("no-referrer"),
		httpx.WithFrame(""),
		httpx.WithHSTS(""),
		httpx.With("Cross-Origin-Opener-Policy", "same-origin"),
		httpx.WithFunc("X-Robots-Tag", func(r *http.Request) string {
			if r.URL.RawQuery != "" {
				return "noindex"
			}

			return ""
		}),
	)

	r := httptest.NewRequest(http.MethodGet, "/?q=x", nil)
	r.Header.Set("X-Forwarded-Proto", "https")
	got := serve(h, r).Header()

	for k, v := range map[string]string{
		"X-Content-Type-Options":     "nosniff",
		"Referrer-Policy":            "no-referrer",
		"X-Frame-Options":            "",
		"Strict-Transport-Security":  "",
		"Cross-Origin-Opener-Policy": "same-origin",
		"X-Robots-Tag":               "noindex",
	} {
		if got.Get(k) != v {
			t.Errorf("%s = %q, want %q", k, got.Get(k), v)
		}
	}

	if _, set := serve(h, httptest.NewRequest(http.MethodGet, "/", nil)).Header()["X-Robots-Tag"]; set {
		t.Error("an empty WithFunc value set the header")
	}
}

// TestTrimSlash checks the redirects, the paths that do not change, and
// that a redirect never leaves the host.
func TestTrimSlash(t *testing.T) {
	h := httpx.TrimSlash(http.HandlerFunc(ok), "/files/")

	moved := map[string]string{
		"/syntax/":           "/syntax",
		"/d/abc/":            "/d/abc",
		"/syntax/?q=a+b&x=1": "/syntax?q=a+b&x=1",
		"/syntax//":          "/syntax",
		"/a%20b/":            "/a%20b",
	}
	for from, to := range moved {
		w := serve(h, httptest.NewRequest(http.MethodGet, from, nil))
		if w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != to {
			t.Errorf("GET %s: %d %q, want 301 %q", from, w.Code, w.Header().Get("Location"), to)
		}
	}

	if w := serve(
		h,
		httptest.NewRequest(http.MethodHead, "/syntax/", nil),
	); w.Code != http.StatusMovedPermanently {
		t.Errorf("HEAD /syntax/: %d, want 301", w.Code)
	}

	for _, p := range []string{"/", "/syntax", "/files/", "/files/a/", "/?q=x"} {
		if w := serve(h, httptest.NewRequest(http.MethodGet, p, nil)); w.Code != http.StatusOK {
			t.Errorf("GET %s: %d, want 200", p, w.Code)
		}
	}

	if w := serve(
		h,
		httptest.NewRequest(http.MethodPost, "/syntax/", nil),
	); w.Code != http.StatusOK {
		t.Errorf("POST /syntax/: %d, want 200", w.Code)
	}

	// These paths could send a browser to another host.
	for _, p := range []string{"//evil.example/", "/%2F%2Fevil.example/", "/%5Cevil.example/", "/a/../b/", "/./b/"} {
		u, err := url.Parse(p)
		if err != nil {
			t.Fatal(err)
		}

		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.URL = u

		if w := serve(h, r); w.Code != http.StatusOK {
			t.Errorf("GET %s: %d %q, want no redirect", p, w.Code, w.Header().Get("Location"))
		}
	}
}

// TestTogether checks that the redirect gets the headers when Headers is
// the outer handler.
func TestTogether(t *testing.T) {
	h := httpx.Headers(httpx.TrimSlash(http.HandlerFunc(ok)))

	r := httptest.NewRequest(http.MethodGet, "/syntax/", nil)
	r.Header.Set("X-Forwarded-Proto", "https")

	w := serve(h, r)
	if w.Code != http.StatusMovedPermanently || w.Header().Get("Strict-Transport-Security") == "" {
		t.Errorf("redirect: %d, HSTS %q", w.Code, w.Header().Get("Strict-Transport-Security"))
	}
}
