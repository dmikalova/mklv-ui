package theme

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/dmikalova/mklv-ui/static"
)

// Prefix is the name prefix of the bundle files in a site's static tree.
// With the default base path, the files are under /static/mklv-theme/.
const Prefix = "mklv-theme/"

// The names of the bundle files, with Prefix.
const (
	// CSSFile sets the color roles of each theme and mode.
	CSSFile = Prefix + "theme.css"
	// ScriptFile applies the reader's theme and mode before the first paint.
	ScriptFile = Prefix + "theme.js"
	// EmojiCSSFile has the @font-face rules of the emoji font, if the config has
	// EmojiURL. The page loads it after the load event (layout.Shell), so the
	// emoji font never takes bandwidth from the first paint. Until then the
	// emoji show in the system emoji font.
	EmojiCSSFile = Prefix + "emoji.css"
)

// Config is the theme setup of a site. A site defines it in Go and builds
// the bundle at start, so the site commits no generated theme files.
type Config struct {
	// Default is the name of the default theme. It can be empty only if
	// Themes is empty. It is then "slate".
	Default string
	// Mode is the default mode of a new reader: Dark, Light or System. If it
	// is empty, it is System.
	Mode Mode
	// Modes are the modes to build. The first one is the base mode: its CSS
	// rules need no data-mode. If it is empty, the modes are Dark and Light
	// for System, or only Mode.
	Modes []Mode
	// Variant is the variant of every theme that does not set its own.
	Variant Variant
	// Cookie is where the script keeps the reader's choice.
	Cookie Cookie
	// Themes are the theme specs, in the order of a theme picker. If it is
	// empty, the themes are DefaultThemes.
	Themes []Spec
	// EmojiURL is an optional base URL of one version of the emoji font.
	// See WriteEmojiCSS.
	EmojiURL string
	// Favicon is an optional SVG template with role placeholders. See
	// WriteFavicon. If it is empty, the template is the mklv mark: the grid
	// of the letters MK and LV. The bundle has a favicon for each theme and
	// mode.
	Favicon string
	// Base is the URL path of the site's static files. The default is
	// static.DefaultBase.
	Base string
}

// Bundle is the built theme files of a site, in memory: the CSS, the script
// and the favicons. Mount it in the site's static tree. Each file then has a
// versioned URL that a browser can cache for a year. The script points the
// favicon link at versioned URLs too.
type Bundle struct {
	cfg    Config
	base   Mode
	themes []Theme
	files  fstest.MapFS
}

