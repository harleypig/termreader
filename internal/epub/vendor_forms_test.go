package epub

import (
	"testing"

	"github.com/harleypig/termreader/internal/fb2text"
)

// A property in a vendor's form is the plain one where the form reads that,
// and is carried under its own name where it does not (#292).
//
// Falsifier: the prefix not taken off (the look says nothing, and the
// property is in Other), taken off a property the form only carries, or a
// value of white-space in an old form standing over the plain one.
func TestVendorForms(t *testing.T) {
	for _, c := range []struct {
		name, css string
		check     func(fb2text.Style) bool
	}{
		{"text-decoration", "-webkit-text-decoration: underline", func(s fb2text.Style) bool { return s.Lines == "underline" && s.Other == "" }},
		{"text-transform", "-epub-text-transform: uppercase", func(s fb2text.Style) bool { return s.Transform == "uppercase" }},
		{"a value that cannot be read", "text-decoration: underline; -moz-text-decoration: wavy", func(s fb2text.Style) bool { return s.Lines == "underline" && s.Other == "" }},
		{"the later one wins", "-moz-font-style: italic; font-style: normal", func(s fb2text.Style) bool { return s.Slant == "upright" }},
		{"hyphens", "-webkit-hyphens: none", func(s fb2text.Style) bool { return s.Other == "-webkit-hyphens: none" }},
		{"a side CSS has no plain name for", "-webkit-margin-before: 1em", func(s fb2text.Style) bool { return s.Other == "-webkit-margin-before: 1em" }},
		{"pre-wrap", "white-space: pre-wrap; white-space: -moz-pre-wrap; white-space: -pre-wrap; white-space: -o-pre-wrap", func(s fb2text.Style) bool { return s.WhiteSpace == "pre-wrap" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			looks := blockLooks(t, "p { "+c.css+" }", "<p>X.</p>")
			if s := lookOf(t, looks, "X."); !c.check(s) {
				t.Errorf("%q", s.Describe())
			}
		})
	}
}
