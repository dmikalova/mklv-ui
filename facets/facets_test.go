package facets_test

import (
	"bytes"
	"context"
	"io/fs"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/assets"
	"github.com/dmikalova/mklv-ui/facets"
	"github.com/dmikalova/mklv-ui/lazylink"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()

	var b bytes.Buffer
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	return b.String()
}

func sidebar() facets.Sidebar {
	return facets.Sidebar{
		ID:     "facets",
		Action: "@get(x)",
		Store:  "site.order",
		Head:   templ.Raw(`<p class="count">12 cards</p>`),
		Sections: []facets.Section{
			{
				Key: "Sort", Chips: true,
				Values: []facets.Value{
					{
						Label:  "Name",
						URL:    "/?q=sort:name",
						Action: "@get(sort)",
						Active: true,
						Place:  1,
						Mode:   facets.ModeAlpha,
					},
				},
			},
			{
				Key: "House", Order: facets.OrderNatural,
				Values: []facets.Value{
					{
						Label:   "Dis",
						N:       1234,
						URL:     "/house/dis",
						Follow:  true,
						Term:    "house:dis",
						Active:  true,
						Percent: 100,
					},
					{
						Label: "Mars",
						N:     0,
						URL:   "/?q=house:mars",
						Term:  "house:mars",
						Order: 1,
						Last:  true,
					},
				},
				More: []facets.Value{
					{
						Label:    "Logos",
						N:        3,
						URL:      "/?q=-house:logos",
						Term:     "house:logos",
						Excluded: true,
						Order:    2,
					},
				},
			},
			{Key: "Name", Wide: true, Body: templ.Raw(`<input id="name">`)},
			{Key: "Numbers", Fold: true, Body: templ.Raw(`<table></table>`)},
		},
	}
}

// TestValue pins the markup of a value: a link with the button role, the
// pressed state, the term and the action.
func TestValue(t *testing.T) {
	html := render(t, facets.View(sidebar()))

	for _, want := range []string{
		`<aside id="facets" class="mk-facets" aria-label="Filters" data-mk-facets="site.order">`,
		`<div class="mk-facets-head"><p class="count">12 cards</p></div>`,
		`href="/house/dis" role="button" class="active" aria-pressed="true" title="Remove the filter Dis" data-term="house:dis" data-on:click__prevent="@get(x)"`,
		`<span class="mk-facet-n">1,234</span>`,
		`data-mk-href="` + lazylink.Encode("/?q=house:mars") + `" tabindex="0" role="button" class="zero" aria-pressed="false" title="Add house:mars (Alt-click or long press to exclude)"`,
		`class="excluded" aria-pressed="true" title="Remove the exclusion of Logos"`,
		`<summary>1 more</summary>`,
		`data-on:click__prevent="@get(sort)"`,
		`<span class="mk-facet-place" aria-label="sort key 1">1</span>`,
		`<span class="mk-facet-mode" data-mode="alpha" aria-hidden="true"></span>`,
		`<section class="mk-facet" data-facet="House" data-sort="natural">`,
		`<button type="button" class="mk-facet-sort" data-mode="natural"`,
		`<section class="mk-facet mk-facet-wide" data-facet="Name"><h2> Name</h2><input id="name">`,
		`<details class="mk-facet mk-facet-fold" data-facet="Numbers"><summary><h2> Numbers</h2></summary><table></table>`,
		`<li data-o="1" data-n="0" data-last>`,
		`style="width:100%;"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in\n%s", want, html)
		}
	}

	if strings.Contains(html, "?q=") {
		t.Error("the URL of a filter is in the HTML")
	}
}

// TestStrips checks that narrow sections share a strip and a wide section
// stands alone, in order.
func TestStrips(t *testing.T) {
	html := render(t, facets.View(sidebar()))

	if n := strings.Count(html, `class="mk-facets-strip"`); n != 2 {
		t.Errorf("%d strips, want 2", n)
	}

	order := []string{
		`data-facet="Sort"`,
		`data-facet="House"`,
		`data-facet="Name"`,
		`data-facet="Numbers"`,
	}
	at := 0

	for _, o := range order {
		i := strings.Index(html[at:], o)
		if i < 0 {
			t.Fatalf("%s out of order", o)
		}

		at += i
	}
}

// TestDisabled checks the hint and the disabled class.
func TestDisabled(t *testing.T) {
	s := sidebar()
	s.Hint = "Fix the query to use the filters."
	html := render(t, facets.View(s))

	for _, want := range []string{
		`class="mk-facets mk-facets-disabled"`,
		`<p class="mk-facets-hint">Fix the query to use the filters.</p>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s", want)
		}
	}
}

func TestPercentAndCommas(t *testing.T) {
	for _, c := range []struct{ n, top, want int }{{5, 10, 50}, {0, 10, 0}, {3, 0, 0}, {20, 10, 100}} {
		if got := facets.Percent(c.n, c.top); got != c.want {
			t.Errorf("Percent(%d, %d) = %d, want %d", c.n, c.top, got, c.want)
		}
	}

	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 3623982: "3,623,982", -1: "-1"} {
		if got := facets.Commas(n); got != want {
			t.Errorf("Commas(%d) = %q, want %q", n, got, want)
		}
	}
}

// TestFiles checks that the script, the style sheet and the order icons are
// in the assets.
func TestFiles(t *testing.T) {
	for _, name := range []string{facets.JS, facets.CSS, "mklv-ui/img/sort-alpha.svg"} {
		if _, err := fs.Stat(assets.FS, strings.TrimPrefix(name, assets.Prefix)); err != nil {
			t.Error(err)
		}
	}
}

// TestToggle checks the phone button: it names the active filters and
// opens the body of the sidebar.
func TestToggle(t *testing.T) {
	html := render(t, facets.View(sidebar()))

	if !strings.Contains(html, `aria-controls="facets-body">Filters (2)</button>`) {
		t.Error("no toggle with the 2 active filters")
	}

	if !strings.Contains(html, `<div class="mk-facets-body" id="facets-body">`) {
		t.Error("no body with the id of the toggle")
	}
}
