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
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/icons"
	"github.com/dmikalova/mklv-ui/lang"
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
	// Language is the language setting: the Language item in the menu and
	// its dialog. It shows with two or more languages. It is optional.
	Language *lang.Setting
	// Home is the URL of the home page of the site. The default is "/".
	Home string
	// Parent is the link of the mark at the left of the header, such as the
	// landing page of the family of sites.
	Parent Link
	// Logo is the logo image next to the page name. It is optional.
	Logo Image
	// LogoText is a word before the page name, in the heading font and the
	// --on-surface role, such as the name of the family of sites. It is a text
	// logo in place of a logo image. It is optional.
	LogoText string

	// Files is the static tree of the site. It must have the assets and the
	// theme bundle mounted.
	Files *static.Files
	// Theme is the theme bundle of the site.
	Theme *theme.Bundle

	// Manifest is the URL of the web app manifest, or "".
	Manifest string
	// Install shows the Install app item in the menu, for an app that
	// another origin serves (see the pwa package). It is optional.
	Install *Install
	// AppleTouchIcon is the static name of the home screen icon, or "".
	AppleTouchIcon string
	// AppTitle is the name of the installed app, or "".
	AppTitle string
	// Fonts are the fonts to preload.
	Fonts []Font
	// Preconnect are the origins that the pages load images from, such as an
	// image bucket. The browser opens the connection early, so the first
	// image comes sooner.
	Preconnect []string
	// HeadingFont is the font of the page name in the header and of the h1
	// headings. It is optional. Without it the headings use the body font.
	HeadingFont *HeadingFont
	// Styles are the static names of the site's style sheets. The head puts
	// them in the page, with the theme files, ui.css and tz.js, so the first
	// paint needs no more requests. Keep them small. A relative url() in a
	// sheet becomes the versioned URL of the file.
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
	// Gate loads the gate cookie script (assets.Gate) on each page, for a
	// site behind the gate package. Then a reader who starts on an open
	// page does not meet the gate page.
	Gate bool
	// GateDomain is the data-domain of the gate cookie script, such as
	// "keyforge.cards": the Domain of the gate.Config. It is optional.
	GateDomain string

	// Account shows the sign-in item of a shared sign-in service in the
	// account slot of each page that has no Page.Account. It is optional.
	Account *Account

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

// Install is the Install app item of the menu. A browser with
// navigator.install installs the app of the family from any site. For the
// others the item is a link to the root site, where the browser offers the
// install. The item hides in the installed app.
type Install struct {
	// URL is the home page of the root site, which serves the manifest.
	URL string
	// Manifest is the URL of the manifest on the root site, for navigator.install.
	Manifest string
	// ID is the full manifest id of the app, such as "https://root.example/".
	ID string
	// Root is true on the root site. There the item shows only for a
	// browser with navigator.install, because a link would lead to the
	// same page.
	Root bool
}

// href returns the link of the item: the root site, with install=1 on
// another site. On the root site, the page then opens the menu at the item
// (ui.js), because an install prompt needs a tap.
func (i *Install) href() string {
	if i.Root {
		return i.URL
	}

	return i.URL + "?install=1"
}

// Alternate is the URL of a page in one language.
type Alternate struct {
	// Lang is the hreflang value: a language code, or "x-default".
	Lang string
	URL  string
}

// Link is a URL with its text.
type Link struct {
	URL   string
	Label string
	// Icon is the icon of the link where it shows as a button, such as in
	// the About dialog. It is optional.
	Icon icons.Icon
}

// Image is an image with its size.
type Image struct {
	Src    string
	Alt    string
	Width  int
	Height int
	// Outline draws a thin outline in the --on-surface role around the
	// image in light mode. Use it for a light logo that has low contrast on
	// a light header.
	Outline bool
}

// Font is a font file to preload.
type Font struct {
	// Name is the static name of the file.
	Name string
	// Type is the MIME type, such as "font/woff2".
	Type string
}

// HeadingFont is the font of the headings. The head of each page gets its
// @font-face rule with font-display: swap, so the text shows at once in the
// fallback font. The head also sets two CSS custom properties on :root:
//
//   - --mk-font-heading: the family and the fallback.
//   - --mk-font-heading-weight: the weight of the face.
//
// ui.css uses them on the page name and on h1. A site uses them on its own
// headings.
type HeadingFont struct {
	// Family is the CSS family name, such as "TeutonFett".
	Family string
	// File is the static file of the font, with its MIME type.
	File Font
	// Fallback is the font list after Family. The default is "serif".
	Fallback string
	// Weight is the weight of the face. The default is 400.
	Weight int
	// Preload preloads the file, so the text shows in the font sooner. Turn
	// it on if the headings are in the first screen.
	Preload bool
}

