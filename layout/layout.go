// Package layout holds the page frame that every site shares: the page
// shell, the header with its menu, the dialogs (theme, about, help and
// feedback), the 404 page, and the date navigation.
//
// A site makes one Site value at start and renders each page in Shell:
//
//	templ SearchPage(v View) {
//		@layout.Shell(site, layout.Page{Title: "Cards", Middle: searchBar(v)}) {
//			<main>...</main>
//		}
//	}
//
// The components take their CSS and scripts from the assets package, and
// their colors from the theme roles only, so they look right in each theme
// and mode. A site mounts the assets and the theme bundle in its static
// tree:
//
//	files := static.New(siteFS, static.Mount(assets.Prefix, assets.FS), bundle.Mount())
package layout

import (
	"maps"
	"strconv"

	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/static"
	"github.com/dmikalova/mklv-ui/theme"
)

// Site is the frame of one site: what is the same on each of its pages.
type Site struct {
	// Name is the page name in the header, such as "Cards".
	Name string
	// Title is the default page title and the suffix of the other titles,
	// such as "KeyForge card gallery".
	Title string
	// Description is the default page description.
	Description string
	// Origin is the scheme and host of the site, such as
	// "https://gallery.keyforge.cards". The canonical link and og:url use it.
	Origin string
	// SiteName is the og:site_name, such as "keyforge.cards".
	SiteName string
	// Lang is the language of the pages. The default is "en".
	Lang string
	// Home is the URL of the home page of the site. The default is "/".
	Home string
	// Parent is the link of the mark at the left of the header, such as the
	// landing page of the family of sites.
	Parent Link
	// Logo is the logo image next to the page name. It is optional.
	Logo Image

	// Files is the static tree of the site. It must have the assets and the
	// theme bundle mounted.
	Files *static.Files
	// Theme is the theme bundle of the site.
	Theme *theme.Bundle

	// Manifest is the URL of the web app manifest, or "".
	Manifest string
	// AppleTouchIcon is the static name of the home screen icon, or "".
	AppleTouchIcon string
	// AppTitle is the name of the installed app, or "".
	AppTitle string
	// Fonts are the fonts to preload.
	Fonts []Font
	// Styles are the static names of the site's style sheets.
	Styles []string
	// Scripts are the static names of the site's scripts. They load with
	// defer, after the scripts of mklv-ui.
	Scripts []string
	// Datastar loads the shared Datastar module.
	Datastar bool
	// TZ loads the tz cookie script (assets.TZ) before the scripts of the
	// site, for a daily site. It is not deferred, so mklvTZ is ready for
	// them.
	TZ bool
	// TZDomain is the data-domain of the tz cookie script, such as
	// "keyforge.cards". Then every site of the domain shares one cookie. It
	// is optional.
	TZDomain string

	// Feedback shows the Feedback item and dialog. Turn it on only if the
	// site serves the feedback handler.
	Feedback bool
	// FeedbackHelp is the text above the feedback field.
	FeedbackHelp string
	// About is the content of the About dialog.
	About About
	// Help is the content of the Help dialog.
	Help Help
	// Search tells that the site has a search field: the / key focuses the
	// element with data-mk-search.
	Search bool
	// Random tells that the site has a random item: the r key clicks the
	// element with data-mk-random.
	Random bool
	// Shortcuts are the keys of the site, in addition to the standard keys.
	// The Help dialog lists them.
	Shortcuts []Shortcut
}

// Link is a URL with its text.
type Link struct {
	URL   string
	Label string
}

// Image is an image with its size.
type Image struct {
	Src    string
	Alt    string
	Width  int
	Height int
}

// Font is a font file to preload.
type Font struct {
	// Name is the static name of the file.
	Name string
	// Type is the MIME type, such as "font/woff2".
	Type string
}

// Shortcut is one key of the Help dialog.
type Shortcut struct {
	Keys string
	Text string
}

