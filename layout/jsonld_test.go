package layout_test

import (
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/layout"
)

// TestJSONLD checks the script elements of the structured data, and that a
// text with </script> cannot end the script.
func TestJSONLD(t *testing.T) {
	html := render(t, layout.JSONLD(
		layout.WebSite(
			"Site </script>",
			"https://s.test/",
			"",
			"https://s.test/?q={search_term_string}",
		),
		layout.Breadcrumbs(
			layout.Crumb{Name: "Site", URL: "https://s.test/"},
			layout.Crumb{Name: "Page", URL: "https://s.test/p"},
		),
		func() {},
	))
	for _, want := range []string{
		`<script type="application/ld+json">{"@context":"https://schema.org","@type":"WebSite"`,
		`"name":"Site \u003c/script\u003e"`,
		`"potentialAction":{"@type":"SearchAction","query-input":"required name=search_term_string",` +
			`"target":"https://s.test/?q={search_term_string}"}`,
		`"itemListElement":[{"@type":"ListItem","item":"https://s.test/","name":"Site","position":1},`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in %s", want, html)
		}
	}
	if n := strings.Count(html, "<script"); n != 2 {
		t.Errorf("%d scripts, want 2: %s", n, html)
	}
	if _, ok := layout.WebSite("S", "u", "", "")["potentialAction"]; ok {
		t.Error("a site without a search has a SearchAction")
	}
}
