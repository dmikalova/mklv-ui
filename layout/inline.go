package layout

import (
	"html"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/dmikalova/mklv-ui/theme"
)

// The head puts the files that block the first paint in the page: the theme
// script, the tz script and the style sheets. Then the first paint needs no
// more requests. The files stay in the static tree, with their versioned
// URLs, for anything else that links them.

// cssURL matches a url() in a style sheet, with or without quotes.
var cssURL = regexp.MustCompile(`url\(\s*(["']?)([^"')]+)(["']?)\s*\)`)

// inlineStyle returns a style element with the style sheet name, or "" if
// name is not a file. A relative url() in the sheet becomes the versioned
// URL of the file, because the page is not in the directory of the sheet.
func (s *Site) inlineStyle(name string) string {
	b, ok := s.Files.Bytes(name)
	if !ok {
		return ""
	}

	dir := path.Dir(name)
	css := cssURL.ReplaceAllStringFunc(string(b), func(m string) string {
		sub := cssURL.FindStringSubmatch(m)
		ref := sub[2]

		if sub[1] != sub[3] || !relative(ref) {
			return m
		}

		return `url("` + s.asset(path.Join(dir, ref)) + `")`
	})

	// A "</" cannot end the style element. \3c is "<" in CSS.
	css = strings.ReplaceAll(css, "</", `\3c /`)

	return "<style>" + css + "</style>"
}

// relative reports whether a url() reference is relative to the sheet.
func relative(ref string) bool {
	return !strings.HasPrefix(ref, "/") && !strings.HasPrefix(ref, "#") &&
		!strings.Contains(ref, ":")
}

// inlineScript returns the source of the script name for a script element,
// and false if name is not a file. A "</" cannot end the element, so it
// becomes "<\/", which is the same in a JavaScript string, a regular
// expression and a comment.
func (s *Site) inlineScript(name string) (string, bool) {
	b, ok := s.Files.Bytes(name)
	if !ok {
		return "", false
	}

	return strings.ReplaceAll(string(b), "</", `<\/`), true
}

// scriptTag returns a script element with the script name in it, and the
// data attributes in attrs. If name is not a file, the element links it.
func (s *Site) scriptTag(name string, attrs map[string]string) string {
	var b strings.Builder

	b.WriteString("<script")

	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	for _, k := range keys {
		b.WriteString(" " + k + `="` + html.EscapeString(attrs[k]) + `"`)
	}

	src, ok := s.inlineScript(name)
	if !ok {
		b.WriteString(` src="` + html.EscapeString(s.asset(name)) + `"></script>`)

		return b.String()
	}

	b.WriteString(">" + src + "</script>")

	return b.String()
}

// styleTag returns a style element with the style sheet name in it. If name
// is not a file, it returns a link to it.
func (s *Site) styleTag(name string) string {
	if css := s.inlineStyle(name); css != "" {
		return css
	}

	return `<link rel="stylesheet" href="` + html.EscapeString(s.asset(name)) + `">`
}

// emojiLoader returns a script that adds the emoji style sheet after the
// load event, and a noscript link for a page without scripts. Then the emoji
// font never takes bandwidth from the first paint, and a page without emoji
// does not load it. Until it loads, emoji show in the system emoji font. A
// browser loads only the chunks of the font that the page uses.
func (s *Site) emojiLoader() string {
	if s.Theme == nil || !s.Theme.HasEmoji() {
		return ""
	}

	href := html.EscapeString(s.asset(theme.EmojiCSSFile))

	return `<script>addEventListener("load",()=>{const l=document.createElement("link");` +
		`l.rel="stylesheet";l.href="` + href + `";document.head.append(l)})</script>` +
		`<noscript><link rel="stylesheet" href="` + href + `"></noscript>`
}
