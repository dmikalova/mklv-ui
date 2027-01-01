package theme

import _ "embed"

// defaultTheme is the name of the default theme of DefaultThemes.
const defaultTheme = "slate"

// defaultFavicon is the favicon template of a site that gives none: the
// 2x2 grid of the letters MK and LV.
//
//go:embed favicon.svg
var defaultFavicon string

// DefaultThemes returns the mklv themes: slate, moss and plum. NewBundle uses
// them, with slate as the default theme, if the config has no themes.
func DefaultThemes() []Spec {
	return []Spec{
		{Name: defaultTheme, Label: "Slate", Seed: "#3f6ea8", Tertiary: "#b8762a"},
		{Name: "moss", Label: "Moss", Seed: "#4a7c59", Tertiary: "#b8762a"},
		{Name: "plum", Label: "Plum", Seed: "#7d4e8a", Tertiary: "#b8762a"},
	}
}

// withDefaults returns the config with the mklv look in the place of each
// part that the site leaves empty. A site with its own themes must name its
// default theme.
func (cfg Config) withDefaults() Config {
	if len(cfg.Themes) == 0 {
		cfg.Themes = DefaultThemes()
		if cfg.Default == "" {
			cfg.Default = defaultTheme
		}
	}
	if cfg.Mode == "" {
		cfg.Mode = System
	}
	if cfg.Favicon == "" {
		cfg.Favicon = defaultFavicon
	}
	return cfg
}
