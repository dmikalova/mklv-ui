package main

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/dmikalova/mklv-ui/theme"
)

// sampleConfig is the input of the sample command:
//
//	{
//	  "themes": "themes.json",
//	  "regions": {
//	    "seed": {"box": [0.12, 0.545, 0.88, 0.58], "method": "vivid"},
//	    "secondary": {"box": [0.37, 0.615, 0.43, 0.63], "method": "common"}
//	  },
//	  "images": {
//	    "untamed": ["https://example.com/cards/388.webp", "cards/354.webp"]
//	  }
//	}
//
// Themes is the path of the config file to update. Regions maps a color of a
// Spec (seed, secondary, tertiary or neutral) to a region: a theme.Region box
// and a theme.Method. Images maps a theme name to its images: URLs, or
// paths. The paths are relative to the sample file.
type sampleConfig struct {
	Themes  string                  `json:"themes"`
	Regions map[string]sampleRegion `json:"regions"`
	Images  map[string][]string     `json:"images"`
}

// sampleRegion is where and how sample reads one color.
type sampleRegion struct {
	Box    theme.Region `json:"box"`
	Method theme.Method `json:"method"`
}

// sampleFields are the Spec colors that a region can set, in output order.
var sampleFields = []string{"seed", "secondary", "tertiary", "neutral"}

// sample reads each theme's images, samples each region, and writes the
// colors into the themes config. The theme's Source becomes its first image,
// if that image is a URL.
func sample(path string, stdout io.Writer) error {
	var sc sampleConfig
	if err := decodeStrict(path, &sc); err != nil {
		return err
	}
	for k := range sc.Regions {
		if !slices.Contains(sampleFields, k) {
			return fmt.Errorf("%s: region %q is not one of %v", path, k, sampleFields)
		}
	}
	dir := filepath.Dir(path)
	themesPath := filepath.Join(dir, sc.Themes)
	var cfg config
	if err := decodeStrict(themesPath, &cfg); err != nil {
		return err
	}
	names := make([]string, 0, len(sc.Images))
	for name := range sc.Images {
		names = append(names, name)
	}
	slices.Sort(names)
	client := &http.Client{Timeout: 30 * time.Second}
	for _, name := range names {
		i := slices.IndexFunc(cfg.Themes, func(s theme.Spec) bool { return s.Name == name })
		if i < 0 {
			return fmt.Errorf("%s: theme %q is not in %s", path, name, themesPath)
		}
		srcs := sc.Images[name]
		imgs := make([]image.Image, 0, len(srcs))
		for _, src := range srcs {
			img, err := readImage(client, dir, src)
			if err != nil {
				return fmt.Errorf("theme %s: %w", name, err)
			}
			imgs = append(imgs, img)
		}
		spec := &cfg.Themes[i]
		var line strings.Builder
		line.WriteString(name)
		for _, field := range sampleFields {
			r, ok := sc.Regions[field]
			if !ok {
				continue
			}
			s, err := theme.Sample(imgs, r.Box, r.Method)
			if err != nil {
				return fmt.Errorf("theme %s: %s: %w", name, field, err)
			}
			*specField(spec, field) = s.Color
			fmt.Fprintf(&line, "  %s %s", field, swatch(s))
		}
		if len(srcs) > 0 && isURL(srcs[0]) {
			spec.Source = srcs[0]
		}
		_, _ = fmt.Fprintln(stdout, line.String())
	}
	if _, _, err := loadConfig(cfg); err != nil {
		return err
	}
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(themesPath, append(out, '\n'), stdout)
}

func specField(s *theme.Spec, field string) *string {
	switch field {
	case "secondary":
		return &s.Secondary
	case "tertiary":
		return &s.Tertiary
	case "neutral":
		return &s.Neutral
	default:
		return &s.Seed
	}
}

func isURL(s string) bool {
	return strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")
}

// readImage reads an image from a URL, or from a path relative to dir.
func readImage(client *http.Client, dir, src string) (image.Image, error) {
	var r io.ReadCloser
	if isURL(src) {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, src, nil)
		if err != nil {
			return nil, err
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			_ = resp.Body.Close()
			return nil, fmt.Errorf("%s: %s", src, resp.Status)
		}
		r = resp.Body
	} else {
		f, err := os.Open(filepath.Join(dir, filepath.Clean(src)))
		if err != nil {
			return nil, err
		}
		r = f
	}
	defer func() { _ = r.Close() }()
	img, _, err := image.Decode(r)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", src, err)
	}
	return img, nil
}
