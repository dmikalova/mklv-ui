package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dmikalova/mklv-ui/theme"
)

// output is one file that build writes: its path, relative to the config
// file, and the function that writes it.
type output struct {
	path  string
	write func(io.Writer) error
}

// faviconOutputs returns a favicon for each theme and mode, and the default
// favicon, if the config sets one.
func faviconOutputs(cfg config, themes []theme.Theme, dir string) ([]output, error) {
	f := cfg.Favicon
	if f == nil {
		return nil, nil
	}
	if f.Template == "" || f.Dir == "" || f.URL == "" {
		return nil, errors.New("favicon: set template, dir and url")
	}
	if !strings.HasSuffix(f.URL, "/") {
		return nil, fmt.Errorf("favicon: url %q must end with a slash", f.URL)
	}
	raw, err := os.ReadFile(filepath.Join(dir, filepath.Clean(f.Template)))
	if err != nil {
		return nil, fmt.Errorf("favicon: %w", err)
	}
	tmpl := string(raw)
	var out []output
	for _, t := range themes {
		write := func(w io.Writer) error { return theme.WriteFavicon(w, tmpl, t) }
		name := fmt.Sprintf("%s-%s.svg", t.Name, t.Mode)
		out = append(out, output{filepath.Join(f.Dir, name), write})
		if f.Default != "" && t.Name == cfg.Default && t.Mode == cfgModes(cfg)[0] {
			out = append(out, output{f.Default, write})
		}
	}
	return out, nil
}
