// Command mklv-theme builds a site's themes and reads seed colors from
// images.
//
//	mklv-theme build <config.json>               write the CSS, script and preview
//	mklv-theme preview <config.json> <out.html>  write only the preview page
//	mklv-theme sample <samples.json>             set colors from image regions
//	mklv-theme seeds <image>...                  print each image's color clusters
//
// The config file is JSON:
//
//	{
//	  "mode": "dark",
//	  "modes": ["dark", "light"],
//	  "default": "default",
//	  "variant": "fidelity",
//	  "cookie": {"name": "kf-theme", "domain": "keyforge.cards"},
//	  "themes": [{"name": "default", "label": "Default", "seed": "#f5a623"}],
//	  "emoji": {"url": "https://example.com/fonts/noto-color-emoji/v50/"},
//	  "favicon": {"template": "favicon.svg", "dir": "static/favicon",
//	              "url": "/static/favicon/", "default": "static/favicon.svg"},
//	  "out": {"css": "theme.css", "script": "theme.js",
//	          "tailwind": "theme.tailwind.css", "preview": "tmp/preview.html"}
//	}
//
// The out paths are relative to the config file. Each one is optional.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"slices"

	_ "golang.org/x/image/webp"

	"github.com/dmikalova/mklv-ui/theme"
)

type config struct {
	// Mode is the default mode.
	Mode theme.Mode `json:"mode"`
	// Modes are all the modes to build, the default mode too. If it is
	// empty, only the default mode is built.
	Modes   []theme.Mode `json:"modes,omitempty"`
	Default string       `json:"default"`
	// Variant is the variant of every theme that does not set its own.
	Variant theme.Variant `json:"variant,omitempty"`
	Cookie  theme.Cookie  `json:"cookie"`
	Themes  []theme.Spec  `json:"themes"`
	// Emoji turns on the self-hosted emoji font. If it is set, the CSS also
	// gets the @font-face rules of theme.WriteEmojiCSS.
	Emoji *struct {
		// URL is the base URL of one font version.
		URL string `json:"url"`
	} `json:"emoji,omitempty"`
	// Favicon turns on a favicon for each theme and mode, and the script
	// points the page's icon at the reader's one.
	Favicon *favicon `json:"favicon,omitempty"`
	Out     struct {
		CSS      string `json:"css,omitempty"`
		Script   string `json:"script,omitempty"`
		Tailwind string `json:"tailwind,omitempty"`
		Preview  string `json:"preview,omitempty"`
	} `json:"out"`
}

