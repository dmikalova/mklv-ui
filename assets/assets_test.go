package assets_test

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/assets"
)

func read(t *testing.T, name string) string {
	t.Helper()

	b, err := fs.ReadFile(assets.FS, strings.TrimPrefix(name, assets.Prefix))
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

// TestTZ pins the parts of the tz cookie that the localday package and the
// sites rely on.
func TestTZ(t *testing.T) {
	js := read(t, assets.TZ)

	for _, want := range []string{
		`dataset.domain`,
		`dataset.cookie || "tz"`,
		`maxLen = 64`,
		`"; Path=/; Max-Age=31536000; SameSite=Lax"`,
		`"; Domain=" + domain`,
		`"; Secure"`,
		`globalThis.mklvTZ`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("tz.js has no %s", want)
		}
	}
}
