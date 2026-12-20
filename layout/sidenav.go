package layout

import "github.com/a-h/templ"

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
	// Children are the pages under the link. Give them only when the
	// reader is in that part of the site.
	Children []NavLink
}

// SideNav is the navigation of a tool in a column left of the content, such
// as the pages of an admin site.
type SideNav struct {
	// Label names the navigation for a screen reader, such as "Codex
	// pages".
	Label string
	Links []NavLink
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