// favicon is the favicon setup of a config. The paths are relative to the
// config file.
type favicon struct {
	// Template is an SVG with role placeholders, such as
	// {{primary-container}}. See theme.WriteFavicon.
	Template string `json:"template"`
	// Dir gets one favicon for each theme and mode: <theme>-<mode>.svg.
	Dir string `json:"dir"`
	// URL is the URL of Dir on the site, with a trailing slash.
	URL string `json:"url"`
	// Default is an optional path that gets the favicon of the default theme
	// in the default mode, for pages that run no script.
	Default string `json:"default,omitempty"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "mklv-theme:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	if len(args) < 2 {
		return errors.New(usage)
	}
	switch args[0] {
	case "build":
		return build(args[1], stdout)
	case "preview":
		if len(args) != 3 {
			return errors.New(usage)
		}
		return preview(args[1], args[2], stdout)
	case "sample":
		return sample(args[1], stdout)
	case "seeds":
		return seeds(args[1:], stdout)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

const usage = `usage:
  mklv-theme build <config.json>
  mklv-theme preview <config.json> <out.html>
  mklv-theme sample <samples.json>
  mklv-theme seeds <image> [image]`

// decodeStrict decodes a JSON file and rejects unknown fields.
func decodeStrict(path string, v any) error {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// load reads a config file and builds its themes.
func load(path string) (config, []theme.Theme, error) {
	var cfg config
	if err := decodeStrict(path, &cfg); err != nil {
		return cfg, nil, err
	}
	return loadConfig(cfg)
}

// loadConfig builds the themes of a config. A theme with no variant gets the
// config's variant.
func loadConfig(cfg config) (config, []theme.Theme, error) {
	specs := slices.Clone(cfg.Themes)
	for i := range specs {
		if specs[i].Variant == "" {
			specs[i].Variant = cfg.Variant
		}
	}
	modes := cfgModes(cfg)
	if cfg.Mode != theme.System && !slices.Contains(modes, cfg.Mode) {
		return cfg, nil, fmt.Errorf("modes %v do not have the default mode %q", modes, cfg.Mode)
	}
	var themes []theme.Theme
	var errs []error
	for _, m := range modes {
		ts, err := theme.BuildAll(specs, m)
		themes = append(themes, ts...)
		errs = append(errs, err)
	}
	return cfg, themes, errors.Join(errs...)
}

// cfgModes returns the modes to build, the base mode first. With no modes,
// they are Dark and Light for the System default, or the default mode.
func cfgModes(cfg config) []theme.Mode {
	switch {
	case len(cfg.Modes) > 0:
		return cfg.Modes
	case cfg.Mode == theme.System:
		return []theme.Mode{theme.Dark, theme.Light}
	default:
		return []theme.Mode{cfg.Mode}
	}
}

// preview builds the themes of a config file and writes only the preview
// page, to out.
func preview(path, out string, stdout io.Writer) error {
	_, themes, err := load(path)
	if err != nil {
		return err
	}
	var b bytes.Buffer
	if err := theme.WritePreview(&b, themes); err != nil {
		return err
	}
	return writeFile(filepath.Clean(out), b.Bytes(), stdout)
}

func writeFile(p string, data []byte, stdout io.Writer) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}
	if err := os.WriteFile(p, data, 0o600); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(stdout, "wrote", p)
	return nil
}

func build(path string, stdout io.Writer) error {
	cfg, themes, err := load(path)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	base := cfgModes(cfg)[0]
	outputs := []output{
		{cfg.Out.CSS, func(w io.Writer) error {
			if err := theme.WriteCSS(w, themes, cfg.Default, base); err != nil {
				return err
			}
			if cfg.Mode == theme.System {
				if err := theme.WriteSystemCSS(w, themes, cfg.Default, base); err != nil {
					return err
				}
			}
			if cfg.Emoji == nil {
				return nil
			}
			return theme.WriteEmojiCSS(w, cfg.Emoji.URL)
		}},
		{
			cfg.Out.Script,
			func(w io.Writer) error {
				sc := theme.Script{
					Default: cfg.Default,
					Mode:    cfg.Mode,
					Base:    base,
					Cookie:  cfg.Cookie,
				}
				if cfg.Favicon != nil {
					sc.FaviconURL = cfg.Favicon.URL
				}
				return theme.WriteScript(w, themes, sc)
			},
		},
		{cfg.Out.Tailwind, theme.WriteTailwind},
		{cfg.Out.Preview, func(w io.Writer) error { return theme.WritePreview(w, themes) }},
	}
	favicons, err := faviconOutputs(cfg, themes, dir)
	if err != nil {
		return err
	}
	outputs = append(outputs, favicons...)
	for _, o := range outputs {
		if o.path == "" {
			continue
		}
		var b bytes.Buffer
		if err := o.write(&b); err != nil {
			return err
		}
		if err := writeFile(filepath.Join(dir, o.path), b.Bytes(), stdout); err != nil {
			return err
		}
	}
	for _, t := range themes {
		if t.Contrast > 0 {
			_, _ = fmt.Fprintf(
				stdout,
				"%s (%s): raised the contrast level to %.2f\n",
				t.Name,
				t.Mode,
				t.Contrast,
			)
		}
	}
	return nil
}

func seeds(paths []string, stdout io.Writer) error {
	for _, p := range paths {
		f, err := os.Open(filepath.Clean(p))
		if err != nil {
			return err
		}
		img, _, err := image.Decode(f)
		_ = f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		all, families := theme.Seeds(img, 16)
		seed, accent := theme.Pick(families)
		_, _ = fmt.Fprintf(stdout, "%s\n  pick    seed %q  accent %q\n", p, seed, accent)
		for _, f := range families {
			_, _ = fmt.Fprintf(
				stdout,
				"  family  %s  weight %5.2f  %d clusters\n",
				swatch(f.Seed),
				f.Weight,
				len(f.Swatches),
			)
		}
		for _, s := range all {
			if s.Share < 0.005 {
				break
			}
			_, _ = fmt.Fprintf(stdout, "  cluster %s\n", swatch(s))
		}
	}
	return nil
}

func swatch(s theme.Swatch) string {
	return fmt.Sprintf(
		"%s  hue %3.0f  chroma %2.0f  tone %2.0f  %4.1f%%",
		s.Color,
		s.Hue,
		s.Chroma,
		s.Tone,
		100*s.Share,
	)
}
