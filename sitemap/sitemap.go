// Package sitemap serves the sitemap of a site in the sitemaps.org format.
//
// A provider gives the list of URLs. The list can come from a fixed list
// (Static) or from the data of the site at request time (a Provider func).
// A site routes two paths to one handler:
//
//	h := sitemap.Handler(sitemap.Static(sitemap.URL{Loc: "https://example.com/"}))
//	mux.Handle("GET "+sitemap.Path, h)
//	mux.Handle("GET "+sitemap.PartPattern, h)
//
// If the list fits in one file, /sitemap.xml is a urlset. If the list has
// more than MaxURLs URLs or more than MaxBytes bytes, /sitemap.xml is a
// sitemap index, and the parts are /sitemaps/1.xml, /sitemaps/2.xml and so
// on. Every URL in the list must be absolute and on the same host. The part
// URLs use the scheme and host of the first URL.
package sitemap

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// The paths that Handler serves.
const (
	// Path is the sitemap, or the sitemap index if the list has parts.
	Path = "/sitemap.xml"
	// PartPattern is the ServeMux pattern of the parts: /sitemaps/1.xml.
	PartPattern = "/sitemaps/{part}"
	partPrefix  = "/sitemaps/"
)

// The limits of one sitemap file from sitemaps.org.
const (
	MaxURLs  = 50_000
	MaxBytes = 50 * 1024 * 1024
)

// CacheControl is the cache lifetime of a sitemap: one day.
const CacheControl = "public, max-age=86400"

// ContentType is the media type of a sitemap.
const ContentType = "application/xml; charset=utf-8"

// URL is one page of the site. Loc is the absolute URL. LastMod is the date
// of the last change. A zero LastMod is not written: do not invent one.
type URL struct {
	Loc     string
	LastMod time.Time
}

// Provider gives the URLs of the site. Handler calls it for each request.
type Provider func(ctx context.Context) ([]URL, error)

// Static returns a provider for a fixed list, such as a list that the site
// builds at start.
func Static(urls ...URL) Provider {
	return func(context.Context) ([]URL, error) { return urls, nil }
}

// Option changes the handler.
type Option func(*config)

type config struct {
	maxURLs  int
	maxBytes int
}

// PartSize sets the most URLs in one file. It is for tests and for sites
// that want small parts. A value out of 1..MaxURLs is MaxURLs.
func PartSize(n int) Option {
	return func(c *config) {
		if n >= 1 && n <= MaxURLs {
			c.maxURLs = n
		}
	}
}

// Handler serves Path and the parts under PartPattern.
func Handler(p Provider, opts ...Option) http.Handler {
	c := config{maxURLs: MaxURLs, maxBytes: maxBytes}
	for _, o := range opts {
		o(&c)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urls, err := p(r.Context())
		if err != nil {
			http.Error(w, "sitemap: "+err.Error(), http.StatusInternalServerError)

			return
		}

		parts, err := c.split(urls)
		if err != nil {
			http.Error(w, "sitemap: "+err.Error(), http.StatusInternalServerError)

			return
		}

		body, ok := pick(r.URL.Path, urls, parts)
		if !ok {
			http.NotFound(w, r)

			return
		}

		w.Header().Set("Content-Type", ContentType)
		w.Header().Set("Cache-Control", CacheControl)
		_, _ = w.Write(body)
	})
}

// maxBytes is MaxBytes. A test can make it small.
var maxBytes = MaxBytes

// pick returns the body for a path: the urlset or the index for Path, or
// one part for /sitemaps/<n>.xml.
func pick(path string, urls []URL, parts []part) ([]byte, bool) {
	if path == Path {
		if len(parts) == 1 {
			return parts[0].body, true
		}

		return index(urls, parts), true
	}

	name, ok := strings.CutPrefix(path, partPrefix)
	if !ok || len(parts) < 2 {
		return nil, false
	}

	num, ok := strings.CutSuffix(name, ".xml")
	if !ok {
		return nil, false
	}

	n, err := strconv.Atoi(num)
	if err != nil || n < 1 || n > len(parts) || strconv.Itoa(n) != num {
		return nil, false
	}

	return parts[n-1].body, true
}

const (
	header      = `<?xml version="1.0" encoding="UTF-8"?>` + "\n"
	urlsetOpen  = `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n"
	urlsetClose = "</urlset>\n"
	indexOpen   = `<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n"
	indexClose  = "</sitemapindex>\n"
)

// part is one urlset file, with the newest LastMod in it.
type part struct {
	body    []byte
	lastMod time.Time
}

// errBase is the error for a URL that is not absolute http or https.
var errBase = errors.New("a URL is not absolute http or https")

// split encodes the URLs into urlset files within the limits.
func (c config) split(urls []URL) ([]part, error) {
	var (
		parts []part
		buf   bytes.Buffer
		count int
		last  time.Time
	)

	start := func() {
		buf.Reset()
		buf.WriteString(header)
		buf.WriteString(urlsetOpen)
		count = 0
		last = time.Time{}
	}

	flush := func() {
		buf.WriteString(urlsetClose)
		parts = append(parts, part{body: bytes.Clone(buf.Bytes()), lastMod: last})
	}

	start()

	for _, u := range urls {
		entry, err := encode("url", u)
		if err != nil {
			return nil, err
		}

		if count > 0 && (count == c.maxURLs || buf.Len()+len(entry)+len(urlsetClose) > c.maxBytes) {
			flush()
			start()
		}

		buf.Write(entry)

		count++

		if u.LastMod.After(last) {
			last = u.LastMod
		}
	}

	flush()

	return parts, nil
}

// index returns the sitemap index of the parts. The part URLs use the
// scheme and host of the first URL.
func index(urls []URL, parts []part) []byte {
	base, _ := url.Parse(urls[0].Loc)

	var buf bytes.Buffer

	buf.WriteString(header)
	buf.WriteString(indexOpen)

	for i, p := range parts {
		loc := base.Scheme + "://" + base.Host + partPrefix + strconv.Itoa(i+1) + ".xml"
		entry, _ := encode("sitemap", URL{Loc: loc, LastMod: p.lastMod})
		buf.Write(entry)
	}

	buf.WriteString(indexClose)

	return buf.Bytes()
}

// encode writes one <url> or <sitemap> element with the escaped loc.
func encode(tag string, u URL) ([]byte, error) {
	parsed, err := url.Parse(u.Loc)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return nil, fmt.Errorf("%w: %q", errBase, u.Loc)
	}

	var buf bytes.Buffer

	buf.WriteString("  <" + tag + "><loc>")

	if err := xml.EscapeText(&buf, []byte(u.Loc)); err != nil {
		return nil, err
	}

	buf.WriteString("</loc>")

	if !u.LastMod.IsZero() {
		buf.WriteString("<lastmod>" + LastMod(u.LastMod) + "</lastmod>")
	}

	buf.WriteString("</" + tag + ">\n")

	return buf.Bytes(), nil
}

// LastMod formats a time as a W3C date in UTC, such as 2026-12-03.
func LastMod(t time.Time) string {
	return t.UTC().Format(time.DateOnly)
}
