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
		`dataset.day`,
		`day && result.changed && day !== localDay()`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("tz.js has no %s", want)
		}
	}
}

// TestFeedback pins the parts of the feedback script that the feedback
// package and the sites rely on.
func TestFeedback(t *testing.T) {
	js := read(t, assets.Feedback)

	for _, want := range []string{
		`form.id !== "feedback-form"`,
		`getElementById("feedback-text")`,
		`getElementById("feedback-status")`,
		`endpoint || "/api/feedback"`,
		`page: location.href`,
		`[name=website]`,
		`JSON.parse(raw).error`,
		`"mklv:feedback-sent"`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("feedback.js has no %s", want)
		}
	}
}
