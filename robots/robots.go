// Package robots serves the shared crawler policy of the mklv sites.
//
// The policy text lives here, so a change to it is one change for every
// site. A site routes robots.txt to a handler:
//
//	mux.Handle("GET /robots.txt", robots.Handler())
//
// Extra adds lines to the end of the policy. The last group of the public
// policy is "User-agent: *", so an extra line such as "Allow: /og.jpg"
// applies to the search engines.
//
// Tag gives the X-Robots-Tag header of a response. A page can be in an
// index. A query and the paths of NoIndex cannot.
package robots

import (
	_ "embed"
	"net/http"
	"strings"
)

// Public is the policy of a public site: search engines may index the
// pages, AI crawlers may not. The search engines skip a URL with a query,
// /api/, /batch and /results.
//
//go:embed public.txt
var Public string

// App is the policy of a host that serves an app and no public pages: no
// crawler gets access.
//
//go:embed app.txt
var App string

// CacheControl is the cache lifetime of robots.txt: one day.
const CacheControl = "public, max-age=86400"

// Option changes the policy that Handler serves.
type Option func(*config)

type config struct {
	policy   string
	extra    []string
	sitemaps []string
}

// Policy sets the base policy, Public or App. The default is Public.
func Policy(text string) Option {
	return func(c *config) { c.policy = text }
}

// Extra adds lines to the end of the policy, such as "Allow: /og.jpg".
func Extra(lines ...string) Option {
	return func(c *config) { c.extra = append(c.extra, lines...) }
}

// Sitemap adds a "Sitemap:" line with the absolute URL of a sitemap, such
// as "https://decks.keyforge.cards/sitemap.xml". A robots.txt is for one
// host, so give the sitemap of the host that serves it. The line goes after
// the groups, because it is not part of a group.
func Sitemap(url string) Option {
	return func(c *config) { c.sitemaps = append(c.sitemaps, url) }
}

// Text returns the policy with the options.
func Text(opts ...Option) string {
	c := config{policy: Public}
	for _, o := range opts {
		o(&c)
	}

	text := c.policy
	if len(c.extra) > 0 {
		text = strings.TrimRight(text, "\n") + "\n" + strings.Join(c.extra, "\n") + "\n"
	}

	if len(c.sitemaps) > 0 {
		text = strings.TrimRight(text, "\n") + "\n\n"
		for _, u := range c.sitemaps {
			text += "Sitemap: " + u + "\n"
		}
	}

	return text
}

// Handler serves the policy as robots.txt.
func Handler(opts ...Option) http.Handler {
	body := []byte(Text(opts...))

	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", CacheControl)
		_, _ = w.Write(body)
	})
}

// The X-Robots-Tag values. noai and noimageai are not a standard, but some
// AI crawlers read them.
const (
	TagPage    = "noai, noimageai"
	TagNoIndex = "noindex, nofollow, noai, noimageai"
)

// DefaultNoIndex holds the path prefixes that are not for an index. They
// match the Disallow lines of Public.
var DefaultNoIndex = []string{"/api/", "/batch", "/results"}

// Tag returns the X-Robots-Tag of a request. A request with a query, or with
// a path that starts with a prefix of noIndex, gets TagNoIndex. Other
// requests get TagPage.
func Tag(r *http.Request, noIndex ...string) string {
	if r.URL.RawQuery != "" {
		return TagNoIndex
	}

	for _, p := range noIndex {
		if strings.HasPrefix(r.URL.Path, p) {
			return TagNoIndex
		}
	}

	return TagPage
}

// Middleware sets the X-Robots-Tag header of each response from Tag.
func Middleware(next http.Handler, noIndex ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", Tag(r, noIndex...))
		next.ServeHTTP(w, r)
	})
}
