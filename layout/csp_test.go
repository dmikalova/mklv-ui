package layout_test

import (
	"crypto/sha256"
	"encoding/base64"
	"regexp"
	"slices"
	"testing"

	"github.com/dmikalova/mklv-ui/layout"
)

// TestInlineHashes checks that each inline script and style element of a
// whole page has its hash in InlineHashes, so a strict policy allows it.
func TestInlineHashes(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.TZ = true
	s.HeadingFont = &layout.HeadingFont{
		Family: "Teuton",
		File:   layout.Font{Name: "css/app.css", Type: "font/woff"},
	}

	scripts, styles, err := s.InlineHashes()
	if err != nil {
		t.Fatal(err)
	}

	if len(scripts) == 0 || len(styles) == 0 {
		t.Fatalf("scripts %v, styles %v", scripts, styles)
	}

	page := render(t, layout.Shell(s, layout.Page{Title: "Troll"}))
	el := regexp.MustCompile(`(?s)<(script|style)(\s[^>]*)?>(.*?)</(?:script|style)>`)
	n := 0

	for _, m := range el.FindAllStringSubmatch(page, -1) {
		if m[3] == "" || regexp.MustCompile(`src=|type="application/ld\+json"`).MatchString(m[2]) {
			continue
		}

		n++
		sum := sha256.Sum256([]byte(m[3]))
		src := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"

		list := styles
		if m[1] == "script" {
			list = scripts
		}

		if !slices.Contains(list, src) {
			t.Errorf("inline %s %.60q has no hash", m[1], m[3])
		}
	}

	if n == 0 {
		t.Fatal("the page has no inline element")
	}
}
