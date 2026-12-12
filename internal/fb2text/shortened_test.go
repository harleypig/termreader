package fb2text

import (
	"strings"
	"testing"
)

// A name a message quotes is cut by the columns the terminal draws, never
// between a letter and its combining mark (#160). The same cases as the
// settings messages' cut, which this one is the home of.
//
// Goes red if the cut counts characters or bytes rather than columns, if
// it parts a mark from its letter, or if a text that fits is cut.
func TestShortenedByColumns(t *testing.T) {
	const mark = "́"
	for _, c := range []struct {
		name, text, want string
	}{
		{"empty", "", ""},
		{"fits", strings.Repeat("a", MaxQuoted), strings.Repeat("a", MaxQuoted)},
		{"one column over", strings.Repeat("a", MaxQuoted+1), strings.Repeat("a", MaxQuoted) + "…"},
		{"wide letters", strings.Repeat("中", MaxQuoted), strings.Repeat("中", MaxQuoted/2) + "…"},
		{"a wide letter across the bound", "a" + strings.Repeat("中", MaxQuoted), "a" + strings.Repeat("中", (MaxQuoted-1)/2) + "…"},
		{"combining marks", "x" + strings.Repeat("e"+mark, MaxQuoted), "x" + strings.Repeat("e"+mark, MaxQuoted-1) + "…"},
		{"marks that fit", strings.Repeat("e"+mark, MaxQuoted), strings.Repeat("e"+mark, MaxQuoted)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Shortened(c.text); got != c.want {
				t.Errorf("Shortened(%q)\n= %q\nwant %q", c.text, got, c.want)
			}
		})
	}
}
