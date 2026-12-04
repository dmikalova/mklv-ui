package preview_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dmikalova/mklv-ui/preview"
	"github.com/dmikalova/mklv-ui/theme"
)

// cardImage is a stand-in card: a colored box with a lighter frame.
func cardImage(c color.RGBA) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 70, 98))
	for y := range 98 {
		for x := range 70 {
			v := c
			if x < 5 || y < 5 || x > 64 || y > 92 {
				v = color.RGBA{0xdd, 0xdd, 0xdd, 0xff}
			}

			img.SetRGBA(x, y, v)
		}
	}

	return img
}

func spec() preview.Spec {
	return preview.Spec{
		Title:    "Chains",
		Subtitle: "Sort 16 cards into 4 groups, daily",
		Footer:   "chains.example.com",
		Cards: []image.Image{
			cardImage(color.RGBA{0xc0, 0x30, 0x30, 0xff}),
			cardImage(color.RGBA{0x30, 0x90, 0x30, 0xff}),
			cardImage(color.RGBA{0x30, 0x30, 0xc0, 0xff}),
		},
		Tiles: []preview.Tile{
			{Text: "A", Fill: color.RGBA{0xf9, 0xdf, 0x6d, 0xff}, Ink: color.RGBA{A: 0xff}},
		},
		Palette: preview.Palette{
			Top:    color.RGBA{0x26, 0x1b, 0x2d, 0xff},
			Bottom: color.RGBA{0x14, 0x0a, 0x1a, 0xff},
			Glow:   color.RGBA{0x7a, 0x4a, 0x10, 0x70},
			Title:  color.RGBA{0xff, 0xc8, 0x80, 0xff},
			Text:   color.RGBA{0xef, 0xdc, 0xf5, 0xff},
			Muted:  color.RGBA{0xd5, 0xbf, 0xde, 0xff},
		},
	}
}

func encode(t *testing.T, s preview.Spec, size preview.Size) []byte {
	t.Helper()

	img, err := preview.Render(s, size)
	if err != nil {
		t.Fatal(err)
	}

	if got := img.Bounds().Size(); got != image.Pt(size.W, size.H) {
		t.Fatalf("size %v, want %v", got, size)
	}

	b, err := preview.JPEG(img, 150<<10)
	if err != nil {
		t.Fatal(err)
	}

	return b
}

// TestRenderIsDeterministic checks that one spec always gives the same
// bytes, so a versioned URL can be cached for good.
func TestRenderIsDeterministic(t *testing.T) {
	for _, size := range []preview.Size{preview.OG, preview.Square} {
		a, b := encode(t, spec(), size), encode(t, spec(), size)
		if !bytes.Equal(a, b) {
			t.Errorf("%v: two renders differ", size)
		}
	}
}

// TestRenderDrawsCardsAndText checks the layouts: the cards at the right of
// a wide image and at the top of a square one, and the title in its color.
func TestRenderDrawsCardsAndText(t *testing.T) {
	s := spec()

	wide, err := preview.Render(s, preview.OG)
	if err != nil {
		t.Fatal(err)
	}

	if !near(wide.RGBAAt(912, 330), color.RGBA{0x30, 0x90, 0x30, 0xff}) {
		t.Errorf("wide: no middle card at the right, got %v", wide.RGBAAt(912, 330))
	}

	if !hasColor(wide, image.Rect(60, 100, 560, 450), s.Palette.Title) {
		t.Error("wide: no title at the left")
	}

	square, err := preview.Render(s, preview.Square)
	if err != nil {
		t.Fatal(err)
	}

	if !near(square.RGBAAt(300, 246), color.RGBA{0x30, 0x90, 0x30, 0xff}) {
		t.Errorf("square: no middle card at the top, got %v", square.RGBAAt(300, 246))
	}

	if !hasColor(square, image.Rect(0, 470, 600, 600), s.Palette.Title) {
		t.Error("square: no title at the bottom")
	}
}

// TestRenderWithoutCards checks that a spec with text only draws.
func TestRenderWithoutCards(t *testing.T) {
	s := spec()
	s.Cards = nil
	s.Subtitle = "A very long subtitle that has to wrap over more than three lines " +
		"of text in the column at the left, so it ends with an ellipsis at the end."

	encode(t, s, preview.OG)
	encode(t, s, preview.Square)
}

func near(a, b color.RGBA) bool {
	d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }

	return d(a.R, b.R) < 24 && d(a.G, b.G) < 24 && d(a.B, b.B) < 24
}

func hasColor(img *image.RGBA, r image.Rectangle, c color.RGBA) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if near(img.RGBAAt(x, y), c) {
				return true
			}
		}
	}

	return false
}

// TestJPEGLimit checks that JPEG lowers the quality to fit the limit, and
// fails if no quality fits.
func TestJPEGLimit(t *testing.T) {
	img, err := preview.Render(spec(), preview.OG)
	if err != nil {
		t.Fatal(err)
	}

	big, err := preview.JPEG(img, 1<<20)
	if err != nil {
		t.Fatal(err)
	}

	small, err := preview.JPEG(img, len(big)-1)
	if err != nil || len(small) >= len(big) {
		t.Errorf("JPEG under %d bytes: %d bytes, %v", len(big)-1, len(small), err)
	}

	if _, err := preview.JPEG(img, 100); !errors.Is(err, preview.ErrTooLarge) {
		t.Errorf("JPEG under 100 bytes: %v, want ErrTooLarge", err)
	}
}

