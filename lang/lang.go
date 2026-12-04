// Package lang holds the language setting of a site: the languages that it
// offers, the choice of the reader, and the server side that reads it.
//
// The reader picks a language in the Language dialog of the layout. The
// script keeps the choice in a cookie, as the theme script keeps the theme,
// on the parent domain when Cookie.Domain is set. The cookie is a
// preference that the reader chose, so it needs no consent and no banner
// (project-standards docs/standards/cookies-and-privacy.md).
//
// The server picks the language of a request in this order:
//
//  1. The query parameter (Setting.Param), such as ?lang=de. A link to one
//     language, such as an hreflang alternate, uses it.
//  2. The cookie.
//  3. The Accept-Language header, if it names a language that the site
//     offers.
//  4. The default language.
//
// A page that depends on the language must vary by it. Call Vary on the
// response.
package lang

import (
	"cmp"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Language is one language that a site offers.
type Language struct {
	// Code is the language code in the cookie, the query and the lang
	// attribute, such as "de". Use a BCP 47 tag.
	Code string
	// Name is the name of the language in the language itself, such as
	// "Deutsch". The default is Names[Code], or the code.
	Name string
	// Note is a short text after the name in the dialog, such as "90% of
	// the cards". It is optional.
	Note string
}

// Label returns the text of the language in the dialog: the name and the
// code, such as "Deutsch (de)".
func (l Language) Label() string {
	return cmp.Or(l.Name, Names[l.Code], l.Code) + " (" + l.Code + ")"
}

// Names are the names of common languages in the languages themselves, by
// code.
var Names = map[string]string{
	"de":      "Deutsch",
	"en":      "English",
	"es":      "Español",
	"fr":      "Français",
	"it":      "Italiano",
	"ja":      "日本語",
	"ko":      "한국어",
	"nl":      "Nederlands",
	"pl":      "Polski",
	"pt":      "Português",
	"ru":      "Русский",
	"th":      "ไทย",
	"vi":      "Tiếng Việt",
	"zh-Hans": "简体中文",
	"zh-Hant": "繁體中文",
}

// Setting is the language setting of a site.
type Setting struct {
	// Languages are the languages of the site, in the order of the dialog.
	// The dialog shows only with two or more.
	Languages []Language
	// Default is the language without a choice. The default is "en".
	Default string
	// Cookie is the name of the cookie, such as "kf-lang". The default is
	// "lang".
	Cookie string
	// Domain is the parent domain of the cookie, such as "keyforge.cards".
	// Then every site of the domain shares the choice. It is optional.
	Domain string
	// Param is the query parameter that picks a language for one URL. The
	// default is "lang".
	Param string
}

// CookieName returns the name of the cookie.
func (s *Setting) CookieName() string { return cmp.Or(s.Cookie, "lang") }

// ParamName returns the name of the query parameter.
func (s *Setting) ParamName() string { return cmp.Or(s.Param, "lang") }

// DefaultCode returns the default language.
func (s *Setting) DefaultCode() string { return cmp.Or(s.Default, "en") }

// Has reports whether the site offers the language.
func (s *Setting) Has(code string) bool {
	return slices.ContainsFunc(s.Languages, func(l Language) bool { return l.Code == code })
}

// find returns the code of the offered language that matches a tag, or "".
// The case does not matter, and "de-AT" matches "de".
func (s *Setting) find(tag string) string {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return ""
	}
	// Try the tag, then the tag without its last part: "zh-Hans-CN",
	// "zh-Hans", "zh".
	for {
		for _, l := range s.Languages {
			if strings.EqualFold(l.Code, tag) {
				return l.Code
			}
		}
		i := strings.LastIndex(tag, "-")
		if i < 0 {
			return ""
		}
		tag = tag[:i]
	}
}

// Pick returns the language of a request: the query parameter, the
// cookie, the Accept-Language header, or the default. It returns only a
// language that the site offers, or the default.
func (s *Setting) Pick(r *http.Request) string {
	if c := s.find(r.URL.Query().Get(s.ParamName())); c != "" {
		return c
	}
	if c, err := r.Cookie(s.CookieName()); err == nil {
		v, _ := url.QueryUnescape(c.Value)
		if code := s.find(v); code != "" {
			return code
		}
	}
	for _, tag := range Accepted(r.Header.Get("Accept-Language")) {
		if c := s.find(tag); c != "" {
			return c
		}
	}
	return s.DefaultCode()
}

// Explicit reports whether the request names its language in the query
// parameter. A page for one explicit language is its own URL for search
// engines.
func (s *Setting) Explicit(r *http.Request) bool {
	return s.find(r.URL.Query().Get(s.ParamName())) != ""
}

// URL returns the URL of a path in a language: the path with the query
// parameter of the language. The default language has no parameter.
func (s *Setting) URL(u *url.URL, code string) string {
	out := *u
	q := out.Query()
	if code == s.DefaultCode() {
		q.Del(s.ParamName())
	} else {
		q.Set(s.ParamName(), code)
	}
	out.RawQuery = q.Encode()
	return out.RequestURI()
}

// Vary adds the request headers that change the language to the Vary
// header of a response.
func Vary(w http.ResponseWriter) {
	w.Header().Add("Vary", "Cookie")
	w.Header().Add("Vary", "Accept-Language")
}

// Accepted returns the language tags of an Accept-Language header, the
// highest weight first. It leaves out "*" and the tags with weight 0.
func Accepted(header string) []string {
	type tag struct {
		name string
		q    float64
	}
	var tags []tag
	for part := range strings.SplitSeq(header, ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		name = strings.TrimSpace(name)
		if name == "" || name == "*" || len(name) > 35 {
			continue
		}
		q := 1.0
		if v, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			f, err := strconv.ParseFloat(v, 64)
			if err != nil {
				continue
			}
			q = f
		}
		if q <= 0 {
			continue
		}
		tags = append(tags, tag{name, q})
		if len(tags) == 16 {
			break
		}
	}
	slices.SortStableFunc(tags, func(a, b tag) int { return cmp.Compare(b.q, a.q) })
	out := make([]string, len(tags))
	for i, t := range tags {
		out[i] = t.name
	}
	return out
}
