package theme

import (
	"fmt"
	"io"
	"regexp"
	"slices"
)

// rolePlaceholder matches a role placeholder in a favicon template, such as
// {{primary-container}}.
var rolePlaceholder = regexp.MustCompile(`\{\{([a-z-]+)\}\}`)

// WriteFavicon writes a favicon for one theme from an SVG template. The
// template names colors as role placeholders, such as {{primary-container}}
// and {{on-primary-container}}. WriteFavicon puts the theme's color of each
// role in its place. A placeholder that is not a role is an error. Pick
// roles that Pairs checks together, so the icon has the contrast of the
// theme.
func WriteFavicon(w io.Writer, template string, t Theme) error {
	var bad []string
	out := rolePlaceholder.ReplaceAllStringFunc(template, func(m string) string {
		r := Role(rolePlaceholder.FindStringSubmatch(m)[1])
		if !slices.Contains(Roles, r) {
			bad = append(bad, m)
			return m
		}
		return t.Colors[r]
	})
	if len(bad) > 0 {
		return fmt.Errorf("favicon template: %v are not roles", bad)
	}
	_, err := io.WriteString(w, out)
	return err
}
