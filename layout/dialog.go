package layout

import (
	"strings"

	"github.com/a-h/templ"
)

// joinClass joins the non-empty class names with a space.
func joinClass(names ...string) string {
	var out []string
	for _, n := range names {
		if n != "" {
			out = append(out, n)
		}
	}
	return strings.Join(out, " ")
}

// languageAttrs are the data attributes that the language script reads.
func (s *Site) languageAttrs() templ.Attributes {
	a := templ.Attributes{
		"data-mk-cookie":  s.Language.CookieName(),
		"data-mk-param":   s.Language.ParamName(),
		"data-mk-default": s.Language.DefaultCode(),
	}
	if s.Language.Domain != "" {
		a["data-mk-domain"] = s.Language.Domain
	}
	return a
}

// helpAttrs are the attributes of the help dialog: data-mk-beside shows it
// under the header.
func helpAttrs(h Help) templ.Attributes {
	if h.Beside {
		return templ.Attributes{"data-mk-beside": true}
	}
	return nil
}
