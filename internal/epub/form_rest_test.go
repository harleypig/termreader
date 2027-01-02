package epub

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// The form of the rest of step 3 of #190: space in two units, lines kept
// as written, and blocks a book hides.

// kindForm returns the lines and the form of a test book.
func kindForm(t *testing.T, name string) ([]fb2text.Line, *fb2text.Styles) {
	t.Helper()
	return styledForm(t, testsupport.BuildKind(t, name).Data)
}

// lineLook returns the look of the line of lines whose text is text.
func lineLook(t *testing.T, lines []fb2text.Line, table *fb2text.Styles, text string) (fb2text.Style, fb2text.LineLook) {
	t.Helper()
	i := slices.IndexFunc(lines, func(l fb2text.Line) bool { return l.Text == text })
	if i < 0 {
		t.Fatalf("no line %q", text)
	}
	return table.Table[table.Lines[i].Style], table.Lines[i]
}

// Lengths of two units added: the em and the percent each kept.
//
// Falsifier: addLength letting the first unit stand (the em of a quotation
// inside a body margin in percent lost), or the percent lost the other way.
func TestAddLengthMixed(t *testing.T) {
	l := func(n float64, unit string) fb2text.Length { return fb2text.Length{Num: n, Unit: unit, Said: true} }
	for _, c := range []struct {
		name string
		a, b fb2text.Length
		want fb2text.Length
	}{
		{"percent, then em", l(5, "%"), l(2, "em"), fb2text.Length{Num: 2, Unit: "em", Said: true, Percent: 5}},
		{"em, then percent", l(2, "em"), l(5, "%"), fb2text.Length{Num: 2, Unit: "em", Said: true, Percent: 5}},
		{"px, then percent", l(16, "px"), l(5, "%"), fb2text.Length{Num: 1, Unit: "em", Said: true, Percent: 5}},
		{"mixed, then percent", fb2text.Length{Num: 2, Unit: "em", Said: true, Percent: 5}, l(5, "%"),
			fb2text.Length{Num: 2, Unit: "em", Said: true, Percent: 10}},
		{"same unit", l(1, "em"), l(2, "em"), l(3, "em")},
		{"a keyword stands first", l(0, "auto"), l(2, "em"), l(0, "auto")},
	} {
		if got := addLength(c.a, c.b); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
	if got := (fb2text.Length{Num: 2, Unit: "em", Said: true, Percent: 5}).String(); got != "calc(2em + 5%)" {
		t.Errorf("a mixed length is written %q", got)
	}

	lines, table := kindForm(t, "epub-layout-mixed")
	quote, _ := lineLook(t, lines, table, "Set in by its own em inside the body's percent.")
	for _, k := range []int{1, 3} {
		if m := quote.Margin[k]; m.Num != 2 || m.Unit != "em" || m.Percent != 5 {
			t.Errorf("the quotation's margin at side %d is %+v, want 2em and 5%%", k, m)
		}
	}
}

// A line kept as written carries where the book breaks it, at the space
// each break became; text not kept carries none, and the text is the same.
//
// Falsifier: breaks taken for text that does not keep its lines, a break
// at another byte than the space, or the text changed.
func TestFormKeptBreaks(t *testing.T) {
	lines, table := kindForm(t, "epub-layout-kept")
	for text, want := range map[string][]string{
		"Roses are red, violets are blue, the lines stay as written.": {"Roses are red,", " violets are blue,", " the lines stay as written."},
		"One Road Some Town":     {"One Road", " Some Town"},
		"Not kept, so one line.": nil,
	} {
		_, ll := lineLook(t, lines, table, text)
		var got []string
		from := 0
		for _, b := range ll.Breaks {
			if text[b] != ' ' {
				t.Errorf("%q: a break at byte %d, not a space", text, b)
			}
			got = append(got, text[from:b])
			from = b
		}
		if got != nil {
			got = append(got, text[from:])
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: broken as %q, want %q", text, got, want)
		}
	}
}

// Hidden blocks: display none on a block and around one, visibility hidden,
// and visible again inside; the text stays in the lines.
//
// Falsifier: a block left out not said so in its look, display none not
// passing inward, visibility visible not undoing hidden, or a hidden look
// marked unsure where nothing could show it.
func TestFormHidden(t *testing.T) {
	lines, table := kindForm(t, "epub-hidden")
	for text, hidden := range map[string]bool{
		"Shown first.": false, "Left out by display.": true, "Left out with its block.": true,
		"Invisible.": true, "Visible again inside.": false, "Shown last.": false,
	} {
		s, _ := lineLook(t, lines, table, text)
		if hiddenStyle(s) != hidden || s.Unsure {
			t.Errorf("%q: hidden %v unsure %v, want %v, false", text, hiddenStyle(s), s.Unsure, hidden)
		}
	}
}

// A hidden block a rule the form does not read could show is marked
// unsure, and said once under what was passed over.
//
// Falsifier: the @supports or the :has() selector not looked into, so the
// block is hidden for certain, or the notice missing.
func TestFormHiddenUnsure(t *testing.T) {
	lines, table := kindForm(t, "epub-hidden-unsure")
	for _, text := range []string{"Hidden, unless an @supports shows it.", "Hidden, unless a :has() selector shows it."} {
		if s, _ := lineLook(t, lines, table, text); !hiddenStyle(s) || !s.Unsure {
			t.Errorf("%q: hidden %v unsure %v, want both", text, hiddenStyle(s), s.Unsure)
		}
	}
	n := 0
	for _, p := range table.PassedOver {
		if strings.Contains(p.Why, "could show it") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("the unsure notice said %d times, want once: %v", n, table.PassedOver)
	}

	// the at-rule alone, without the :has() selector: only the block it
	// names is unsure
	data := styledBook(t, ".sr { display: none; } .x { display: none; } @supports (q: 1) { .sr { display: block } }",
		`<p class="sr">Maybe.</p><p class="x">Surely.</p>`)
	lines, table = styledForm(t, data)
	if s, _ := lineLook(t, lines, table, "Maybe."); !s.Unsure {
		t.Error("the block the @supports names is not unsure")
	}
	if s, _ := lineLook(t, lines, table, "Surely."); s.Unsure || !hiddenStyle(s) {
		t.Errorf("the block no rule shows: hidden %v unsure %v, want hidden for certain", hiddenStyle(s), s.Unsure)
	}
}

// A book made to cost with hidden blocks, at-rules not read and @supports
// nested deep reads in about the time of an ordinary book of as many
// paragraphs, within four times, and with little of the work of matching.
// No bound is a time alone, which would measure how busy the machine is:
// both books wait for that alike, and the work is a count.
//
// Falsifier: the nesting followed without a bound, or the rules of each
// at-rule matched against every element though any block could be shown
// (the work); the nest read again for every hidden block (the time).
func TestFormHiddenCraftedCost(t *testing.T) {
	crafted := testsupport.BuildKind(t, "epub-hidden-crafted").Data
	var plain strings.Builder
	for i := range testsupport.HiddenCraftedCount + 1 {
		plain.WriteString("<p class=\"h\">Paragraph " + strings.Repeat("x", i%7) + ".</p>\n")
	}
	ordinary := styledBook(t, ".h { font-style: italic; }", plain.String())
	read := func(data []byte) time.Duration {
		best := time.Duration(1 << 62)
		for range 3 {
			start := time.Now()
			if _, _, _, err := ParseStyles(bytes.NewReader(data), int64(len(data))); err != nil {
				t.Fatal(err)
			}
			best = min(best, time.Since(start))
		}
		return best
	}
	c, o := read(crafted), read(ordinary)
	t.Logf("crafted %v, ordinary %v", c, o)
	if c > 4*o+20*time.Millisecond {
		t.Errorf("the crafted book read in %v, an ordinary one in %v", c, o)
	}

	// the book takes at most half of this, and with the nesting followed
	// without a bound more than four times it
	old := maxFormWork
	maxFormWork = 1 << 16
	defer func() { maxFormWork = old }()
	_, table := styledForm(t, crafted)
	if strings.Contains(fmt.Sprint(table.PassedOver), "work of matching") {
		t.Errorf("the crafted book takes more work than %d: %v", maxFormWork, table.PassedOver)
	}
	if !slices.ContainsFunc(table.PassedOver, func(p fb2text.PassedOver) bool { return strings.Contains(p.Why, "could show it") }) {
		t.Error("the crafted book's hidden blocks are not said to be unsure")
	}
}
