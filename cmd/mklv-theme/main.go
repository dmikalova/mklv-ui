// Command mklv-theme builds a site's themes and reads seed colors from
// images.
//
//	mklv-theme build <config.json>   write the CSS, script and preview
//	mklv-theme seeds <image>...      print the color clusters of each image
//
// The config file is JSON:
//
//	{
//	  "mode": "dark",
//	  "default": "default",
//	  "variant": "fidelity",
//	  "cookie": {"name": "kf-theme", "domain": "keyforge.cards"},
//	  "themes": [{"name": "default", "label": "Default", "seed": "#f5a623"}],
//	  "emoji": {"url": "https://example.com/fonts/noto-color-emoji/v50/"},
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

	_ "golang.org/x/image/webp"

	"github.com/dmikalova/mklv-ui/theme"
)

type config struct {
	Mode    theme.Mode `json:"mode"`
	Default string     `json:"default"`
	// Variant is the variant of every theme that does not set its own.
	Variant theme.Variant `json:"variant"`
	Cookie  theme.Cookie  `json:"cookie"`
	Themes  []theme.Spec  `json:"themes"`
	// Emoji turns on the self-hosted emoji font. If it is set, the CSS also
	// gets the @font-face rules of theme.WriteEmojiCSS.
	Emoji *struct {
		// URL is the base URL of one font version.
		URL string `json:"url"`
	} `json:"emoji"`
	Out struct {
		CSS      string `json:"css"`
		Script   string `json:"script"`
		Tailwind string `json:"tailwind"`
		Preview  string `json:"preview"`
	} `json:"out"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "mklv-theme:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	if len(args) < 2 {
		return errors.New(
			"usage: mklv-theme build <config.json> | mklv-theme seeds <image> [image]",
		)
	}
	switch args[0] {
	case "build":
		return build(args[1], stdout)
	case "seeds":
		return seeds(args[1:], stdout)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func build(path string, stdout io.Writer) error {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var cfg config
	if err := dec.Decode(&cfg); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for i := range cfg.Themes {
		if cfg.Themes[i].Variant == "" {
			cfg.Themes[i].Variant = cfg.Variant
		}
	}
	themes, err := theme.BuildAll(cfg.Themes, cfg.Mode)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	outputs := []struct {
		path  string
		write func(io.Writer) error
	}{
		{cfg.Out.CSS, func(w io.Writer) error {
			if err := theme.WriteCSS(w, themes, cfg.Default); err != nil || cfg.Emoji == nil {
				return err
			}
			return theme.WriteEmojiCSS(w, cfg.Emoji.URL)
		}},
		{
			cfg.Out.Script,
			func(w io.Writer) error { return theme.WriteScript(w, themes, cfg.Default, cfg.Cookie) },
		},
		{cfg.Out.Tailwind, theme.WriteTailwind},
		{cfg.Out.Preview, func(w io.Writer) error { return theme.WritePreview(w, themes) }},
	}
	for _, o := range outputs {
		if o.path == "" {
			continue
		}
		var b bytes.Buffer
		if err := o.write(&b); err != nil {
			return err
		}
		p := filepath.Join(dir, o.path)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			return err
		}
		if err := os.WriteFile(p, b.Bytes(), 0o600); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(stdout, "wrote", p)
	}
	for _, t := range themes {
		if t.Contrast > 0 {
			_, _ = fmt.Fprintf(
				stdout,
				"%s: raised the contrast level to %.2f\n",
				t.Name,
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
