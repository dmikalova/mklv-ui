package layout

import (
	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/icons"
)

// NavLink is one link of a side navigation: a page of the site, with the
// pages under it.
type NavLink struct {
	Href  string
	Label string
	// Current marks the link of the page that shows.
	Current bool
	// External opens the link in a new tab, with a note for a screen
	// reader.
	External bool
	// Badge is a short count after the label, such as "3" for an inbox.
	Badge string
	// Children are the pages under the link.
	Children []NavLink
	// Icon is the name of an icon of package icons, such as "gear", that
	// shows before the label, or "".
	Icon string
}

// SideNav is the navigation of a tool in a column left of the content, such
// as the pages of an admin site.
type SideNav struct {
	// Label names the navigation for a screen reader, such as "Codex
	// pages".
	Label string
	Links []NavLink
	// Groups are more lists of links after Links, each after a line.
	Groups [][]NavLink
	// Footer are the links at the bottom of the navigation, such as a
	// settings page.
	Footer []NavLink
}

// navIcon is the icon of a link, or nothing.
func navIcon(name string) templ.Component {
	if f, ok := icons.All[name]; ok {
		return f()
	}

	return templ.NopComponent
}

// currentPage marks the link of the current page for a screen reader.
func currentPage(current bool) templ.Attributes {
	if current {
		return templ.Attributes{"aria-current": "page"}
	}

	return nil
}

// badge is the count after a link label, or nothing.
func badge(count string) templ.Component {
	if count == "" {
		return templ.NopComponent
	}

	return templ.Raw(`<span class="mk-sidenav-badge">` + templ.EscapeString(count) + `</span>`)
}
