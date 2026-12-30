package pwa

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestManifestHandler(t *testing.T) {
	m := Manifest{
		ID: "/", Name: "App", StartURL: "/", Scope: "/",
		Icons:     []Icon{{Src: "/i.png", Sizes: "192x192"}},
		Shortcuts: []Shortcut{{Name: "Decks", URL: "/decks"}},
	}
	m.Extend("https://decks.example")

	w := httptest.NewRecorder()
	m.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, ManifestPath, nil))

	if ct := w.Header().Get("Content-Type"); ct != "application/manifest+json" {
		t.Errorf("content type = %q", ct)
	}

	var got Manifest
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}

	if got.Display != "standalone" || got.ID != "/" {
		t.Errorf("manifest = %+v", got)
	}

	if len(got.ScopeExtensions) != 1 || got.ScopeExtensions[0].Origin != "https://decks.example" ||
		got.ScopeExtensions[0].Type != "origin" {
		t.Errorf("scope_extensions = %+v", got.ScopeExtensions)
	}

	if len(got.Shortcuts) != 1 || got.Shortcuts[0].URL != "/decks" {
		t.Errorf("shortcuts = %+v", got.Shortcuts)
	}
}

func TestHandlerFunc(t *testing.T) {
	h := HandlerFunc(func(r *http.Request) Manifest {
		return Manifest{ID: "/", Name: r.URL.Query().Get("n"), ThemeColor: "#123456"}
	})

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/manifest.webmanifest?n=Hi", nil))

	if !bytes.Contains(w.Body.Bytes(), []byte("\"name\": \"Hi\"")) ||
		!strings.Contains(w.Header().Get("Vary"), "Cookie") ||
		!strings.HasPrefix(w.Header().Get("Cache-Control"), "private") {
		t.Errorf("headers = %v, body %s", w.Header(), w.Body)
	}
}

func TestAssociation(t *testing.T) {
	w := httptest.NewRecorder()
	Association(
		"https://root.example/",
		"/",
	).ServeHTTP(w, httptest.NewRequest(http.MethodGet, AssociationPath, nil))

	var got map[string]map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}

	if got["https://root.example/"]["scope"] != "/" {
		t.Errorf("association = %v", got)
	}
}

func TestID(t *testing.T) {
	if got := ID("https://root.example", "/"); got != "https://root.example/" {
		t.Errorf("ID = %q", got)
	}
}

func TestShortcutMustBeOnTheRoot(t *testing.T) {
	for _, u := range []string{"https://decks.example/", "//decks.example/", "decks"} {
		m := Manifest{ID: "/", Shortcuts: []Shortcut{{Name: "Decks", URL: u}}}
		if _, err := m.JSON(); err == nil {
			t.Errorf("shortcut %q is accepted", u)
		}
	}
}

func TestIconsNeverNull(t *testing.T) {
	b, err := Manifest{ID: "/"}.JSON()
	if err != nil || !bytes.Contains(b, []byte(`"icons": []`)) {
		t.Errorf("manifest = %s, %v", b, err)
	}
}

func TestIDPanicsOnABadOrigin(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("ID accepts an origin without a scheme")
		}
	}()

	ID("example.com", "/")
}

func TestHandlerHeaders(t *testing.T) {
	w := httptest.NewRecorder()
	Association(
		"https://root.example/",
		"/",
	).ServeHTTP(w, httptest.NewRequest(http.MethodHead, AssociationPath, nil))

	if w.Header().Get("Access-Control-Allow-Origin") != "*" ||
		w.Header().Get("Content-Type") != "application/json" ||
		w.Header().Get("Cache-Control") == "" ||
		w.Body.Len() != 0 {
		t.Errorf("headers = %v, body %q", w.Header(), w.Body)
	}
}
