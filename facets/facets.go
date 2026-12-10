// Package facets is the filter sidebar of a search page: sections of
// values with counts and bars, a "N more" list, chips, and the order of the
// values. The site gives the sections, the values, the counts and the URLs.
// The script in the assets package does the rest in the browser.
//
// A value is a link to the page of the query with its term toggled, so a
// crawler and a page without scripts reach the search. With scripts a
// click runs the Datastar action of the sidebar, so the value is a toggle
// button: it has role="button" and aria-pressed, and Space presses it. An
// Alt-click or a long press excludes the value: facets.js puts a minus
// before the term (mkfacets.term).
//
// A site adds the script and the style sheet to its frame:
//
//	Scripts: []string{facets.JS}, Styles: []string{facets.CSS}
//
// and renders the sidebar:
//
//	@facets.View(facets.Sidebar{
//		ID:     "facets",
//		Action: "@get('/results?op=toggle&term=' + encodeURIComponent(mkfacets.term(el, evt)))",
//		Sections: sections,
//	})
//
// On a phone (720px or less) the narrow sections sit in a strip of two
// columns that scrolls sideways, and a long section scrolls inside a box
// of a fixed height. A wide section takes the whole width.
package facets

import (
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/assets"
)

// The names of the browser files in the site's static tree, with
// assets.Prefix.
const (
	// JS runs the sidebar: the order of the values, the long press, and
	// the Space key of a value.
	JS = assets.Prefix + "js/facets.js"
	// CSS styles the sidebar. It uses theme roles only.
	CSS = assets.Prefix + "css/facets.css"
)

// The orders of the values of a section. The reader changes the order with
// the section heading. The browser keeps the choice.
const (
	// OrderNone has no order button: the values keep the server order.
	OrderNone = ""
	// OrderNatural is the server order first, such as the sets by
	// release.
	OrderNatural = "natural"
	// OrderCount is the largest count first.
	OrderCount = "count"
)

// The order marks of a chip (Value.Mode). The style sheet draws each one.
const (
	ModeNatural = "natural"
	ModeAlpha   = "alpha"
	ModeRAlpha  = "ralpha"
	ModeCount   = "count"
	ModeRCount  = "rcount"
)

// Sidebar is the whole sidebar.
type Sidebar struct {
	// ID is the id of the aside element.
	ID string
	// Label names the sidebar for a screen reader. The default is
	// "Filters".
	Label string
	// Class adds classes to the aside element, such as the site's own
	// class name.
	Class string
	// Action is the Datastar expression of a click on a value. In it, el
	// is the value and evt the click. mkfacets.term(el, evt) is the term of
	// the value, with a minus for an Alt-click or a long press.
	Action string
	// Store is the localStorage key of the orders that the reader chose.
	// The default is "mkfacets.order".
	Store string
	// Hint is a line above the sections, such as "Fix the query to use
	// the filters". With a hint the sidebar is disabled.
	Hint string
	// Disabled dims the sections and turns off the values.
	Disabled bool
	// Head is an optional part above the sections, such as the result
	// count. It stays in view on a phone, above the Filters button.
	Head templ.Component
	// Sections are the sections, in order.
	Sections []Section
}

// Section is one group of the sidebar, such as the houses.
type Section struct {
	// Key names the section in the stored orders, such as "House".
	Key string
	// Title is the heading. The default is Key.
	Title string
	// Icon is the icon before the heading, or the zero Icon.
	Icon Icon
	// Order is the default order of the values: OrderNatural, OrderCount,
	// or OrderNone for a section without an order button.
	Order string
	// Chips shows the values as a row of small chips, such as the sort
	// keys. A chip has no bar and no count.
	Chips bool
	// Values are the values in view.
	Values []Value
	// More are the values after the first ones, in a closed "N more"
	// list. A new order keeps as many values in view.
	More []Value
	// Body is an optional part under the heading, before the values, such
	// as a text box or a table of number ranges.
	Body templ.Component
	// Wide takes the whole width of the sidebar on a phone, out of the
	// strip of two columns. Use it for a section with a text box.
	Wide bool
	// Fold makes the section a disclosure: a click on the heading opens
	// and closes it. A fold section has no order button.
	Fold bool
	// Open is the first state of a fold section.
	Open bool
}

// Value is one value of a section.
type Value struct {
	Label string
	// N is the count of the value, or -1 for no count.
	N int
	// URL is the page of the query with the term toggled. It is the link
	// of the value without scripts.
	URL string
	// Follow lets a search engine follow URL, such as a link to a browse
	// page. The other links have rel="nofollow".
	Follow bool
	// Term is the query term of the value. A value with a term can be
	// excluded with an Alt-click or a long press.
	Term string
	// Active is true when the query selects the value.
	Active bool
	// Excluded is true when the query excludes the value.
	Excluded bool
	// Percent is the width of the bar: the count as a part of the largest
	// count of the section, from 0 to 100.
	Percent int
	// Icon is the icon of the value, or the zero Icon.
	Icon Icon
	// Order is the place of the value in the server order.
	Order int
	// Title is the tooltip. The default tells what a click does.
	Title string
	// Action is the Datastar expression of a click, in place of the
	// Action of the sidebar, such as a sort chip.
	Action string
	// Place is the place of a chip in a list, from 1, or 0. A chip shows
	// it in a small badge, such as the place of a sort key.
	Place int
	// Mode is the order mark of a chip, such as ModeAlpha, or "".
	Mode string
	// Last keeps the value at the end of the section in every order, such as
	// "(no artist)".
	Last bool
}

