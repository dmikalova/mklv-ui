package layout_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/layout"
)

func TestSearchBar(t *testing.T) {
	t.Parallel()

	html := render(t, layout.SearchBar(layout.Bar{
		Query:   `h:dis "x"`,
		Example: "house:dis",
		Form:    templ.Attributes{"data-on:submit__prevent": "@get('/results')"},
		Input:   templ.Attributes{"data-bind:q": true, "autocomplete": "on", "id": "x"},
		Drop:    templ.Raw(`<ul id="ac"></ul>`),
		List:    templ.Raw(`<ul id="q-ac"></ul>`),
	}))

	contains(
		t,
		html,
		`<form id="bar" class="mk-query" action="/" method="get" role="search" data-on:submit__prevent="@get(&#39;/results&#39;)">`,
		`id="q"`,
		`name="q"`,
		`type="search"`,
		`value="h:dis &#34;x&#34;"`,
		`placeholder="Try house:dis"`,
		`aria-label="Query"`,
		`data-mk-search`,
		`data-bind:q`,
		`<button type="button" class="mk-qclear" aria-label="Clear the search" title="Clear" data-mk-qclear hidden></button>`,
		`<div class="mk-qdrop"><p id="qerror" class="mk-qerror" role="status"></p><ul id="ac"></ul></div><ul id="q-ac"></ul></div>`,
		`<button type="submit" class="mk-button mk-primary">Search</button>`,
	)

	if strings.Contains(html, `autocomplete="on"`) || strings.Contains(html, `id="x"`) {
		t.Error("Input changes a standard attribute")
	}

	if !strings.Contains(html, `<input id="q" name="q" type="search"`) {
		t.Error("the field does not start with its id, name and type")
	}
}

func TestBarPlaceholder(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		bar  layout.Bar
		want string
	}{
		{layout.Bar{}, "Search"},
		{layout.Bar{Hint: "Search cards"}, "Search cards"},
		{layout.Bar{Hint: "Search cards", Example: "t:action"}, "Try t:action"},
	} {
		if got := tc.bar.Placeholder(); got != tc.want {
			t.Errorf("Placeholder(%+v) = %q, want %q", tc.bar, got, tc.want)
		}
	}
}

func TestQueryError(t *testing.T) {
	t.Parallel()

	contains(t, render(t, layout.QueryError("no field x")),
		`<p id="qerror" class="mk-qerror" role="status">no field x</p>`)
}

func TestSkipLink(t *testing.T) {
	t.Parallel()

	s := testSite(t)

	html := render(t, layout.Shell(s, layout.Page{}))
	contains(t, html, `<a class="mk-skip" href="#mk-content">Skip to content</a>`,
		`<div id="mk-content" class="mk-content"></div>`)

	if strings.Index(html, `class="mk-skip"`) > strings.Index(html, `id="mk-header"`) {
		t.Error("the skip link is not before the header")
	}

	html = render(t, layout.Shell(s, layout.Page{Results: "grid"}))
	contains(t, html, `<a class="mk-skip" href="#grid">Skip to results</a>`)
}

func TestNotFoundKeepsTheBar(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.NotFoundPage = func(r *http.Request) layout.Page {
		return layout.Page{
			Title:   "Not this title",
			Path:    r.URL.Path,
			Middle:  layout.SearchBar(layout.Bar{Example: "t:action"}),
			Wide:    true,
			NoIndex: false,
		}
	}

	rec := httptest.NewRecorder()
	layout.NotFoundHandler(s).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status %d, want 404", rec.Code)
	}

	html := rec.Body.String()
	contains(t, html,
		"<title>Page not found · KeyForge card gallery</title>",
		`<meta name="robots" content="noindex, nofollow">`,
		`<div class="mk-middle mk-wide"><form id="bar"`,
		`placeholder="Try t:action"`,
		"<h1>Page not found</h1>",
	)

	if strings.Contains(html, "canonical") {
		t.Error("the 404 page has a canonical link")
	}
}
