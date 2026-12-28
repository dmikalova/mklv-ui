// Package lazylink hides the URL of a link from crawlers.
//
// Each filter of a search page leads to another search page, so a crawler
// that follows the links never ends. Many crawlers skip robots.txt and
// nofollow. A lazy link has no URL in the HTML. ui.js of the assets package
// sets the href when a reader points at the link, focuses it or presses it,
// so a middle click and a Cmd-click open a new tab as on any link.
//
//	<a { lazylink.Attrs("/?q=house:mars")... }>Mars</a>
//
// A link without scripts does nothing, so do not use it for the pages that
// a search engine must find.
package lazylink

import (
	"encoding/base64"

	"github.com/a-h/templ"
)

// Attr is the attribute that holds the encoded URL.
const Attr = "data-mk-href"

// Attrs returns the attributes of a link to url with no href. The tabindex
// keeps the link in the tab order until it has one.
func Attrs(url string) templ.Attributes {
	return templ.Attributes{Attr: Encode(url), "tabindex": "0"}
}

// Encode returns url in the form of Attr. A crawler can find a plain URL in
// any attribute, so the form does not look like one.
func Encode(url string) string {
	return base64.StdEncoding.EncodeToString([]byte(url))
}
