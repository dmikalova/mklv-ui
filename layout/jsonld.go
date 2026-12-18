package layout

import (
	"encoding/json"
	"strings"

	"github.com/a-h/templ"
)

// JSONLD writes each block of structured data in its own script element,
// for Page.Head. It skips a block that does not encode.
func JSONLD(blocks ...any) templ.Component {
	var b strings.Builder
	for _, block := range blocks {
		j, err := json.Marshal(block)
		if err != nil {
			continue
		}
		// json.Marshal escapes <, > and &, so the text cannot end the script.
		b.WriteString(`<script type="application/ld+json">` + string(j) + `</script>`)
	}
	return templ.Raw(b.String())
}

// WebSite returns the schema.org WebSite of a site. url is the home page.
// search is the search URL with {search_term_string} in the place of the
// words, such as https://site/?q={search_term_string}, or empty for a site
// without a search.
func WebSite(name, url, description, search string) map[string]any {
	w := map[string]any{
		"@context":   "https://schema.org",
		"@type":      "WebSite",
		"name":       name,
		"url":        url,
		"inLanguage": "en",
	}
	if description != "" {
		w["description"] = description
	}
	if search != "" {
		w["potentialAction"] = map[string]any{
			"@type":       "SearchAction",
			"target":      search,
			"query-input": "required name=search_term_string",
		}
	}
	return w
}

// Crumb is one page of a BreadcrumbList.
type Crumb struct {
	Name string
	URL  string
}

// Breadcrumbs returns the schema.org BreadcrumbList of a page: the pages
// from the home page to the page.
func Breadcrumbs(crumbs ...Crumb) map[string]any {
	items := make([]map[string]any, len(crumbs))
	for i, c := range crumbs {
		items[i] = map[string]any{
			"@type": "ListItem", "position": i + 1, "name": c.Name, "item": c.URL,
		}
	}
	return map[string]any{
		"@context":        "https://schema.org",
		"@type":           "BreadcrumbList",
		"itemListElement": items,
	}
}