// TestPaletteOf checks the roles of a palette and the error of a bad color.
func TestPaletteOf(t *testing.T) {
	colors := map[theme.Role]string{}
	for _, r := range theme.Roles {
		colors[r] = "#102030"
	}

	colors[theme.Primary] = "#ffc880"

	p, err := preview.PaletteOf(colors)
	if err != nil {
		t.Fatal(err)
	}

	if p.Title != (color.RGBA{0xff, 0xc8, 0x80, 0xff}) || p.Glow.A == 0xff {
		t.Errorf("palette %+v", p)
	}

	delete(colors, theme.OnSurface)

	if _, err := preview.PaletteOf(colors); err == nil {
		t.Error("PaletteOf without on-surface: no error")
	}
}

// TestFetch checks that Fetch decodes an image and fails on a missing one,
// so an image never shows missing art.
func TestFetch(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, cardImage(color.RGBA{0xff, 0, 0, 0xff})); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/card.png" {
			http.NotFound(w, r)

			return
		}

		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()

	img, err := preview.Fetch(context.Background(), srv.Client(), srv.URL+"/card.png")
	if err != nil || img.Bounds().Dx() != 70 {
		t.Errorf("Fetch: %v", err)
	}

	if _, err := preview.Fetch(
		context.Background(),
		srv.Client(),
		srv.URL+"/none.png",
	); err == nil {
		t.Error("Fetch of a missing image: no error")
	}
}

// TestArt checks that an Art draws in place of the fan, with the parts of
// the canvas, at the right of a wide image.
func TestArt(t *testing.T) {
	s := spec()
	s.Art = func(c *preview.Canvas, box image.Rectangle) {
		cells := c.Grid(s.Cards, box, 3, 5.0/7)
		if len(cells) != 3 || !cells[0].In(box) {
			t.Errorf("cells %v not in %v", cells, box)
		}

		c.Box(
			image.Rect(box.Min.X, box.Max.Y-40, box.Min.X+40, box.Max.Y),
			8,
			color.RGBA{0xff, 0, 0, 0xff},
			0,
		)
		c.Label("Power", float64(box.Min.X), 40, 0, float64(box.Min.X)+100, 80,
			preview.TextStyle{Size: 20, Ink: color.RGBA{A: 0xff}}, s.Palette.Title)
		c.Arrow(float64(box.Min.X), 300, float64(box.Min.X)+100, 300, 5, s.Palette.Text)
		c.TextIn("A long text that wraps", image.Rect(box.Min.X, 400, box.Min.X+120, 460), 2,
			preview.TextStyle{Size: 30, Ink: s.Palette.Text})
	}

	img, err := preview.Render(s, preview.OG)
	if err != nil {
		t.Fatal(err)
	}

	if !hasColor(img, image.Rect(620, 540, 680, 600), color.RGBA{0xff, 0, 0, 0xff}) {
		t.Error("no box at the bottom left of the art box")
	}
}

// TestLayerAndSplit checks that a layer has a clear background and the art,
// and that Split gives a JPEG and a PNG mask of the same size.
func TestLayerAndSplit(t *testing.T) {
	layer, err := preview.RenderLayer(spec(), preview.Square)
	if err != nil {
		t.Fatal(err)
	}

	if a := layer.RGBAAt(2, 2).A; a != 0 {
		t.Errorf("corner alpha %d, want a clear background", a)
	}

	if a := layer.RGBAAt(300, 246).A; a != 0xff {
		t.Errorf("middle card alpha %d, want opaque", a)
	}

	jpg, mask, err := preview.Split(layer, 100<<10)
	if err != nil {
		t.Fatal(err)
	}

	m, err := png.Decode(bytes.NewReader(mask))
	if err != nil {
		t.Fatal(err)
	}

	if m.Bounds() != layer.Bounds() || len(jpg) < 1000 {
		t.Errorf("mask %v, jpg %d bytes", m.Bounds(), len(jpg))
	}

	if _, _, _, a := m.At(300, 246).RGBA(); a != 0xffff {
		t.Errorf("mask alpha %d at the middle card", a)
	}
}

// TestCache checks that a Cache keeps an image, drops the oldest past its
// size, and does not keep a fallback.
func TestCache(t *testing.T) {
	c := preview.NewCache(2)
	draws := 0
	draw := func(keep bool) func() ([]byte, bool, error) {
		return func() ([]byte, bool, error) {
			draws++

			return []byte("x"), keep, nil
		}
	}

	for _, k := range []string{"a", "a", "b", "c", "a"} {
		if _, _, err := c.Get(k, draw(true)); err != nil {
			t.Fatal(err)
		}
	}

	if draws != 4 {
		t.Errorf("%d draws, want 4: a once, b, c, then a again after it was dropped", draws)
	}

	_, keep, _ := c.Get("f", draw(false))
	_, _, _ = c.Get("f", draw(false))

	if keep || draws != 6 {
		t.Errorf("a fallback was kept: keep %v, %d draws", keep, draws)
	}
}