// Page is what one page adds to the frame.
type Page struct {
	// Title is the page title. It gets " · " and Site.Title after it. If it
	// is empty, the title is Site.Title.
	Title string
	// FullTitle is the whole page title. It takes the place of Title.
	FullTitle string
	// Description is the page description. The default is
	// Site.Description.
	Description string
	// Path is the canonical path of the page, such as "/syntax". If it is
	// empty, the page has no canonical link.
	Path string
	// NoIndex asks search engines not to index the page.
	NoIndex bool
	// OG is the link preview of the page.
	OG OG

	// HTML and Body are more attributes of the html and body elements.
	HTML templ.Attributes
	Body templ.Attributes
	// Head is more content for the head, such as a preload.
	Head templ.Component

	// Middle is the middle of the header: a search bar, the date
	// navigation or section links. If it is nil, the middle is empty.
	Middle templ.Component
	// Wide gives the middle the whole width it can get, such as a search
	// bar.
	Wide bool
	// Actions are the icons of the page, right of the middle. Below the
	// narrow width they move into the menu.
	Actions []Action
	// Account is the slot for a sign-in item, left of the menu button. It
	// is optional.
	Account templ.Component
	// Feedback are more attributes of the feedback form, such as
	// data-date. The form posts each data-* attribute.
	Feedback templ.Attributes
	// Help takes the place of Site.Help on this page.
	Help *Help
}

// OG is the link preview of a page. Each empty text takes the page title or
// description.
type OG struct {
	// Type is the og:type. The default is "website".
	Type        string
	Title       string
	Description string
	// Image is the absolute URL of the preview image, or "".
	Image string
	// ImageType is the MIME type of the image. The default is "image/jpeg".
	ImageType string
	// ImageAlt describes the image.
	ImageAlt string
	// ImageWidth and ImageHeight default to 1200 and 630.
	ImageWidth  int
	ImageHeight int
}

// Action is one icon of a page in the header, and one item in the menu.
type Action struct {
	// ID is the id of the header icon. ItemID is the optional id of the menu
	// item.
	ID     string
	ItemID string
	// Label names the action. It is the aria-label of the icon and the text
	// of the menu item.
	Label string
	// Title is the tooltip of the icon. The default is Label.
	Title string
	// Icon draws the icon.
	Icon templ.Component
	// Href makes the action a link. Without it, the action is a button.
	Href string
	// Attrs are more attributes of both elements, such as rel, download,
	// data-on:click or data-mk-random.
	Attrs templ.Attributes
}

// About is the content of the About dialog. Each part is optional.
type About struct {
	// Intro tells what the site is and how to use it.
	Intro templ.Component
	// Credits name the sources of the data and the images.
	Credits []Credit
	// Privacy tells what the site keeps.
	Privacy Privacy
	// Disclaimer is the notice of the rights of others.
	Disclaimer string
	// Source is the link to the source code.
	Source Link
	// Links are more links at the end, such as the landing page.
	Links []Link
}

// Credit is one line of the credits. URL is optional.
type Credit struct {
	Text string
	URL  string
}

// Privacy is the privacy section of the About dialog.
type Privacy struct {
	// Cookies are the cookies of the site.
	Cookies []Entry
	// Storage are the localStorage keys of the site, at a summary level.
	Storage []Entry
	// Server is what the server keeps, and for how long.
	Server []string
	// Statement is the closing statement, such as "This site does not track
	// you."
	Statement string
}

// Entry is one cookie or storage key: its name, its purpose and its
// lifetime.
type Entry struct {
	Name     string
	Purpose  string
	Lifetime string
}

// Help is the content of the Help dialog.
type Help struct {
	// Title is the title of the dialog and of its menu item. The default is
	// "Help".
	Title string
	// Content is the help text, in the page.
	Content templ.Component
	// Src is a URL that gives the help text as HTML. The dialog loads it on
	// the first open, if Content is nil.
	Src string
	// Page is the URL of the full help page, or "".
	Page string
}

// lang returns the page language.
func (s *Site) lang() string {
	if s.Lang == "" {
		return "en"
	}
	return s.Lang
}

// home returns the URL of the home page.
func (s *Site) home() string {
	if s.Home == "" {
		return "/"
	}
	return s.Home
}

// asset returns the versioned URL of a static file.
func (s *Site) asset(name string) string { return s.Files.Asset(name) }

// title returns the page title.
func (s *Site) title(p Page) string {
	switch {
	case p.FullTitle != "":
		return p.FullTitle
	case p.Title == "" || p.Title == s.Title:
		return s.Title
	case s.Title == "":
		return p.Title
	default:
		return p.Title + " · " + s.Title
	}
}

