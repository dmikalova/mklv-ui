// Package diffview shows a change of a text as two panes side by side: the
// old text with the removed words marked, and the new text with the added
// words marked. The panes stack on a narrow screen. Load assets.UICSS.
//
//	@diffview.Panes(diffview.Side{Title: "Archon Arcana now"},
//		diffview.Side{Title: "Review"}, parts)
package diffview

import (
	"strings"

	"github.com/a-h/templ"
)

// Op is the operation of a Part.
type Op string

// The operations of a Part.
const (
	Same   Op = "="
	Delete Op = "-"
	Insert Op = "+"
)

// Part is a run of text that both sides have, or that one side has.
type Part struct {
	Op   Op
	Text string
}

// Side is one pane. Hide leaves it out, such as the old pane of a new text.
type Side struct {
	Title string
	Hide  bool
	// Action is an optional control in the head of the pane, such as a
	// button that picks this side.
	Action templ.Component
}

// Has reports whether parts have a part of the op.
func Has(parts []Part, op Op) bool {
	for _, p := range parts {
		if p.Op == op {
			return true
		}
	}

	return false
}

// Changed reports whether parts have a change other than spaces and line
// breaks.
func Changed(parts []Part) bool {
	for _, p := range parts {
		if p.Op != Same && strings.TrimSpace(p.Text) != "" {
			return true
		}
	}

	return false
}

// paneClass is the class of a pane. A pane is marked as old or new only
// when it shows a change, so a lone unchanged text is plain.
func paneClass(parts []Part, op Op, other Side) string {
	if !other.Hide || Has(parts, op) {
		if op == Delete {
			return "mk-diff-pane mk-diff-del"
		}

		return "mk-diff-pane mk-diff-ins"
	}

	return "mk-diff-pane"
}
