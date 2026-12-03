package robots_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/robots"
)

func get(t *testing.T, h http.Handler) *httptest.ResponseRecorder {
	t.Helper()

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("GET /robots.txt = %d, want 200", w.Code)
	}

	if got := w.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}

	if got := w.Header().Get("Cache-Control"); got != robots.CacheControl {
		t.Errorf("Cache-Control = %q", got)
	}

	return w
}

// TestHandler checks that the handler serves public.txt as it is.
func TestHandler(t *testing.T) {
	want, err := os.ReadFile("public.txt")
	if err != nil {
		t.Fatal(err)
	}

	if got := get(t, robots.Handler()).Body.String(); got != string(want) {
		t.Errorf("body = %q, want public.txt", got)
	}
}

// TestPublic pins the parts of the policy that the sites rely on.
func TestPublic(t *testing.T) {
	for _, line := range []string{
		"User-agent: GPTBot",
		"User-agent: ClaudeBot",
		"User-agent: Google-Extended",
		"Content-Signal: search=yes, ai-train=no, ai-input=no",
		"Disallow: /*?",
		"Disallow: /api/",
		"Disallow: /batch",
		"Disallow: /results",
	} {
		if !strings.Contains(robots.Public, line+"\n") {
			t.Errorf("Public has no %q", line)
		}
	}

	if !strings.HasSuffix(robots.Public, "Disallow: /results\n") {
		t.Error(`the last group of Public is not "User-agent: *"`)
	}
}

// TestExtra checks that an extra line goes to the end, in the
// "User-agent: *" group, as the gallery's "Allow: /og.jpg".
func TestExtra(t *testing.T) {
	got := get(t, robots.Handler(robots.Extra("Allow: /og.jpg"))).Body.String()
	if got != robots.Public+"Allow: /og.jpg\n" {
		t.Errorf("body = %q", got)
	}

	got = robots.Text(robots.Extra("Allow: /a"), robots.Extra("Allow: /b"))
	if !strings.HasSuffix(got, "Disallow: /results\nAllow: /a\nAllow: /b\n") {
		t.Errorf("Text = %q", got)
	}
}

// TestSitemap checks that the Sitemap line goes after the groups and after
// the extra lines, with a blank line before it.
func TestSitemap(t *testing.T) {
	const url = "https://decks.keyforge.cards/sitemap.xml"

	got := get(t, robots.Handler(robots.Sitemap(url))).Body.String()
	if got != robots.Public+"\nSitemap: "+url+"\n" {
		t.Errorf("body = %q", got)
	}

	got = robots.Text(robots.Sitemap(url), robots.Extra("Allow: /og.jpg"))
	if !strings.HasSuffix(got, "Disallow: /results\nAllow: /og.jpg\n\nSitemap: "+url+"\n") {
		t.Errorf("Text = %q", got)
	}

	if strings.Count(got, "Sitemap:") != 1 {
		t.Errorf("Text = %q", got)
	}
}

func TestApp(t *testing.T) {
	got := get(t, robots.Handler(robots.Policy(robots.App))).Body.String()
	if got != robots.App || !strings.Contains(got, "User-agent: *\n") ||
		!strings.HasSuffix(got, "Disallow: /\n") {
		t.Errorf("body = %q", got)
	}
}

func TestTag(t *testing.T) {
	cases := []struct {
		url, want string
	}{
		{"/", robots.TagPage},
		{"/card/123", robots.TagPage},
		{"/?q=house%3Abrobnar", robots.TagNoIndex},
		{"/api/cards", robots.TagNoIndex},
		{"/batch", robots.TagNoIndex},
		{"/results", robots.TagNoIndex},
		{"/random", robots.TagNoIndex},
	}

	noIndex := slices.Concat(robots.DefaultNoIndex, []string{"/random"})

	for _, c := range cases {
		r := httptest.NewRequest(http.MethodGet, c.url, nil)
		if got := robots.Tag(r, noIndex...); got != c.want {
			t.Errorf("Tag(%s) = %q, want %q", c.url, got, c.want)
		}
	}

	if got := robots.Tag(
		httptest.NewRequest(http.MethodGet, "/api/x", nil),
	); got != robots.TagPage {
		t.Errorf("Tag without prefixes = %q", got)
	}
}

func TestMiddleware(t *testing.T) {
	h := robots.Middleware(http.NotFoundHandler(), robots.DefaultNoIndex...)

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/results", nil))

	if got := w.Header().Get("X-Robots-Tag"); got != robots.TagNoIndex {
		t.Errorf("X-Robots-Tag = %q", got)
	}
}