// Shortcut is one key of the Help dialog. Keys with ", " between them do
// the same, and each shows in its own key box.
type Shortcut struct {
	Keys string
	Text string
}

// keys returns the keys of the shortcut, one for each key box.
func (k Shortcut) keys() []string { return strings.Split(k.Keys, ", ") }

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
	// NoDescription leaves out the description: no meta description and no
	// description in the link preview. A chat app then shows only the title
	// and the image of a link.
	NoDescription bool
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

	// Crumb is the name of a part of the site after the site name in the
	// header, as in a breadcrumb: "KF Cards > Learn > Rulings Manager".
	Crumb string

	// Middle is the middle of the header: a search bar, the date
	// navigation or section links. If it is nil, the middle is empty.
	Middle templ.Component
	// Wide gives the middle the whole width it can get, such as a search
	// bar.
	Wide bool
	// Results is the id of the results of a search page. The skip link at
	// the top of the page then jumps to them, as "Skip to results". Without
	// it, the skip link jumps to the start of the page content.
	Results string
	// Actions are the icons of the page, right of the middle. A MenuOnly
	// action is an item of the menu in place of an icon.
	Actions []Action
	// Account is the slot for a sign-in item, left of the menu button. It
	// is optional.
	Account templ.Component
	// Reader is the sign-in state of the reader when the site knows it on
	// the server, for the shared sign-in service (Site.Account). The header
	// then shows it in the first paint, without the cache of the browser.
	// Nil means that the server does not know: the browser shows the last
	// state that it knows, and account.js checks it.
	Reader *Reader
	// Feedback are more attributes of the feedback form, such as
	// data-date. The form posts each data-* attribute.
	Feedback templ.Attributes
	// Help takes the place of Site.Help on this page.
	Help *Help
	// Lang is the language of this page, for the lang attribute and the
	// Language dialog. The default is Site.Lang.
	Lang string
	// Alternates are the URLs of this page in the other languages, for the
	// hreflang links. Give the page in every language, with itself, and
	// "x-default" for the URL without a language. The URLs are absolute.
	Alternates []Alternate

	// TZDay is the local day that the server made the page for, as
	// YYYY-MM-DD, on a daily page of a site with TZ. If tz.js writes a new
	// zone and the local day of the reader is another day, tz.js loads the
	// page again at once, one time each day. Leave it empty on a page of a
	// fixed day.
	TZDay string

	// notFound marks the main view that NotFoundView serves as a 404.
	notFound bool
}

// forRequest returns the page for the request of ctx. On a 404 of
// NotFoundView, the page gets the title "Page not found", the notice and
// no canonical link: the path is not a page of the site.
func forRequest(ctx context.Context, p Page) Page {
	if !IsNotFound(ctx) {
		return p
	}

	p.notFound = true
	p.Title, p.FullTitle, p.Path = "Page not found", "", ""
	p.OG.Title, p.Alternates = "", nil

	return p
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
	// The preview has no og:image:alt: Discord shows the alt text over the
	// image.
	ImageType string
	// ImageWidth and ImageHeight default to 1200 and 630.
	ImageWidth  int
	ImageHeight int
}

// Action is one icon of a page in the header, or one item in the menu.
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
	// MenuOnly puts the action in the menu only, at every width: an action
	// that the reader needs seldom, such as a download.
	MenuOnly bool
	// Text shows the label beside the icon in the header, for an action
	// that an icon alone does not name well.
	Text bool
}

// brandName is the site name in the header, and Page.Crumb after it. It
// adds no space after the name when the page has no crumb.
func brandName(name, crumb string) templ.Component {
	if crumb == "" {
		return siteName(name)
	}

	return templ.Join(siteName(name), crumbName(crumb))
}

