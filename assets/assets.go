// Package assets holds the browser files of mklv-ui: the scripts and the
// style sheet that the Go packages need on the page.
//
// A site mounts FS under Prefix next to its own static files:
//
//	var Files = static.New(siteFS, static.Mount(assets.Prefix, assets.FS))
//
// Then Files.Asset(assets.TZ) is the URL of the tz cookie script.
package assets

import "embed"

// Prefix is the name prefix of the files in a site's static tree. With the
// default base path, the files are under /static/mklv-ui/.
const Prefix = "mklv-ui/"

// The names of the files, with Prefix.
const (
	// TZ writes the tz cookie that the localday package reads.
	TZ = Prefix + "js/tz.js"
	// Gate writes the cookie that the gate package asks for.
	Gate = Prefix + "js/gate.js"
	// Feedback posts the feedback form to the feedback package.
	Feedback = Prefix + "js/feedback.js"
	// Account fills the account slot from a shared sign-in service
	// (layout.Account).
	Account = Prefix + "js/account.js"
	// Autosave is globalThis.mklvAutosave: the save as the reader types, with
	// a local draft and a sign-in prompt when the session ended. It loads
	// with Account.
	Autosave = Prefix + "js/autosave.js"
	// AccountCache shows the last known account state before the first
	// paint. The header has it inline (layout.Account).
	AccountCache = Prefix + "js/account-cache.js"
	// Views posts each page view to the counter of a shared sign-in
	// service (layout.Account.Views).
	Views = Prefix + "js/views.js"
	// UI runs the page frame of the layout package: the menu, the dialogs,
	// the theme dialog and the keys.
	UI = Prefix + "js/ui.js"
	// UICSS styles the page frame of the layout package.
	UICSS = Prefix + "css/ui.css"
	// Calendar runs the month buttons and the day status of a calendar.
	Calendar = Prefix + "js/calendar.js"
	// Peek shows the card view of the peek package: the hover peek and the
	// dialog of a trigger with data-mk-peek.
	Peek = Prefix + "js/peek.js"
	// PeekCSS styles the card view, the hover peek and the dialog.
	PeekCSS = Prefix + "css/peek.css"
	// LegalCSS styles the pages of the legal package. The pages link it.
	LegalCSS = Prefix + "css/legal.css"
	// Datastar is the Datastar module, v1.0.5, that every site shares. Its
	// license is in the NOTICE file.
	Datastar = Prefix + "js/datastar.min.js"
)

// FS holds the files. The names have no Prefix, such as "js/tz.js".
//
//go:embed js css img
var FS embed.FS
