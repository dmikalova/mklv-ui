// Package peek is the card view of the sites: a picture, a title and the
// sections that a site turns on. One view has three places:
//
//   - The peek: a mouse hover on a trigger, or a keyboard focus, shows the
//     view next to the trigger. It never takes the pointer.
//   - The dialog: a tap, a long press or a button opens the view in a modal
//     dialog. The arrow keys and a swipe step through the triggers.
//   - A panel of the site, such as the card view of the gallery: the site
//     puts Card in its own container.
//
// A trigger names its view with data-mk-peek: the ID of a Template on the
// page ("#peek-3"), or the URL of an HTML fragment that Card renders. Load
// assets.Peek and assets.PeekCSS on the page. assets.Peek has the rules of
// the triggers.
//
//	<li data-mk-peek="#peek-3" data-mk-peek-touch="tap">Card name</li>
//	@peek.Template("peek-3", peek.View{Title: "Card name", Image: img, Sections: s})
//
// The sections are templ components. Line, Facts, Text, Flavor, Links and
// Heading are the common ones. More holds the sections that the hover peek
// hides. A site can add its own component, such as
// the set list of the gallery.
package peek

import (
	"strconv"

	"github.com/a-h/templ"
)

// The size of a card image when the site gives none: a card is 300 by 420.
const (
	DefaultWidth  = 300
	DefaultHeight = 420
)

// Image is the picture of a view.
type Image struct {
	// URL is the image URL. An empty URL shows the title in a box.
	URL string
	// Alt is the alt text. The default is the title of the view.
	Alt string
	// Width and Height are the image size. The default is a card,
	// DefaultWidth by DefaultHeight.
	Width  int
	Height int
	// ID is an optional element ID of the img, for a site script that
	// changes the image.
	ID string
	// Lazy loads the image only when it is needed.
	Lazy bool
}

// View is one card view.
type View struct {
	// Title is the name of the item. It is the heading of the view and the
	// label of the dialog.
	Title string
	// H1 makes the title the h1 of the page, for a page of one item. The
	// default is an h2.
	H1 bool
	// TitleURL makes the title a link, such as to the page of the item on
	// another site. TitleNewTab opens it in a new tab.
	TitleURL    string
	TitleNewTab bool
	// TitleIcon is the icon at the end of a linked title, sized by the
	// class mk-card-ext. Nil shows the external link icon.
	TitleIcon templ.Component
	// TitleHint is the tooltip of a linked title, such as where it goes.
	TitleHint string
	// Image is the picture.
	Image Image
	// Close adds a close button. The dialog adds one when the view has
	// none, and the peek hides it.
	Close bool
	// Sections are the parts under the title, in order.
	Sections []templ.Component
	// Below are the parts under the picture, such as a long fold that would
	// make the column of the sections too long. On a narrow screen they
	// come after the sections. The hover peek hides them.
	Below []templ.Component
	// Attrs are more attributes of the root element.
	Attrs templ.Attributes
}

// Chip is one value of a Line, such as a house with its icon.
type Chip struct {
	Text string
	// Icon is an optional image URL before the text.
	Icon string
	// Mask draws the icon in the text color: an SVG in currentColor, such as
	// a rarity mark.
	Mask bool
}

// Fact is one row of Facts: a label and a value.
type Fact struct {
	Label string
	Value string
	// Class is an optional CSS class of the value, for example to show it
	// in a font of the site.
	Class string
}

// Link is one link of Links.
type Link struct {
	URL   string
	Label string
	// NewTab opens the link in a new tab.
	NewTab bool
}

// alt returns the alt text of the image of v.
func (v View) alt() string {
	if v.Image.Alt != "" {
		return v.Image.Alt
	}

	return v.Title
}

func (i Image) width() string { return size(i.Width, DefaultWidth) }

func (i Image) height() string { return size(i.Height, DefaultHeight) }

func size(n, def int) string {
	if n <= 0 {
		n = def
	}

	return strconv.Itoa(n)
}

// imgAttrs are the optional attributes of the img of a view.
func (i Image) attrs() templ.Attributes {
	a := templ.Attributes{}
	if i.ID != "" {
		a["id"] = i.ID
	}

	if i.Lazy {
		a["loading"] = "lazy"
	}

	return a
}

// maskStyle is the style of a mask icon. The URL has no quotes: templ
// escapes quotes in a style attribute.
func (c Chip) maskStyle() templ.SafeCSS {
	return templ.SafeCSS("--mk-icon:url(" + c.Icon + ")")
}

// withClose returns v with a close button.
func (v View) withClose() View {
	v.Close = true

	return v
}
