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

// TestAutosave pins the parts of the autosave script that the sites rely on.
func TestAutosave(t *testing.T) {
	js := read(t, assets.Autosave)
	for _, want := range []string{
		`globalThis.mklvAutosave`,
		`"mk-autosave:"`,
		`r.status === 401`,
		`"signin"`,
		`mk-autosave:queue`, `PREFIX + "queue:"`,
		`[data-signin]`,
		`keepalive`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("autosave.js has no %s", want)
		}
	}
}

// TestPeek pins the parts of the peek script that the peek package and the
// sites rely on.
func TestPeek(t *testing.T) {
	js := read(t, assets.Peek)

	for _, want := range []string{
		`"[data-mk-peek]"`,
		`dataset.mkPeekImg`,
		`dataset.mkPeekTouch || "press"`,
		`"[data-mk-peek-open]"`,
		`"[data-mk-peek-group]"`,
		`dataset.mkPeekGroup !== "document"`,
		`HTMLTemplateElement`,
		`credentials: "omit"`,
		`getElementById("mk-header")`,
		`"--mk-peek-top"`,
		`"mklv:open"`,
		`globalThis.mklvPeek`,
		`ArrowLeft: -1, ArrowRight: 1`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("peek.js has no %s", want)
		}
	}

	css := read(t, assets.PeekCSS)
	for _, want := range []string{".mk-card {", ".mk-peek {", ".mk-peek-dialog[open] {", "var(--mk-peek-top"} {
		if !strings.Contains(css, want) {
			t.Errorf("peek.css has no %s", want)
		}
	}
}

// TestViews pins the parts of the page view script that the counter of the
// login service relies on (login ADR 0002).
func TestViews(t *testing.T) {
	js := read(t, assets.Views)

	for _, want := range []string{
		`document.currentScript?.dataset.url`,
		`navigator.webdriver`,
		`credentials: "include"`,
		`"Content-Type": "text/plain"`,
		`JSON.stringify({ path })`,
		`location.pathname`,
		`history.pushState = function`,
		`dataset.notFound`,
		`JSON.stringify({ path, notFound })`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("views.js has no %s", want)
		}
	}

	for _, banned := range []string{"document.cookie", "localStorage", "sessionStorage", "location.search"} {
		if strings.Contains(js, banned) {
			t.Errorf("views.js must not use %s", banned)
		}
	}
}

// TestToast pins the toast API that the sites call.
func TestToast(t *testing.T) {
	js := read(t, assets.UI)
	css := read(t, assets.UICSS)

	for _, want := range []string{
		`globalThis.mklvUI = { open, close, keys, toast, removeButton }`,
		`kind === "error" ? "alert" : "status"`,
		`kind === "error" ? 0 : 5000`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("ui.js has no %s", want)
		}
	}

	for _, want := range []string{`.mk-toasts {`, `.mk-toast[data-kind="error"]`} {
		if !strings.Contains(css, want) {
			t.Errorf("ui.css has no %s", want)
		}
	}
}

// TestLockAtStart pins the sync of the scroll lock at the start, so a dialog
// beside the page that is open in the HTML gets the scrim and the lock.
func TestLockAtStart(t *testing.T) {
	js := read(t, assets.UI)

	if want := "syncTheme();\n  syncColor();\n  syncLock();\n"; !strings.Contains(js, want) {
		t.Errorf("ui.js does not sync the lock at the start: no %q", want)
	}
}

// TestControls pins the select, the file button and the corner close button
// that the sites use, and that the embedded files are served.
func TestControls(t *testing.T) {
	css := read(t, assets.UICSS)

	for _, want := range []string{
		`.mk-select.mk-select {`,
		`.mk-select.mk-select.mk-block {`,
		`padding-inline-end: 2.25rem;`,
		`background-origin: border-box;`,
		`.mk-select.mk-select:disabled {`,
		`.mk-select.mk-select:focus-visible {`,
		`:where(input[type="file"])::file-selector-button {`,
		`.mk-file {`,
		`.mk-select.mk-select:dir(rtl) {`,
		`@media (forced-colors: active) {`,
		`appearance: auto;`,
		`env(safe-area-inset-top)`,
		`-webkit-backdrop-filter: blur(4px);`,
		`.mk-choice {`,
		`.mk-section > h2 {`,
		`.mk-group-title {`,
		`.mk-group > :not(legend) {`,
		`.mk-nested {`,
		`.mk-switch:has(input:not(:checked)) + .mk-nested.mk-depends {`,
		`inset-inline-start: calc(100% - 1.2rem);`,
		`.mk-choice input:focus-visible {`,
		`.mk-close.mk-corner {`,
		`.mk-close.mk-corner:focus-visible {`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("ui.css has no %s", want)
		}
	}
}
