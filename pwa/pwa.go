// Package pwa serves the web app manifest of one installed app that spans the
// subdomains of a family of sites, and the files that tie the subdomains to
// it.
//
// A manifest belongs to one origin: its start_url and scope must be on the
// origin that serves it. So the family has one root site that serves the
// manifest (Manifest.Handler). Each other site serves the association file
// (Association) that names the manifest id and opts into the scope of the
// app. The root manifest lists those sites in scope_extensions, so a
// Chromium browser on a desktop keeps them in the app window. The app
// shortcuts are the long press menu of the installed app.
//
// The browsers that do not know scope_extensions or navigator.install
// ignore them. The sites still work, and the reader installs from the root
// site.
//
//	m := pwa.Manifest{ID: "/", Name: "KF Cards", StartURL: "/", Scope: "/"}
//	m.Shortcuts = []pwa.Shortcut{{Name: "Decks", URL: "/decks"}} // a redirect on the root site
//	mux.Handle("GET /manifest.webmanifest", m.Handler())
//	mux.Handle("GET "+pwa.AssociationPath, pwa.Association("https://root.example/", "/"))
package pwa

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// AssociationPath is the path of the association file on each site that the
// manifest lists in scope_extensions.
const AssociationPath = "/.well-known/web-app-origin-association"

// ManifestPath is the path of the manifest on the root site.
const ManifestPath = "/manifest.webmanifest"

// Icon is one icon of the app.
type Icon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type,omitempty"`
	Purpose string `json:"purpose,omitempty"`
}

// Shortcut is one item of the menu of the installed app.
type Shortcut struct {
	Name      string `json:"name"`
	ShortName string `json:"short_name,omitempty"`
	URL       string `json:"url"`
	Icons     []Icon `json:"icons,omitempty"`
}

// ScopeExtension is one more origin that belongs to the app.
type ScopeExtension struct {
	Type   string `json:"type"`
	Origin string `json:"origin"`
}

// Manifest is the web app manifest. Display is "standalone" when it is
// empty.
type Manifest struct {
	// ID is the identity of the app. Set it: install flows that start on
	// another origin need it, and a changed start_url must not make a new
	// app.
	ID          string `json:"id"`
	Name        string `json:"name"`
	ShortName   string `json:"short_name,omitempty"`
	Description string `json:"description,omitempty"`
	StartURL    string `json:"start_url"`
	Scope       string `json:"scope"`
	Display     string `json:"display"`
	// ThemeColor and BackgroundColor are fixed for every reader: a browser
	// fetches the manifest without cookies, so they cannot follow the
	// theme of the reader. The theme-color tag of each page does.
	ThemeColor      string           `json:"theme_color,omitempty"`
	BackgroundColor string           `json:"background_color,omitempty"`
	Icons           []Icon           `json:"icons"`
	Shortcuts       []Shortcut       `json:"shortcuts,omitempty"`
	ScopeExtensions []ScopeExtension `json:"scope_extensions,omitempty"`
}

// Extend adds the origins to ScopeExtensions.
func (m *Manifest) Extend(origins ...string) {
	for _, o := range origins {
		m.ScopeExtensions = append(m.ScopeExtensions, ScopeExtension{Type: "origin", Origin: o})
	}
}

// JSON returns the manifest as JSON.
func (m Manifest) JSON() ([]byte, error) {
	if m.Display == "" {
		m.Display = "standalone"
	}

	if m.Icons == nil {
		m.Icons = []Icon{}
	}

	// A browser drops a shortcut whose URL is not in the scope of the
	// manifest, and may not count scope_extensions. So a shortcut is a path
	// on the root site, such as "/decks", that redirects to the other site.
	for _, s := range m.Shortcuts {
		if !strings.HasPrefix(s.URL, "/") || strings.HasPrefix(s.URL, "//") {
			return nil, fmt.Errorf(
				"pwa: shortcut %q URL %q is not a path on the root site",
				s.Name,
				s.URL,
			)
		}
	}

	return json.MarshalIndent(m, "", "  ")
}

// Handler serves the manifest. It panics if the manifest does not encode:
// that is a build mistake. The file is the same for each reader, so it has
// a short cache lifetime and no cookies.
func (m Manifest) Handler() http.Handler {
	b, err := m.JSON()
	if err != nil {
		panic("pwa: " + err.Error())
	}

	return serveJSON(b, "application/manifest+json")
}

// HandlerFunc serves a manifest that depends on the request, such as one
// with the colors of the theme of the reader. The root site links it with
// crossorigin="use-credentials" (layout.Site.Manifest does), so the browser
// sends the cookies. The response varies by the cookies and by the color
// scheme hint, and only the browser caches it.
func HandlerFunc(f func(*http.Request) Manifest) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := f(r).JSON()
		if err != nil {
			http.Error(w, "manifest error", http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "application/manifest+json")
		w.Header().Set("Cache-Control", "private, max-age=3600")
		w.Header().Set("Vary", "Cookie, Sec-CH-Prefers-Color-Scheme")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		if r.Method != http.MethodHead {
			_, _ = w.Write(b)
		}
	})
}

// Association serves the association file of a site that the manifest lists
// in scope_extensions. id is the full id of the app (the manifest id
// resolved against the root origin), and scope is the part of this site
// that belongs to the app, such as "/".
func Association(id, scope string) http.Handler {
	b, err := json.Marshal(map[string]map[string]string{id: {"scope": scope}})
	if err != nil {
		panic("pwa: " + err.Error())
	}

	return serveJSON(b, "application/json")
}

// ID returns the full id of the app: id resolved against the root origin.
// It panics if the result is not an absolute https URL: such an id never
// matches the manifest, so the browser would ignore the association file
// without a message. That is a build mistake.
func ID(origin, id string) string {
	base, err := url.Parse(origin)
	if err != nil {
		panic("pwa: origin: " + err.Error())
	}

	ref, err := url.Parse(id)
	if err != nil {
		panic("pwa: id: " + err.Error())
	}

	full := base.ResolveReference(ref)
	if full.Scheme != "https" || full.Host == "" {
		panic("pwa: the id " + full.String() + " is not an absolute https URL")
	}

	return full.String()
}

func serveJSON(b []byte, contentType string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		// A script on another origin may read it: navigator.install checks it.
		w.Header().Set("Access-Control-Allow-Origin", "*")

		if r.Method == http.MethodHead {
			return
		}

		_, _ = w.Write(b)
	})
}
