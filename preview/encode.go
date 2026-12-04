package preview

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // Decode reads PNG files.
	"io"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/image/webp"

	"github.com/dmikalova/mklv-ui/theme"
)

// PaletteOf returns the palette of a theme from its role colors: the
// surface containers for the background, the primary container for the glow,
// primary for the title and the on-surface roles for the text. Use a dark
// theme: a link preview shows on a light and on a dark chat.
func PaletteOf(colors map[theme.Role]string) (Palette, error) {
	var errs []error

	get := func(r theme.Role) color.RGBA {
		c, err := parseHex(colors[r])
		errs = append(errs, err)

		return c
	}

	glowColor := get(theme.PrimaryContainer)
	glowColor.A = 0x70

	p := Palette{
		Top:    get(theme.SurfaceContainer),
		Bottom: get(theme.SurfaceContainerLowest),
		Glow:   glowColor,
		Title:  get(theme.Primary),
		Text:   get(theme.OnSurface),
		Muted:  get(theme.OnSurfaceVariant),
	}

	if err := errors.Join(errs...); err != nil {
		return Palette{}, fmt.Errorf("preview: %w", err)
	}

	return p, nil
}

// parseHex reads a #rrggbb color.
func parseHex(s string) (color.RGBA, error) {
	h, ok := strings.CutPrefix(s, "#")
	if !ok || len(h) != 6 {
		return color.RGBA{}, fmt.Errorf("not a #rrggbb color: %q", s)
	}

	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return color.RGBA{}, fmt.Errorf("not a #rrggbb color: %q", s)
	}

	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}, nil
}

// The JPEG qualities that JPEG tries, best first.
var qualities = []int{84, 78, 72, 66, 60, 54}

// ErrTooLarge tells that an image is over the byte limit even at the
// lowest quality.
var ErrTooLarge = errors.New("preview: the image is over the byte limit")

// JPEG encodes img at the best quality that keeps it at most limit bytes.
// It returns ErrTooLarge with the smallest result if no quality is small
// enough.
func JPEG(img image.Image, limit int) ([]byte, error) {
	var buf bytes.Buffer

	for _, q := range qualities {
		buf.Reset()

		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: q}); err != nil {
			return nil, err
		}

		if buf.Len() <= limit {
			return buf.Bytes(), nil
		}
	}

	return buf.Bytes(), ErrTooLarge
}

// maxSource is the largest source image that Fetch reads.
const maxSource = 8 << 20

// Decode reads a WebP, PNG or JPEG image.
func Decode(b []byte) (image.Image, error) {
	if len(b) > 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP" {
		return webp.Decode(bytes.NewReader(b))
	}

	img, _, err := image.Decode(bytes.NewReader(b))

	return img, err
}

// Fetch gets and decodes the image at url. A status other than 200 is an
// error, so an image with missing art never shows.
func Fetch(ctx context.Context, client *http.Client, url string) (image.Image, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("preview: get %s: %s", url, resp.Status)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, maxSource))
	if err != nil {
		return nil, err
	}

	img, err := Decode(b)
	if err != nil {
		return nil, fmt.Errorf("preview: decode %s: %w", url, err)
	}

	return img, nil
}