// NewBundle builds every theme in every mode and writes the files. It fails
// if a theme fails the contrast checks, so a test that calls it catches a
// bad theme before a deploy. A config with only a cookie gives the mklv
// look: DefaultThemes and the mklv mark.
func NewBundle(cfg Config) (*Bundle, error) {
	cfg = cfg.withDefaults()
	if cfg.Base == "" {
		cfg.Base = static.DefaultBase
	}
	modes, err := bundleModes(cfg)
	if err != nil {
		return nil, err
	}
	specs := slices.Clone(cfg.Themes)
	for i := range specs {
		if specs[i].Variant == "" {
			specs[i].Variant = cfg.Variant
		}
	}
	b := &Bundle{cfg: cfg, base: modes[0], files: fstest.MapFS{}}
	var errs []error
	for _, m := range modes {
		ts, err := BuildAll(specs, m)
		b.themes = append(b.themes, ts...)
		errs = append(errs, err)
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	if err := b.write(); err != nil {
		return nil, err
	}
	return b, nil
}

// bundleModes returns the modes to build, the base mode first.
func bundleModes(cfg Config) ([]Mode, error) {
	modes := cfg.Modes
	if len(modes) == 0 {
		modes = []Mode{cfg.Mode}
		if cfg.Mode == System {
			modes = []Mode{Dark, Light}
		}
	}
	if cfg.Mode != System && !slices.Contains(modes, cfg.Mode) {
		return nil, fmt.Errorf("modes %v do not have the default mode %q", modes, cfg.Mode)
	}
	return modes, nil
}

// write makes the files of the bundle.
func (b *Bundle) write() error {
	var css bytes.Buffer
	if err := WriteCSS(&css, b.themes, b.cfg.Default, b.base); err != nil {
		return err
	}
	if err := WriteSystemCSS(&css, b.themes, b.cfg.Default, b.base); err != nil {
		return err
	}
	b.add(strings.TrimPrefix(CSSFile, Prefix), css.Bytes())
	if b.cfg.EmojiURL != "" {
		var emoji bytes.Buffer
		if err := WriteEmojiCSS(&emoji, b.cfg.EmojiURL); err != nil {
			return err
		}
		b.add(strings.TrimPrefix(EmojiCSSFile, Prefix), emoji.Bytes())
	}
	sc := Script{
		Default: b.cfg.Default, Mode: b.cfg.Mode, Base: b.base, Cookie: b.cfg.Cookie,
		Favicons: map[string]string{},
	}
	for _, t := range b.themes {
		var svg bytes.Buffer
		if err := WriteFavicon(&svg, b.cfg.Favicon, t); err != nil {
			return err
		}
		key := t.Name + "-" + string(t.Mode)
		name := "favicon/" + key + ".svg"
		b.add(name, svg.Bytes())
		sc.Favicons[key] = b.cfg.Base + Prefix + name + "?v=" + static.Version(svg.Bytes())
	}
	var js bytes.Buffer
	if err := WriteScript(&js, b.themes, sc); err != nil {
		return err
	}
	b.add(strings.TrimPrefix(ScriptFile, Prefix), js.Bytes())
	return nil
}

func (b *Bundle) add(name string, data []byte) {
	b.files[name] = &fstest.MapFile{Data: data, Mode: 0o444}
}

// FS returns the files, without Prefix, such as "theme.css" and
// "favicon/default-dark.svg".
func (b *Bundle) FS() fs.FS { return b.files }

// Mount adds the files to a site's static tree under Prefix.
//
//	files := static.New(siteFS, bundle.Mount())
//
// The static tree must have the base path of Config.Base.
func (b *Bundle) Mount() static.Option { return static.Mount(Prefix, b.files) }

// Themes returns every theme in every mode, the base mode first.
func (b *Bundle) Themes() []Theme { return slices.Clone(b.themes) }

// Specs returns the theme specs in picker order.
func (b *Bundle) Specs() []Spec { return slices.Clone(b.cfg.Themes) }

// Config returns the config of the bundle.
func (b *Bundle) Config() Config { return b.cfg }

// BaseMode returns the mode of the CSS rules without data-mode.
func (b *Bundle) BaseMode() Mode { return b.base }

// Favicon returns the static name of the favicon of a theme and mode, with
// Prefix, or "" if the bundle does not have the theme in the mode.
func (b *Bundle) Favicon(name string, mode Mode) string {
	file := "favicon/" + name + "-" + string(mode) + ".svg"
	if _, ok := b.files[file]; !ok {
		return ""
	}
	return Prefix + file
}

// HasEmoji reports whether the bundle has EmojiCSSFile.
func (b *Bundle) HasEmoji() bool { return b.cfg.EmojiURL != "" }

// DefaultFavicon returns the static name of the favicon of the default theme
// in the base mode: the icon of a page before the script runs.
func (b *Bundle) DefaultFavicon() string { return b.Favicon(b.cfg.Default, b.base) }

// Mark returns the favicon template as inline SVG. Each role placeholder
// becomes var(--role), so the mark takes the colors of the theme of the
// element around it and follows a theme change at once.
func (b *Bundle) Mark() string { return InlineSVG(b.cfg.Favicon) }

// xmlComment matches an XML comment in an SVG template.
var xmlComment = regexp.MustCompile(`(?s)<!--.*?-->\s*`)

// InlineSVG turns a favicon template into SVG for a page: each role
// placeholder, such as {{primary-container}}, becomes var(--primary-container),
// and the comments go away.
func InlineSVG(template string) string {
	out := rolePlaceholder.ReplaceAllString(template, "var(--$1)")
	return strings.TrimSpace(xmlComment.ReplaceAllString(out, ""))
}
