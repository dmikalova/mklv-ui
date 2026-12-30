package pwa

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestManifestHandler(t *testing.T) {
	m := Manifest{
		ID: "/", Name: "App", StartURL: "/", Scope: "/",
		Icons:     []Icon{{Src: "/i.png", Sizes: "192x192"}},
		Shortcuts: []Shortcut{{Name: "Decks", URL: "https://decks.example/"}},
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

	if len(got.Shortcuts) != 1 || got.Shortcuts[0].URL != "https://decks.example/" {
		t.Errorf("shortcuts = %+v", got.Shortcuts)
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
