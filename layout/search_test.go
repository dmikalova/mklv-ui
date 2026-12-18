package layout_test

import (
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
		`role="searchbox"`,
		`>h:dis &#34;x&#34;</textarea>`,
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

	if !strings.Contains(html, `<textarea id="q" name="q" rows="1"`) {
		t.Error("the field does not start with its id, name and type")
	}
}

func TestSearchBarFocus(t *testing.T) {
	t.Parallel()

	if html := render(t, layout.SearchBar(layout.Bar{})); strings.Contains(html, "data-mk-focus") {
		t.Error("a bar without Focus has data-mk-focus")
	}

	if html := render(
		t,
		layout.SearchBar(layout.Bar{Focus: true}),
	); !strings.Contains(
		html,
		"data-mk-focus",
	) {
		t.Error("a bar with Focus has no data-mk-focus")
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

// TestSearchBarCompleteAttrs checks that the field keeps one role, the
// searchbox, and no aria-expanded from the completion attributes: a
// searchbox does not allow aria-expanded.
func TestSearchBarCompleteAttrs(t *testing.T) {
	t.Parallel()

	html := render(t, layout.SearchBar(layout.Bar{Input: templ.Attributes{
		"role": "combobox", "aria-expanded": "false", "aria-controls": "q-ac",
	}}))
	if strings.Contains(html, "combobox") || strings.Contains(html, "aria-expanded") ||
		!strings.Contains(html, `aria-controls="q-ac"`) {
		t.Errorf("field attributes: %s", html)
	}
}