// description returns the page description.
func (s *Site) description(p Page) string {
	if p.Description != "" {
		return p.Description
	}
	return s.Description
}

// canonical returns the canonical URL of the page, or "".
func (s *Site) canonical(p Page) string {
	if p.Path == "" || s.Origin == "" {
		return ""
	}
	return s.Origin + p.Path
}

// og returns the link preview of the page, with the defaults.
func (s *Site) og(p Page) OG {
	o := p.OG
	if o.Type == "" {
		o.Type = "website"
	}
	if o.Title == "" {
		o.Title = s.title(p)
		if p.Title != "" && p.FullTitle == "" {
			o.Title = p.Title
		}
	}
	if o.Description == "" {
		o.Description = s.description(p)
	}
	if o.ImageType == "" {
		o.ImageType = "image/jpeg"
	}
	if o.ImageWidth == 0 {
		o.ImageWidth = 1200
	}
	if o.ImageHeight == 0 {
		o.ImageHeight = 630
	}
	return o
}

// help returns the help of the page.
func (s *Site) help(p Page) Help {
	h := s.Help
	if p.Help != nil {
		h = *p.Help
	}
	if h.Title == "" {
		h.Title = "Help"
	}
	return h
}

// shortcuts returns the keys that the Help dialog lists: the standard keys
// that the site has, then the keys of the site.
func (s *Site) shortcuts() []Shortcut {
	var out []Shortcut
	if s.Search {
		out = append(out, Shortcut{"/", "Go to the search field"})
	}
	out = append(out, Shortcut{"?", "Open this help"})
	if s.Random {
		out = append(out, Shortcut{"r", "Open a random one"})
	}
	out = append(out,
		Shortcut{"t", "Open the theme dialog"},
		Shortcut{"Esc", "Close a dialog or the menu, or leave a field"},
	)
	return append(out, s.Shortcuts...)
}

// favicon returns the URL of the default favicon, or "".
func (s *Site) favicon() string {
	if s.Theme == nil || s.Theme.DefaultFavicon() == "" {
		return ""
	}
	return s.asset(s.Theme.DefaultFavicon())
}

// themeColor returns the surface color of the default theme in a mode, for
// the theme-color meta tag, or "".
func (s *Site) themeColor(m theme.Mode) string {
	if s.Theme == nil {
		return ""
	}
	def := s.Theme.Config().Default
	for _, t := range s.Theme.Themes() {
		if t.Name == def && t.Mode == m {
			return t.Colors[theme.Surface]
		}
	}
	return ""
}

// modes returns the mode choices of the theme dialog: the modes of the
// bundle, then System.
func (s *Site) modes() []theme.Mode {
	if s.Theme == nil {
		return nil
	}
	var out []theme.Mode
	for _, t := range s.Theme.Themes() {
		if len(out) == 0 || out[len(out)-1] != t.Mode {
			out = append(out, t.Mode)
		}
	}
	if len(out) > 1 {
		out = append(out, theme.System)
	}
	return out
}

// modeLabel returns the text of a mode choice.
func modeLabel(m theme.Mode) string {
	switch m {
	case theme.Dark:
		return "Dark"
	case theme.Light:
		return "Light"
	case theme.System:
		return "System"
	default:
		return string(m)
	}
}

// mark returns the inline mark of the theme bundle, or "".
func (s *Site) mark() string {
	if s.Theme == nil {
		return ""
	}
	return s.Theme.Mark()
}

func itoa(n int) string { return strconv.Itoa(n) }

// actionAttrs returns the attributes of an action, without the id.
func actionAttrs(a Action) templ.Attributes {
	out := templ.Attributes{}
	maps.Copy(out, a.Attrs)
	return out
}

// actionTitle returns the tooltip of an action.
func actionTitle(a Action) string {
	if a.Title != "" {
		return a.Title
	}
	return a.Label
}

// lifetime returns the lifetime of a cookie in parentheses, or "".
func lifetime(e Entry) string {
	if e.Lifetime == "" {
		return ""
	}
	return " (" + e.Lifetime + ")"
}

// sourceLabel returns the text of the source link.
func sourceLabel(l Link) string {
	if l.Label != "" {
		return l.Label
	}
	return "Source code"
}
