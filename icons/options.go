// Package icons holds the SVG icons of the sites as templ components.
//
// Each icon is 24 by 24 units, drawn with round strokes in currentColor, so
// it takes the text color. An icon is decoration by default: it has
// aria-hidden="true", and the button or the link around it has the label.
//
//	<button type="button" aria-label="Close">@icons.Close(icons.Size(16))</button>
//
// The options change one icon:
//
//   - Class adds classes after mk-icon, the class of every icon.
//   - Size sets the width and the height in pixels. Without it, the size is
//     1.25em (ui.css), or the size that a rule of the site sets.
//   - Stroke sets the stroke width. Each icon has its own default.
//   - Label gives the icon role="img" and an aria-label, for an icon with no
//     text next to it.
package icons

import (
	"strconv"

	"github.com/a-h/templ"
)

// Option changes one icon.
type Option func(*options)

type options struct {
	class  string
	size   string
	stroke string
	label  string
}

// Class adds classes to the icon, after mk-icon.
func Class(c string) Option {
	return func(o *options) { o.class = c }
}

// Size sets the width and the height of the icon in pixels.
func Size(px int) Option {
	return func(o *options) { o.size = strconv.Itoa(px) }
}

// Stroke sets the stroke width of the icon, such as 2 or 2.4.
func Stroke(width float64) Option {
	return func(o *options) { o.stroke = strconv.FormatFloat(width, 'f', -1, 64) }
}

// Label makes the icon an image with an accessible name.
func Label(text string) Option {
	return func(o *options) { o.label = text }
}

// classes is the class attribute: mk-icon, then the classes of Class.
func (o options) classes() string {
	if o.class == "" {
		return "mk-icon"
	}

	return "mk-icon " + o.class
}

// apply returns the options of an icon with the default stroke width.
func apply(stroke float64, opts []Option) options {
	o := options{stroke: strconv.FormatFloat(stroke, 'f', -1, 64)}
	for _, opt := range opts {
		opt(&o)
	}

	return o
}

// Icon is the type of each icon function.
type Icon func(opts ...Option) templ.Component

// All maps the name of each icon to its function, for a preview page and
// for the tests.
var All = map[string]Icon{
	"calendar":      Calendar,
	"chart":         Chart,
	"chevron-down":  ChevronDown,
	"chevron-left":  ChevronLeft,
	"chevron-right": ChevronRight,
	"close":         Close,
	"code":          Code,
	"copy":          Copy,
	"document":      Document,
	"download":      Download,
	"external":      External,
	"feedback":      Feedback,
	"help":          Help,
	"home":          Home,
	"hourglass":     Hourglass,
	"info":          Info,
	"language":      Language,
	"menu":          Menu,
	"minus":         Minus,
	"edit":          Edit,
	"gear":          Gear,
	"palette":       Palette,
	"person":        Person,
	"plus":          Plus,
	"print":         Print,
	"random":        Random,
	"search":        Search,
	"share":         Share,
	"shield":        Shield,
	"shuffle":       Shuffle,
	"trash":         Trash,
	"link":          Link,
	"flag":          Flag,
	"merge":         Merge,
	"archive":       Archive,
	"check":         Check,
	"undo":          Undo,
	"skip":          Skip,
	"today":         Today,
}