// headerActions returns the actions with an icon in the header: the actions
// without MenuOnly.
func headerActions(as []Action) []Action {
	var out []Action

	for _, a := range as {
		if !a.MenuOnly {
			out = append(out, a)
		}
	}

	return out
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
	// Beside opens the help beside the page, for help that the reader
	// uses with the search bar, such as the search examples. A ? button
	// shows in the header and takes the place of the menu item. On a narrow
	// screen it shows only at the top of the page, and the menu item shows
	// after a scroll down. The dialog shows under the header, and the header
	// stays in use, so the reader can change the query and read the help.
	Beside bool
	// OwnKeys reports that the help text shows the keys itself, with
	// KeysTable under its own heading. The dialog then adds no Keys section.
	OwnKeys bool
}

// has reports whether the help has a text. A site or a page without one has
// no Help item and no Help dialog: a dialog with only the keys does not help.
func (h Help) has() bool { return h.Content != nil || h.Src != "" }

// beside reports whether the help opens beside the page.
func (h Help) beside() bool { return h.Beside && h.has() }

// pageLang returns the language of a page.
func (s *Site) pageLang(p Page) string {
	if p.Lang != "" {
		return p.Lang
	}
	return s.lang()
}

// languages reports whether the Language item and dialog show.
func (s *Site) languages() bool {
	return s.Language != nil && len(s.Language.Languages) > 1
}

// lang returns the site language.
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
	if p.NoDescription {
		return ""
	}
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

