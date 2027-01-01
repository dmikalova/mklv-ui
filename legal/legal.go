// Package legal holds the privacy policy and the terms of use of a family
// of sites. The package has the structure and the wording that is true for
// each site on this stack. A Config gives the facts of one family.
//
//	var Legal, err = legal.New(legal.Config{Name: "example.com", ...})
//
//	mux.HandleFunc("GET "+legal.PrivacyPath, page(Legal.Privacy))
//	mux.HandleFunc("GET "+legal.TermsPath, page(Legal.Terms))
//
// Each page is a whole page in layout.Shell. The site mounts assets.FS, and
// the page links its own style sheet (assets.LegalCSS).
//
// The text is a promise to the readers. Change the config in the same change
// as a new cookie, storage key or server data on any site of the family.
package legal

import (
	"context"
	"errors"
	"html"
	"io"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/assets"
	"github.com/dmikalova/mklv-ui/gate"
	"github.com/dmikalova/mklv-ui/layout"
	"github.com/dmikalova/mklv-ui/localday"
)

// The paths of the two pages. The pages link to each other with them.
const (
	PrivacyPath = "/privacy"
	TermsPath   = "/terms"
)

// Config holds the facts of one family of sites. New needs Name, Changed,
// Sites, Home and Email. A part without a value does not show.
//
// In each text, `a name in backticks` shows as code. Every other character
// shows as it is.
type Config struct {
	// Name is the name of the family, such as "example.com".
	Name string
	// Changed is the date of the last change to the text of either page.
	Changed time.Time
	// Sites are the sites that the policy covers, such as "Learn".
	Sites []string
	// Intro ends the first paragraph of the policy, such as who runs the
	// sites.
	Intro string
	// Links are more links at the end of both pages, such as a credits page.
	Links []layout.Link
	// Home is the last link at the end of both pages.
	Home layout.Link
	// Email is the address for questions.
	Email string
	// Feedback tells that the menu of each site has the Feedback item.
	Feedback bool

	// ThemeCookie is the name in theme.Cookie, such as "ex-theme".
	ThemeCookie string
	// Cookies are the other cookies of the sites. Leave out the cookies of
	// the accounts.
	Cookies []Cookie
	// Storage is what the sites keep in the browser. Leave out the sign-in
	// state of layout.Account.
	Storage []Item
	// StorageNote is a paragraph after the list of Storage.
	StorageNote string
	// PageViews is the host that counts the page views (layout.Account.Views).
	PageViews string
	// Server is what the servers keep, apart from the logs, the rate limits,
	// the page views and the accounts.
	Server []Item
	// Accounts are the accounts of the shared sign-in service.
	Accounts *Accounts
	// Companies tells what each other company gets, apart from the hosting.
	Companies string

	// Sections are more sections of the policy, after the accounts.
	Sections []Section
	// Terms are more sections of the terms of use, after the introduction.
	Terms []Section
}

// Accounts holds the facts of the accounts. New needs Host, Page and
// CookiePrefix.
type Accounts struct {
	// Host is the host of the sign-in service, such as "login.example.com".
	Host string
	// Page is the URL of the account page.
	Page string
	// CookiePrefix starts the name of each cookie of the service, such as
	// "ex_".
	CookiePrefix string
	// Avatar names the kind of avatar. The default is "avatar".
	Avatar string
	// Role is an example of a site role, such as "editor".
	Role string
	// Shared is what other people can see of an account, such as "what you
	// share on Lists". Empty means nothing.
	Shared string
	// Items are more data that the account keeps.
	Items []Item
	// SiteData is the data of the sites that the download and the delete of
	// an account include, such as "your lists from Lists".
	SiteData string
	// Elsewhere tells that the account also works on sites of another family,
	// so a delete there or here acts on both.
	Elsewhere bool
	// Ecosystem is the home page of the wider group of sites that shares the
	// account. It names the group in the text of Elsewhere.
	Ecosystem layout.Link
	// Sections are the account data of each site, at the end of the section.
	Sections []Section
}

// Cookie is one row of the cookie table.
type Cookie struct {
	Names []string
	// Sites are the sites that set the cookie, such as "All".
	Sites    string
	Purpose  string
	Lifetime string
}

// Item is one line of a list. Name is the bold start of the line, such as
// "Learn:". It is optional.
type Item struct {
	Name string
	Text string
}

// Section is one part of a page with its own heading.
type Section struct {
	Title string
	Body  templ.Component
}

// GateCookie is the row of the cookie of the gate package.
func GateCookie(sites string) Cookie {
	return Cookie{
		Names: []string{gate.Cookie},
		Sites: sites,
		Purpose: "Marks that your browser runs scripts, so the sites can stop crawlers that " +
			"use too much of the servers. It holds only the value 1, with no ID.",
		Lifetime: "1 year",
	}
}

// TimeZoneCookie is the row of the cookie of the localday package.
func TimeZoneCookie(sites string) Cookie {
	return Cookie{
		Names:    []string{localday.CookieName},
		Sites:    sites,
		Purpose:  "Your time zone, to find your local day",
		Lifetime: "1 year",
	}
}

