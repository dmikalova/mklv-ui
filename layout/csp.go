package layout

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"regexp"
	"slices"
	"strings"

	"github.com/a-h/templ"
)

// inlineElement matches a script or a style element of the head, with its
// attributes and its content.
var inlineElement = regexp.MustCompile(`(?s)<(script|style)(\s[^>]*)?>(.*?)</(?:script|style)>`)

// InlineHashes returns the Content-Security-Policy sources of the inline
// scripts and style sheets that the head and the header put in each page
// (inline.go), as 'sha256-...' values. A site with a strict policy, such as script-src
// 'self', adds them to script-src and style-src. The hashes do not depend on
// the page. Page.Head is the content of the site, so the site adds the
// sources of its own inline elements.
func (s *Site) InlineHashes() (scripts, styles []string, err error) {
	var b strings.Builder
	for _, c := range []templ.Component{Head(s, Page{}), Header(s, Page{})} {
		if err := c.Render(context.Background(), &b); err != nil {
			return nil, nil, err
		}
	}

	for _, m := range inlineElement.FindAllStringSubmatch(b.String(), -1) {
		tag, attrs, body := m[1], m[2], m[3]
		if body == "" || strings.Contains(attrs, "src=") {
			continue
		}

		sum := sha256.Sum256([]byte(body))
		src := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"

		if tag == "script" {
			scripts = append(scripts, src)
		} else {
			styles = append(styles, src)
		}
	}

	return slices.Compact(scripts), slices.Compact(styles), nil
}
