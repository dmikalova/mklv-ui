// Package complete is the autocomplete of a text field: an accessible
// combobox (the ARIA 1.2 pattern) with a list of suggestions under the
// field. The site gives the data, such as the fields and values of its
// query language and the URL of a name list. The script in the assets
// package does the rest in the browser.
//
// A site adds the script and the style sheet to its frame:
//
//	Scripts: []string{complete.JS}, Styles: []string{complete.CSS}
//
// and puts the attributes on the field and the list next to it:
//
//	box := complete.Box{ID: "q-ac", Data: data}
//	<div class="mk-ac-wrap">
//		<input id="q" { box.Attrs()... }/>
//		@box.List()
//	</div>
//
// The list is absolute under its nearest positioned parent, so the parent
// of the field needs position: relative (the mk-ac-wrap class).
//
// The keys: the arrow keys choose a suggestion, Enter or Tab takes it, and
// Esc closes the list. Enter without a chosen suggestion is the field's own
// Enter, such as a form submit. A taken suggestion sends an input event, so
// a live search updates.
//
// A ModeChips field is a list of names, such as the cards of a ruling. The
// script hides the field and puts a box of chips and a text box after it.
// A comma, Enter or Tab takes the best name, Backspace in an empty text box
// removes the last chip, and the field keeps the names split by commas. A
// change of the names sends a change event on the field. With Data.Peek,
// each chip and suggestion shows its card view on a hover (peek.js).
package complete

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"strings"

	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/assets"
)

// The names of the browser files in the site's static tree, with
// assets.Prefix.
const (
	// JS runs every field with Box.Attrs.
	JS = assets.Prefix + "js/complete.js"
	// CSS styles the list. It uses theme roles only.
	CSS = assets.Prefix + "css/complete.css"
)

// The modes of a Box.
const (
	// ModeQuery completes the word at the caret in a query language:
	// field names, values after "field:", the comparisons of a number
	// field, the operators, and the names in the parentheses of a Sub
	// field.
	ModeQuery = "query"
	// ModeNames completes the whole field from the name list, such as a
	// card name box.
	ModeNames = "names"
	// ModeChips makes the field a list of names from the name list: each
	// name is a chip with a remove button, and a text box completes the
	// next name with a fuzzy match. The field itself becomes hidden and
	// keeps the names split by commas, so a form posts the same value.
	ModeChips = "chips"
)

// Field is a field of the query language.
type Field struct {
	Name  string `json:"name"`
	Alias string `json:"alias,omitempty"`
	// Desc says in a few words what the field matches.
	Desc string `json:"desc,omitempty"`
	// Values are the values that the list offers after "name:".
	Values []string `json:"values,omitempty"`
	// List is true when the value is a comma list: the list completes the
	// part after the last comma.
	List bool `json:"list,omitempty"`
	// Num is true for a field that takes a comparison and a number:
	// mavericks>=1. The list offers the comparisons after the name.
	Num bool `json:"num,omitempty"`
	// NumKeys are the values of a keyed field that take a comparison:
	// type:creature>=20. The list offers the comparisons after them.
	NumKeys []string `json:"numkeys,omitempty"`
	// Sub is true for a field with a query in parentheses: card(...). The
	// list offers "name(" for it, and in the parentheses the names of
	// Data.Names, in quotes.
	Sub bool `json:"sub,omitempty"`
	// Labels are the names to show next to values, by value. The list also
	// matches the typed text against them: "worlds" finds wc.
	Labels map[string]string `json:"labels,omitempty"`
	// Icons are the icons to show before values, by value.
	Icons map[string]Icon `json:"icons,omitempty"`
}

// Icon is the icon of a value. A mask icon draws in the text color.
type Icon struct {
	URL  string `json:"url"`
	Mask bool   `json:"mask,omitempty"`
}

// Data is what a field completes.
type Data struct {
	// Mode is ModeQuery (the default) or ModeNames.
	Mode string `json:"mode,omitempty"`
	// Fields are the fields of the query language.
	Fields []Field `json:"fields,omitempty"`
	// Ops offers "or", "not" and "(" after a term.
	Ops bool `json:"ops,omitempty"`
	// Names is the URL of a plain text list of names, one per line, such as
	// the card names. The script loads it once, when it first needs it. Make
	// the URL with NamesURL, and serve it with NamesHandler.
	Names string `json:"names,omitempty"`
	// Max is the most suggestions in the list. The default is 50, 20 for
	// names and 8 for chips.
	Max int `json:"max,omitempty"`
	// Peek is the URL of the card view of a name, with {name} in the place
	// of the name, for peek.js. Each chip and each suggestion of ModeChips
	// then shows its view on a hover.
	Peek string `json:"peek,omitempty"`
}

// Box is one field with completions.
type Box struct {
	// ID is the id of the list. The data script gets ID + "-data".
	ID string
	// Label names the list for a screen reader. The default is
	// "Suggestions".
	Label string
	Data  Data
}

// Attrs are the attributes of the field: the combobox role and the link to
// the list and its data.
func (b Box) Attrs() templ.Attributes {
	return templ.Attributes{
		"role":              "combobox",
		"aria-expanded":     "false",
		"aria-autocomplete": "list",
		"aria-controls":     b.ID,
		"autocomplete":      "off",
		"data-mk-complete":  b.ID + "-data",
	}
}

// List is the empty list of suggestions and the data of the field. Put it
// right after the field.
func (b Box) List() templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		data, err := json.Marshal(b.Data)
		if err != nil {
			return err
		}

		label := b.Label
		if label == "" {
			label = "Suggestions"
		}

		id := html.EscapeString(b.ID)
		// json.Marshal escapes <, > and &, so the data cannot end the
		// script element.
		_, err = io.WriteString(w,
			`<ul id="`+id+`" class="mk-ac" role="listbox" aria-label="`+
				html.EscapeString(label)+`" hidden></ul>`+
				`<script type="application/json" id="`+id+`-data">`+string(data)+`</script>`)

		return err
	})
}

// Names is a name list for Data.Names: the text and its version.
type Names struct {
	text    []byte
	version string
}

// NewNames makes the list. A name with a line break is left out.
func NewNames(names []string) *Names {
	var b strings.Builder

	for _, n := range names {
		if n == "" || strings.ContainsAny(n, "\r\n") {
			continue
		}

		b.WriteString(n)
		b.WriteByte('\n')
	}

	sum := sha256.Sum256([]byte(b.String()))

	return &Names{text: []byte(b.String()), version: hex.EncodeToString(sum[:5])}
}

// Version is a short hash of the list.
func (n *Names) Version() string { return n.version }

// URL returns the URL of the list at path, with its version, for
// Data.Names.
func (n *Names) URL(path string) string { return path + "?v=" + n.version }

// Lifetimes of the list in a cache: a year for the URL of the current
// version, an hour for any other URL.
const (
	cacheVersioned = "public, max-age=31536000, immutable"
	cacheOther     = "public, max-age=3600"
)

// ServeHTTP sends the list as plain text. A request with the current
// version is cached for a year, any other for an hour.
func (n *Names) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cache := cacheOther
	if r.URL.Query().Get("v") == n.version {
		cache = cacheVersioned
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", cache)
	w.Header().Set("ETag", `"`+n.version+`"`)

	if r.Header.Get("If-None-Match") == `"`+n.version+`"` {
		w.WriteHeader(http.StatusNotModified)

		return
	}

	_, _ = w.Write(n.text)
}
