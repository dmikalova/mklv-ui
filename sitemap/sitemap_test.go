package sitemap_test

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dmikalova/mklv-ui/sitemap"
)

type urlset struct {
	XMLName xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	URLs    []struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod"`
	} `xml:"url"`
}

type sitemapIndex struct {
	XMLName  xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 sitemapindex"`
	Sitemaps []struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod"`
	} `xml:"sitemap"`
}

func serve(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	mux := http.NewServeMux()
	mux.Handle("GET "+sitemap.Path, h)
	mux.Handle("GET "+sitemap.PartPattern, h)

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

	return w
}

func get(t *testing.T, h http.Handler, path string, v any) {
	t.Helper()

	w := serve(t, h, path)
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s = %d: %s", path, w.Code, w.Body)
	}

	if got := w.Header().Get("Content-Type"); got != sitemap.ContentType {
		t.Errorf("Content-Type = %q", got)
	}

	if got := w.Header().Get("Cache-Control"); got != sitemap.CacheControl {
		t.Errorf("Cache-Control = %q", got)
	}

	if !bytes.HasPrefix(w.Body.Bytes(), []byte(`<?xml version="1.0" encoding="UTF-8"?>`)) {
		t.Errorf("no XML declaration: %q", w.Body.String()[:40])
	}

	if err := xml.Unmarshal(w.Body.Bytes(), v); err != nil {
		t.Fatalf("GET %s: %v\n%s", path, err, w.Body)
	}
}

func urls(n int) []sitemap.URL {
	out := make([]sitemap.URL, n)
	for i := range out {
		out[i] = sitemap.URL{Loc: fmt.Sprintf("https://example.com/card/%d", i)}
	}

	return out
}

// TestSmall checks one urlset with an escaped URL and an optional lastmod.
func TestSmall(t *testing.T) {
	day := time.Date(2026, 12, 3, 15, 4, 0, 0, time.UTC)
	h := sitemap.Handler(sitemap.Static(
		sitemap.URL{Loc: "https://example.com/"},
		sitemap.URL{Loc: "https://example.com/a?x=1&y=<2>", LastMod: day},
	))

	var got urlset

	get(t, h, "/sitemap.xml", &got)

	if len(got.URLs) != 2 {
		t.Fatalf("urls = %+v", got.URLs)
	}

	if got.URLs[0].Loc != "https://example.com/" || got.URLs[0].LastMod != "" {
		t.Errorf("url 0 = %+v", got.URLs[0])
	}

	if got.URLs[1].Loc != "https://example.com/a?x=1&y=<2>" || got.URLs[1].LastMod != "2026-12-03" {
		t.Errorf("url 1 = %+v", got.URLs[1])
	}

	raw := serve(t, h, "/sitemap.xml").Body.String()
	if !strings.Contains(raw, "a?x=1&amp;y=&lt;2&gt;") {
		t.Errorf("not escaped: %s", raw)
	}

	if w := serve(t, h, "/sitemaps/1.xml"); w.Code != http.StatusNotFound {
		t.Errorf("part of a small sitemap = %d, want 404", w.Code)
	}
}

// TestSplitCount checks the index and the parts at the URL count limit.
func TestSplitCount(t *testing.T) {
	list := urls(sitemap.MaxURLs + 1)
	list[sitemap.MaxURLs].LastMod = time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	h := sitemap.Handler(sitemap.Static(list...))

	var idx sitemapIndex

	get(t, h, "/sitemap.xml", &idx)

	if len(idx.Sitemaps) != 2 ||
		idx.Sitemaps[0].Loc != "https://example.com/sitemaps/1.xml" ||
		idx.Sitemaps[1].Loc != "https://example.com/sitemaps/2.xml" {
		t.Fatalf("index = %+v", idx.Sitemaps)
	}

	if idx.Sitemaps[0].LastMod != "" || idx.Sitemaps[1].LastMod != "2026-11-30" {
		t.Errorf("index lastmod = %+v", idx.Sitemaps)
	}

	var one, two urlset

	get(t, h, "/sitemaps/1.xml", &one)
	get(t, h, "/sitemaps/2.xml", &two)

	if len(one.URLs) != sitemap.MaxURLs || len(two.URLs) != 1 {
		t.Errorf("part sizes = %d, %d", len(one.URLs), len(two.URLs))
	}

	if two.URLs[0].Loc != list[sitemap.MaxURLs].Loc {
		t.Errorf("part 2 = %+v", two.URLs)
	}

	for _, p := range []string{"/sitemaps/0.xml", "/sitemaps/3.xml", "/sitemaps/01.xml", "/sitemaps/1"} {
		if w := serve(t, h, p); w.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", p, w.Code)
		}
	}
}

