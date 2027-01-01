package theme

import (
	"slices"
	"strings"
	"testing"
)

func TestBundleDefaultsToTheMklvLook(t *testing.T) {
	t.Parallel()
	b, err := NewBundle(Config{Cookie: Cookie{Name: "mklv-theme"}})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range b.Specs() {
		names = append(names, s.Name)
		for _, m := range []Mode{Dark, Light} {
			if b.Favicon(s.Name, m) == "" {
				t.Errorf("%s (%s) has no favicon", s.Name, m)
			}
		}
	}
	if !slices.Equal(names, []string{"moss", "slate", "plum", "firefly", "axolotl", "salamander"}) {
		t.Errorf("themes = %v", names)
	}
	if b.DefaultFavicon() != "mklv-theme/favicon/moss-dark.svg" {
		t.Errorf("DefaultFavicon = %q", b.DefaultFavicon())
	}
	if b.Config().Mode != System {
		t.Errorf("mode = %q, want system", b.Config().Mode)
	}
	if b.Mark() != InlineSVG(defaultFavicon) {
		t.Error("the mark is not the default favicon")
	}
	for _, role := range []Role{PrimaryContainer, OnPrimaryContainer} {
		if !strings.Contains(b.Mark(), "var(--"+string(role)+")") {
			t.Errorf("the mark does not use %s", role)
		}
	}
}

func TestBundleKeepsTheLookOfTheSite(t *testing.T) {
	t.Parallel()
	b := testBundle(t, Dark)
	if got := b.Specs(); len(got) != 2 || got[0].Name != "default" {
		t.Errorf("themes = %v", got)
	}
	if b.Mark() != InlineSVG(testFavicon) {
		t.Error("the mark is not the favicon of the site")
	}
}

func TestBundleDefaultsArePickedOneByOne(t *testing.T) {
	t.Parallel()
	cookie := Cookie{Name: "c"}
	own, err := NewBundle(Config{
		Default: "own", Mode: Light, Cookie: cookie,
		Themes: []Spec{{Name: "own", Seed: "#f5a623"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(own.Specs()) != 1 || own.Mark() != InlineSVG(defaultFavicon) {
		t.Error("a site with only its own themes does not get the default mark")
	}
	plum, err := NewBundle(Config{Default: "plum", Cookie: cookie, Favicon: testFavicon})
	if err != nil {
		t.Fatal(err)
	}
	if plum.DefaultFavicon() != "mklv-theme/favicon/plum-dark.svg" ||
		plum.Mark() != InlineSVG(testFavicon) {
		t.Error("a site with only its own mark does not get the default themes")
	}
	if _, err := NewBundle(Config{
		Cookie: cookie, Themes: []Spec{{Name: "own", Seed: "#f5a623"}},
	}); err == nil {
		t.Error("NewBundle accepted own themes without a default theme")
	}
}

// TestSlateIsPureGrey checks that no role of slate has a hue, except the
// error roles.
func TestSlateIsPureGrey(t *testing.T) {
	t.Parallel()
	for _, s := range DefaultThemes() {
		if s.Name != "slate" {
			continue
		}
		for _, m := range []Mode{Dark, Light} {
			built, err := Build(s, m)
			if err != nil {
				t.Fatal(err)
			}
			for role, c := range built.Colors {
				if strings.Contains(string(role), "error") {
					continue
				}
				if c[1:3] != c[3:5] || c[3:5] != c[5:7] {
					t.Errorf("%s: %s = %s", m, role, c)
				}
			}
		}
		return
	}
	t.Error("there is no slate theme")
}