// Pages are the two pages of one family of sites.
type Pages struct {
	c Config
}

// New returns the pages of a config. It fails if a fact that both pages need
// is not there.
func New(c Config) (*Pages, error) {
	missing := []string{}
	need := func(name string, ok bool) {
		if !ok {
			missing = append(missing, name)
		}
	}

	need("Name", c.Name != "")
	need("Changed", !c.Changed.IsZero())
	need("Sites", len(c.Sites) > 0)
	need("Home", c.Home.URL != "" && c.Home.Label != "")
	need("Email", c.Email != "")

	if a := c.Accounts; a != nil {
		need("Accounts.Host", a.Host != "")
		need("Accounts.Page", a.Page != "")
		need("Accounts.CookiePrefix", a.CookiePrefix != "")
	}

	if len(missing) > 0 {
		return nil, errors.New("legal: the config has no " + strings.Join(missing, ", "))
	}

	return &Pages{c: c}, nil
}

// cookies returns every row of the cookie table.
func (c Config) cookies() []Cookie {
	var out []Cookie

	if c.ThemeCookie != "" {
		out = append(out, Cookie{
			Names:    []string{c.ThemeCookie, c.ThemeCookie + "-mode"},
			Sites:    "All",
			Purpose:  "The theme and the dark or light mode that you chose",
			Lifetime: "1 year",
		})
	}

	out = append(out, c.Cookies...)
	if c.Accounts != nil {
		out = append(out, c.Accounts.cookies()...)
	}

	return out
}

// elsewhere reports whether the account works on sites of another family.
func (a Accounts) elsewhere() bool { return a.Elsewhere || a.Ecosystem.URL != "" }

// cookies returns the rows of the cookies of the sign-in service.
func (a Accounts) cookies() []Cookie {
	const (
		all     = "All, after you sign in"
		own     = "Accounts"
		rolling = "Up to 1 year, renewed when you visit"
	)

	row := func(name, sites, purpose, lifetime string) Cookie {
		return Cookie{
			Names:    []string{a.CookiePrefix + name},
			Sites:    sites,
			Purpose:  purpose,
			Lifetime: lifetime,
		}
	}

	return []Cookie{
		row("session", all,
			"Keeps you signed in. It holds a signed token that ends after 15 minutes.", rolling),
		row("signed_in", all,
			"Marks that you are signed in, so the header shows your avatar at once. "+
				"It holds only the value 1, with no ID.",
			"The same as `"+a.CookiePrefix+"session`"),
		row("refreshed", "All, after the session renews",
			"Stops a loop between a site and the sign-in. It holds only the value 1, with no ID.",
			"30 seconds"),
		row("refresh", own, "Renews the session. Only "+a.Host+" reads it.", rolling),
		row("oauth", own,
			"Protects a sign-in with Google or Discord while it runs", "10 minutes"),
		row("email", own,
			"Ties an email sign-in link to the browser that asked for it", "15 minutes"),
	}
}

// storage returns what the sites keep in the browser, with the sign-in
// state that layout.Account keeps.
func (c Config) storage() []Item {
	if c.Accounts == nil {
		return c.Storage
	}

	return append(c.Storage[:len(c.Storage):len(c.Storage)], Item{
		Name: "All sites, after you sign in:",
		Text: "the last known sign-in state in `mk-account`: your user name, the address of " +
			"your avatar image, whether you are an admin, and whether you have an email or a " +
			"Discord sign-in. The header uses it to show your avatar at once. Sign out clears " +
			"it, and so does a visit after your session ends.",
	})
}

// covered lists the sites and the accounts that the policy covers.
func (c Config) covered() string {
	all := c.Sites
	if c.Accounts != nil {
		all = append(all[:len(all):len(all)], "the "+c.Name+" accounts at "+c.Accounts.Host)
	}

	last := len(all) - 1
	if last == 0 {
		return all[0]
	}

	return strings.Join(all[:last], ", ") + " and " + all[last]
}

// andAccounts ends the list of what the terms apply to.
func (c Config) andAccounts() string {
	if c.Accounts == nil {
		return ""
	}

	return " and to the " + c.Name + " accounts"
}

func (c Config) mailto() templ.SafeURL { return templ.SafeURL("mailto:" + c.Email) }

// withStyle returns p with the style sheet of the legal pages in the head.
func withStyle(s *layout.Site, p layout.Page) layout.Page {
	p.Head = templ.Join(stylesheet(s.Files.Asset(assets.LegalCSS)), orNothing(p.Head))

	return p
}

func orNothing(c templ.Component) templ.Component {
	if c == nil {
		return templ.NopComponent
	}

	return c
}

// text shows s with each part in backticks as code.
func text(s string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		var b strings.Builder

		for i, part := range strings.Split(s, "`") {
			if i%2 == 1 {
				b.WriteString("<code>" + html.EscapeString(part) + "</code>")
			} else {
				b.WriteString(html.EscapeString(part))
			}
		}

		_, err := io.WriteString(w, b.String())

		return err
	})
}