// Icon is the icon of a value or a heading. A mask icon draws in the text
// color.
type Icon struct {
	URL  string
	Mask bool
	// Blank is an empty space the size of an icon. It lines up a value
	// without an icon with the values that have one.
	Blank bool
}

// Percent returns the bar width of n for the largest count top.
func Percent(n, top int) int {
	if top <= 0 || n <= 0 {
		return 0
	}

	return min(100, n*100/top)
}

// group is a run of sections: one wide section, or narrow sections that
// share a strip.
type group struct {
	wide     bool
	sections []Section
}

// groups splits the sections into wide ones and strips of narrow ones, in
// order.
func groups(ss []Section) []group {
	var out []group

	for _, s := range ss {
		if !s.Wide && len(out) > 0 && !out[len(out)-1].wide {
			out[len(out)-1].sections = append(out[len(out)-1].sections, s)

			continue
		}

		out = append(out, group{wide: s.Wide, sections: []Section{s}})
	}

	return out
}

func (s Sidebar) label() string {
	if s.Label == "" {
		return "Filters"
	}

	return s.Label
}

func (s Sidebar) store() string {
	if s.Store == "" {
		return "mkfacets.order"
	}

	return s.Store
}

func (s Sidebar) class() string {
	c := "mk-facets"
	if s.Disabled || s.Hint != "" {
		c += " mk-facets-disabled"
	}

	if s.Class != "" {
		c += " " + s.Class
	}

	return c
}

func (s Section) title() string {
	if s.Title == "" {
		return s.Key
	}

	return s.Title
}

func (s Section) class() string {
	c := "mk-facet"
	if s.Chips {
		c += " mk-facet-chips"
	}

	if s.Wide {
		c += " mk-facet-wide"
	}

	return c
}

// sortable reports whether the section has an order button.
func (s Section) sortable() bool {
	return s.Order != OrderNone && !s.Fold && !s.Chips
}

func (v Value) title() string {
	switch {
	case v.Title != "":
		return v.Title
	case v.Term == "":
		return ""
	case v.Active:
		return "Remove the filter " + v.Label
	case v.Excluded:
		return "Remove the exclusion of " + v.Label
	}

	return "Add " + v.Term + " (Alt-click or long press to exclude)"
}

func (v Value) class() string {
	var c []string
	if v.Active {
		c = append(c, "active")
	}

	if v.Excluded {
		c = append(c, "excluded")
	}

	if v.N == 0 && !v.Active && !v.Excluded {
		c = append(c, "zero")
	}

	return strings.Join(c, " ")
}

func (v Value) action(s Sidebar) string {
	if v.Action != "" {
		return v.Action
	}

	return s.Action
}

func (v Value) rel() string {
	if v.Follow {
		return ""
	}

	return "nofollow"
}

func (i Icon) maskStyle() templ.SafeCSS {
	// The URL has no quotes: templ escapes quotes in a style attribute,
	// and icon URLs have no spaces, quotes or parentheses.
	return templ.SafeCSS("--mk-ico:url(" + i.URL + ")")
}

func barStyle(p int) templ.SafeCSS {
	return templ.SafeCSS("width:" + strconv.Itoa(p) + "%")
}

// Commas writes n with a comma between each group of three digits.
func Commas(n int) string {
	s := strconv.Itoa(n)
	if n < 0 {
		return s
	}

	var b strings.Builder

	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}

		b.WriteRune(r)
	}

	return b.String()
}

// active returns the number of values that the query filters on, as
// selected or as excluded. A chip section, such as the sort keys, is not a
// filter.
func (s Sidebar) active() int {
	n := 0

	for _, sec := range s.Sections {
		if sec.Chips {
			continue
		}

		for _, v := range slices.Concat(sec.Values, sec.More) {
			if v.Active || v.Excluded {
				n++
			}
		}
	}

	return n
}

// toggleText is the text of the button that opens the sidebar on a phone:
// "Filters", with the number of active filters.
func (s Sidebar) toggleText() string {
	if n := s.active(); n > 0 {
		return s.label() + " (" + strconv.Itoa(n) + ")"
	}

	return s.label()
}

// bodyID is the id of the part of the sidebar that the phone button opens.
func (s Sidebar) bodyID() string {
	if s.ID == "" {
		return "mk-facets-body"
	}

	return s.ID + "-body"
}