// actionClass returns the class of the header element of an action.
func actionClass(a Action) string {
	if a.Text {
		return "mk-icon-btn mk-text-btn"
	}
	return "mk-icon-btn"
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

// tzAttrs returns the data attributes of the tz script: the cookie domain
// and the day of the page, if they are set.
func tzAttrs(s *Site, p Page) map[string]string {
	a := map[string]string{}
	if s.TZDomain != "" {
		a["data-domain"] = s.TZDomain
	}

	if p.TZDay != "" {
		a["data-day"] = p.TZDay
	}

	return a
}

// fontFormats maps a font MIME type to its CSS format name.
var fontFormats = map[string]string{
	"font/woff2": "woff2",
	"font/woff":  "woff",
	"font/ttf":   "truetype",
	"font/otf":   "opentype",
}

// headingFontCSS returns the @font-face rule of the heading font and the
// custom properties, or "".
func (s *Site) headingFontCSS() string {
	f := s.HeadingFont
	if f == nil || f.Family == "" || f.File.Name == "" {
		return ""
	}

	weight := f.Weight
	if weight == 0 {
		weight = 400
	}

	fallback := f.Fallback
	if fallback == "" || strings.ContainsAny(fallback, "<>{};\\") {
		fallback = "serif"
	}

	src := "url(" + cssString(s.asset(f.File.Name)) + ")"
	if format, ok := fontFormats[f.File.Type]; ok {
		src += " format(" + cssString(format) + ")"
	}

	family := cssString(f.Family)
	w := strconv.Itoa(weight)

	return "@font-face{font-family:" + family + ";src:" + src +
		";font-weight:" + w + ";font-style:normal;font-display:swap}" +
		":root{--mk-font-heading:" + family + "," + fallback +
		";--mk-font-heading-weight:" + w + "}"
}

// cssString returns s as a quoted CSS string. It escapes the quote, the
// backslash, the angle brackets and the line breaks, so the string cannot
// end the string or the style element.
func cssString(s string) string {
	var b strings.Builder

	b.WriteByte('"')

	for _, r := range s {
		switch r {
		case '"', '\\', '<', '>', '\n', '\r', '\f':
			b.WriteByte('\\')
			b.WriteString(strconv.FormatInt(int64(r), 16))
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}

	b.WriteByte('"')

	return b.String()
}

// sourceLabel returns the text of the source link.
func sourceLabel(l Link) string {
	if l.Label != "" {
		return l.Label
	}
	return "Source code"
}

// pressed returns the aria-pressed value.
func pressed(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// Account is a shared sign-in service, such as one login site for a family
// of sites. account.js (assets.Account) asks the service who the reader is,
// with the cookie of the service. Then the header shows the avatar with a
// link to the account page, or a Sign in link back to this page.
type Account struct {
	// Me is the URL of the JSON of the reader. A 200 answer has user.name,
	// user.avatar.image, user.avatar.style and urls.account. A 401 answer
	// with {"error": "expired"} means: POST to Refresh, then ask again.
	Me string
	// Refresh is the URL that renews the sign-in. It answers 204 when it
	// renewed it.
	Refresh string
	// SignIn is the URL of the sign-in page. account.js adds the URL of the
	// page, encoded, to its end, such as "https://login.example/?return=".
	SignIn string
	// Views is the URL that counts the page views, or "" for no count.
	// views.js (assets.Views) posts {"path": "/..."} to it as text/plain,
	// with the cookie of the service, for each page. The first post of a 404
	// (NotFoundView) has "notFound": true too. The service counts
	// without a cookie of its own: the standard of the site must allow it
	// (project-standards ADR 0012).
	Views string
	// Admin is the URL of the admin pages, or "" for none. The menu has an
	// Admin item with it, hidden until account.js knows that the reader is an
	// admin (user.admin in the answer of Me). The admin pages check it again.
	Admin string
	// SignOut is the URL that signs the reader out with a POST, or "" for no
	// Sign out item. It answers 2xx when it signed the reader out.
	SignOut string
	// Hint is the name of a cookie that the service sets on the whole domain
	// while a sign-in lives, and clears at the sign-out, or "" for none. The
	// cookie must hold no ID. Without the cookie, account-cache.js clears the
	// cache of the account state: the reader signed out on another site.
	// And account.js does not ask Me, unless the page has a signed-in Reader.
	// A 401 answer of Me expires the cookie on each parent domain of the
	// host. The service must set the cookie again when it sees a session.
	Hint string
}

// sharedAccount reports whether the page uses the shared sign-in service:
// the site has an Account, and the page has no account item of its own.
func sharedAccount(s *Site, p Page) bool { return s.Account != nil && p.Account == nil }

// Reader is the sign-in state of a reader that the server knows.
type Reader struct {
	// SignedIn is true for a signed-in reader. The zero Reader is a reader
	// who is not signed in.
	SignedIn bool
	// Name is the display name.
	Name string
	// Image is the URL of the avatar image, or "" for the person icon.
	Image string
	// Style is the inline style of the avatar image: the crop. A page with
	// it needs a style-src policy that allows style attributes.
	Style string
	// Admin shows the Admin item.
	Admin bool
	// Roles are the site roles of the reader. They show the elements with
	// data-mk-role.
	Roles []string
	// AccountURL is the URL of the account page.
	AccountURL string
}

// readerState is the state of a reader in the form of account-cache.js.
type readerState struct {
	V       int      `json:"v"`
	In      bool     `json:"in"`
	Name    string   `json:"name,omitempty"`
	Image   string   `json:"image,omitempty"`
	Style   string   `json:"style,omitempty"`
	Admin   bool     `json:"admin,omitempty"`
	Roles   []string `json:"roles,omitempty"`
	Account string   `json:"account,omitempty"`
}

// json returns the state of the reader for the data-mk-reader attribute.
func (r *Reader) json() string {
	st := readerState{V: 1, In: r.SignedIn}
	if r.SignedIn {
		st.Name, st.Image, st.Style = r.Name, r.Image, r.Style
		st.Admin, st.Account = r.Admin, r.AccountURL
		st.Roles = slices.Sorted(slices.Values(r.Roles))
	}

	b, err := json.Marshal(st)
	if err != nil {
		return ""
	}

	return string(b)
}

// signedIn reports whether the server knows that the reader is signed in.
func (r *Reader) signedIn() bool { return r != nil && r.SignedIn }

// title is the title of the menu button.
func (r *Reader) title() string {
	if !r.signedIn() {
		return "Menu"
	}

	if r.Name == "" {
		return "Your account"
	}

	return r.Name
}

// label is the aria-label of the menu button.
func (r *Reader) label() string {
	if !r.signedIn() {
		return "Menu"
	}

	return "Menu: " + r.title()
}

// accountItem returns the href and the text of the account item.
func (r *Reader) accountItem(signIn string) (string, string) {
	if r.signedIn() && r.AccountURL != "" {
		return r.AccountURL, "Account"
	}

	if r.signedIn() {
		return signIn, "Account"
	}

	return signIn, "Sign in"
}

// menuTitle is the title of the menu button: the name of a signed-in reader
// that the server knows.
func menuTitle(s *Site, p Page) string {
	if !sharedAccount(s, p) {
		return "Menu"
	}

	return p.Reader.title()
}

// menuLabel is the aria-label of the menu button.
func menuLabel(s *Site, p Page) string {
	if !sharedAccount(s, p) {
		return "Menu"
	}

	return p.Reader.label()
}
