// Package httpx holds the HTTP middleware that every site shares.
//
// Headers sets the security headers of each response. TrimSlash sends a
// path with a trailing slash to the path without it. A site wraps its routes
// once:
//
//	h := httpx.Headers(httpx.TrimSlash(mux))
//	return ratelimit.Wrap(compress.Wrap(h, compress.Default))
//
// Headers is the outer one, so the redirects get the headers too.
package httpx

import (
	"net/http"
	"strings"
)

// The default header values.
const (
	// HSTS is the Strict-Transport-Security value: two years, with the
	// subdomains.
	HSTS = "max-age=63072000; includeSubDomains"
	// Referrer is the Referrer-Policy value. Another origin gets the
	// origin only.
	Referrer = "strict-origin-when-cross-origin"
	// Frame is the X-Frame-Options value. No page can frame a page of the
	// site.
	Frame = "DENY"
	// NoSniff is the X-Content-Type-Options value.
	NoSniff = "nosniff"
)

// Option changes the headers that Headers sets.
type Option func(*config)

type header struct {
	name  string
	value func(*http.Request) string
}

type config struct {
	hsts     string
	referrer string
	frame    string
	extra    []header
}

// WithHSTS sets the Strict-Transport-Security value. An empty value turns
// the header off.
func WithHSTS(v string) Option {
	return func(c *config) { c.hsts = v }
}

// WithReferrer sets the Referrer-Policy value, such as "no-referrer". An
// empty value turns the header off.
func WithReferrer(v string) Option {
	return func(c *config) { c.referrer = v }
}

// WithFrame sets the X-Frame-Options value, such as "SAMEORIGIN". An empty
// value turns the header off.
func WithFrame(v string) Option {
	return func(c *config) { c.frame = v }
}

// With sets one more header on each response, such as a
// Content-Security-Policy.
func With(name, value string) Option {
	return WithFunc(name, func(*http.Request) string { return value })
}

// WithFunc sets one more header from the request, such as the
// X-Robots-Tag of robots.Tag. An empty value sets no header.
func WithFunc(name string, value func(*http.Request) string) Option {
	return func(c *config) { c.extra = append(c.extra, header{name, value}) }
}

// Headers sets the security headers on each response:
//
//   - X-Content-Type-Options: nosniff.
//   - Referrer-Policy: strict-origin-when-cross-origin.
//   - X-Frame-Options: DENY.
//   - Strict-Transport-Security: max-age=63072000; includeSubDomains, on
//     an HTTPS request only.
//
// The options change a value, turn a header off or add a header.
func Headers(next http.Handler, opts ...Option) http.Handler {
	c := config{hsts: HSTS, referrer: Referrer, frame: Frame}
	for _, o := range opts {
		o(&c)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", NoSniff)

		if c.referrer != "" {
			h.Set("Referrer-Policy", c.referrer)
		}

		if c.frame != "" {
			h.Set("X-Frame-Options", c.frame)
		}

		if c.hsts != "" && HTTPS(r) {
			h.Set("Strict-Transport-Security", c.hsts)
		}

		for _, e := range c.extra {
			if v := e.value(r); v != "" {
				h.Set(e.name, v)
			}
		}

		next.ServeHTTP(w, r)
	})
}

// HTTPS reports whether the client used HTTPS. Cloud Run ends the TLS
// connection and sets X-Forwarded-Proto. A browser ignores the
// Strict-Transport-Security header of a plain HTTP response, so a forged
// header does no harm.
func HTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// TrimSlash sends a GET or HEAD request for a path with a trailing slash,
// such as /syntax/, to the path without the trailing slashes, with 301. It keeps the query.
// The path / does not change. A path under one of the keep prefixes does
// not change, such as a file server that serves directories.
//
// A path that is not clean, such as //host/ or /a/../b/, does not change.
// So the redirect can never go to another host.
func TrimSlash(next http.Handler, keep ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if to, ok := trimmed(r, keep); ok {
			w.Header().Set("Location", to)
			w.WriteHeader(http.StatusMovedPermanently)

			return
		}

		next.ServeHTTP(w, r)
	})
}

// trimmed returns the target of a redirect for r, if it gets one.
func trimmed(r *http.Request, keep []string) (string, bool) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return "", false
	}

	p := r.URL.Path
	if p == "/" || !strings.HasSuffix(p, "/") {
		return "", false
	}

	for _, k := range keep {
		if strings.HasPrefix(p, k) {
			return "", false
		}
	}

	to := strings.TrimRight(r.URL.EscapedPath(), "/")
	if !clean(strings.TrimRight(p, "/")) || !clean(to) {
		return "", false
	}

	if r.URL.RawQuery != "" {
		to += "?" + r.URL.RawQuery
	}

	return to, true
}

// clean reports whether p is a plain absolute path: one leading slash, no
// empty, dot or dot-dot segment, and no backslash. A browser reads /\host
// as //host.
func clean(p string) bool {
	if !strings.HasPrefix(p, "/") || strings.ContainsRune(p, '\\') {
		return false
	}

	for seg := range strings.SplitSeq(p[1:], "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}

	return true
}
