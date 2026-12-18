package layout

import (
	"maps"

	"github.com/a-h/templ"
)

// Bar is a search bar: its query, its hint and the wiring of the site.
type Bar struct {
	// Query is the text in the field.
	Query string
	// Example is a short query, such as "house:dis". The empty field shows
	// "Try house:dis" as its hint. Give another example on each page load,
	// so the hint teaches the query language. It must fit the field on a
	// 390px phone.
	Example string
	// Hint is the hint of the empty field without an Example. The default
	// is "Search".
	Hint string
	// Label names the field for a screen reader. The default is "Query".
	Label string
	// Action is the URL that the form sends the query to. The default is
	// "/".
	Action string
	// Form are more attributes of the form, such as a Datastar submit.
	Form templ.Attributes
	// Input are more attributes of the field, such as a Datastar binding
	// and the combobox attributes of a completion list. The bar leaves out
	// an attribute that it sets itself, such as autocomplete="off".
	Input templ.Attributes
	// Drop is more content under the field, after the error line, such as
	// a completion list. It floats over the page and moves nothing.
	Drop templ.Component
	// List is more content after the field and the drop, such as the list
	// of a complete.Box. Its parent (the mk-qwrap class) is positioned.
	List templ.Component
	// Focus puts the caret in the field when the page loads, on a screen
	// with a mouse. A completion list opens only after a key or a click.
	Focus bool
}

// Placeholder returns the hint of the empty field.
func (b Bar) Placeholder() string {
	if b.Example != "" {
		return "Try " + b.Example
	}

	if b.Hint != "" {
		return b.Hint
	}

	return "Search"
}

func (b Bar) label() string {
	if b.Label != "" {
		return b.Label
	}

	return "Query"
}

func (b Bar) action() string {
	if b.Action != "" {
		return b.Action
	}

	return "/"
}

// standardAttrs are the attributes that SearchBar sets on the field. The
// field is a searchbox, so it drops the combobox role and aria-expanded of
// complete.Box.Attrs: a searchbox does not allow aria-expanded.
var standardAttrs = []string{
	"id", "name", "type", "value", "placeholder", "autocomplete", "autocapitalize",
	"spellcheck", "enterkeyhint", "aria-label", "data-mk-search", "data-mk-focus",
	"role", "aria-expanded",
}

// inputAttrs are the attributes of Input without the standard ones.
func (b Bar) inputAttrs() templ.Attributes {
	a := maps.Clone(b.Input)
	for _, k := range standardAttrs {
		delete(a, k)
	}

	return a
}