// TestPartSize checks the option and that every URL is in one part.
func TestPartSize(t *testing.T) {
	h := sitemap.Handler(sitemap.Static(urls(7)...), sitemap.PartSize(3))

	var idx sitemapIndex

	get(t, h, "/sitemap.xml", &idx)

	if len(idx.Sitemaps) != 3 {
		t.Fatalf("parts = %d, want 3", len(idx.Sitemaps))
	}

	seen := 0

	for i := range idx.Sitemaps {
		var part urlset

		get(t, h, fmt.Sprintf("/sitemaps/%d.xml", i+1), &part)

		for _, u := range part.URLs {
			if want := fmt.Sprintf("https://example.com/card/%d", seen); u.Loc != want {
				t.Errorf("url %d = %s", seen, u.Loc)
			}

			seen++
		}
	}

	if seen != 7 {
		t.Errorf("urls in parts = %d, want 7", seen)
	}
}

// TestSplitBytes checks that no file goes over the byte limit.
func TestSplitBytes(t *testing.T) {
	const limit = 1000

	defer sitemap.SetMaxBytes(limit)()

	h := sitemap.Handler(sitemap.Static(urls(50)...))

	var idx sitemapIndex

	get(t, h, "/sitemap.xml", &idx)

	if len(idx.Sitemaps) < 2 {
		t.Fatalf("parts = %d, want more than 1", len(idx.Sitemaps))
	}

	total := 0

	for i := range idx.Sitemaps {
		w := serve(t, h, fmt.Sprintf("/sitemaps/%d.xml", i+1))
		if w.Body.Len() > limit {
			t.Errorf("part %d is %d bytes", i+1, w.Body.Len())
		}

		var part urlset
		if err := xml.Unmarshal(w.Body.Bytes(), &part); err != nil {
			t.Fatal(err)
		}

		total += len(part.URLs)
	}

	if total != 50 {
		t.Errorf("urls in parts = %d, want 50", total)
	}
}

// TestProvider checks that the handler calls the provider per request and
// reports its errors and bad URLs as 500.
func TestProvider(t *testing.T) {
	calls := 0
	h := sitemap.Handler(func(context.Context) ([]sitemap.URL, error) {
		calls++

		return urls(calls), nil
	})

	for want := 1; want <= 2; want++ {
		var got urlset

		get(t, h, "/sitemap.xml", &got)

		if len(got.URLs) != want {
			t.Errorf("call %d: %d urls", want, len(got.URLs))
		}
	}

	fail := sitemap.Handler(func(context.Context) ([]sitemap.URL, error) {
		return nil, errors.New("no data")
	})
	if w := serve(t, fail, "/sitemap.xml"); w.Code != http.StatusInternalServerError {
		t.Errorf("provider error = %d", w.Code)
	}

	for _, loc := range []string{"/relative", "ftp://example.com/", "https://"} {
		bad := sitemap.Handler(sitemap.Static(sitemap.URL{Loc: loc}))
		if w := serve(t, bad, "/sitemap.xml"); w.Code != http.StatusInternalServerError {
			t.Errorf("bad URL %q = %d", loc, w.Code)
		}
	}
}

// TestEmpty checks that an empty list is an empty urlset.
func TestEmpty(t *testing.T) {
	var got urlset

	get(t, sitemap.Handler(sitemap.Static()), "/sitemap.xml", &got)

	if len(got.URLs) != 0 {
		t.Errorf("urls = %+v", got.URLs)
	}
}
