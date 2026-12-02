package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cfg := `{
  "mode": "dark",
  "default": "a",
  "variant": "fidelity",
  "cookie": {"name": "t", "domain": "example.com"},
  "themes": [
    {"name": "a", "label": "A", "seed": "#f5a623"},
    {"name": "b", "label": "B", "seed": "#1f7f58", "variant": "tonal-spot"}
  ],
  "out": {"css": "out/t.css", "script": "out/t.js", "tailwind": "out/tw.css", "preview": "out/p.html"}
}`
	path := filepath.Join(dir, "themes.json")
	if err := os.WriteFile(path, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"build", path}, &out); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"t.css", "t.js", "tw.css", "p.html"} {
		b, err := os.ReadFile(filepath.Join(dir, "out", f))
		if err != nil {
			t.Fatal(err)
		}
		if len(b) == 0 {
			t.Errorf("%s is empty", f)
		}
	}
	if !bytes.Contains(out.Bytes(), []byte("wrote")) {
		t.Errorf("output = %q", out.String())
	}
}

func TestBuildEmoji(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	base := `{
  "mode": "dark",
  "default": "a",
  "cookie": {"name": "t", "domain": "example.com"},
  "themes": [{"name": "a", "label": "A", "seed": "#f5a623"}],
  %s
  "out": {"css": "t.css"}
}`
	for _, tc := range []struct {
		name, emoji string
		faces       bool
	}{
		{"off", "", false},
		{"on", `"emoji": {"url": "https://example.com/fonts/v50/"},`, true},
	} {
		path := filepath.Join(dir, tc.name+".json")
		cfg := []byte(strings.Replace(base, "%s", tc.emoji, 1))
		if err := os.WriteFile(path, cfg, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := run([]string{"build", path}, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
		css, err := os.ReadFile(filepath.Join(dir, "t.css"))
		if err != nil {
			t.Fatal(err)
		}
		if got := bytes.Contains(css, []byte("@font-face")); got != tc.faces {
			t.Errorf("%s: CSS has @font-face rules = %v, want %v", tc.name, got, tc.faces)
		}
		if !bytes.Contains(css, []byte("--primary:")) {
			t.Errorf("%s: CSS has no theme rules", tc.name)
		}
	}
	path := filepath.Join(dir, "bad.json")
	bad := []byte(strings.Replace(base, "%s", `"emoji": {"url": ""},`, 1))
	if err := os.WriteFile(path, bad, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"build", path}, &bytes.Buffer{}); err == nil {
		t.Error("build accepted an empty emoji URL")
	}
}

func TestBuildRejectsUnknownFields(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "themes.json")
	if err := os.WriteFile(path, []byte(`{"mode": "dark", "colour": "x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"build", path}, &bytes.Buffer{}); err == nil {
		t.Error("build accepted an unknown field")
	}
}

func TestSeeds(t *testing.T) {
	t.Parallel()
	img := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	for x := range 10 {
		for y := range 10 {
			img.Set(x, y, color.NRGBA{0xd4, 0x69, 0x32, 0xff})
		}
	}
	path := filepath.Join(t.TempDir(), "icon.png")
	f, err := os.Create(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"seeds", path}, &out); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out.Bytes(), []byte(`seed "#d46932"`)) {
		t.Errorf("output = %q", out.String())
	}
}

func TestUsage(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{nil, {"build"}, {"paint", "x"}} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Errorf("run(%q) accepted bad arguments", args)
		}
	}
}
