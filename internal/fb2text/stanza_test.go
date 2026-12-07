package fb2text

import (
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

// An empty row between the stanzas of a poem (#223): the parser says where
// a stanza begins, and the formatter puts the space between paragraphs
// before every stanza of a poem but its first.

// stanzaStarts returns the text of each line the parser says begins a
// stanza.
func stanzaStarts(lines []Line) []string {
	var out []string
	for _, l := range lines {
		if l.Stanza {
			out = append(out, l.Text)
		}
	}
	return out
}

// The first line of every stanza says so, the first stanza's included: its
// title where it has one, else its subtitle, else its first verse. No other
// line does, and a stanza without a line leaves nothing to the line after
// it. The text of every line is as before.
//
// Goes red if the parser marks no stanza, marks the second verse, or lets
// an empty stanza's mark fall on the author after it.
func TestParserSaysWhereAStanzaBegins(t *testing.T) {
	lines := parseBody(t, `<section><p>Before.</p><poem><title><p>Poem</p></title>`+
		`<stanza><v>One,</v><v>two.</v></stanza>`+
		`<stanza><title><p>Second</p></title><v>Three,</v></stanza>`+
		`<stanza><subtitle>Third</subtitle><v>Four.</v></stanza>`+
		`<stanza></stanza>`+
		`<text-author>Poet</text-author></poem><p>After.</p></section>`)
	if got, want := stanzaStarts(lines), []string{"One,", "Second", "Third"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the stanzas begin at %q, want %q", got, want)
	}
	checkParsed(t, lines, "{{section}}", "Before.", "{{title}}Poem", "One,", "two.", "{{title}}Second", "Three,",
		"Third", "Four.", "Poet", "After.")
}

// A stanza's mark fits in the padding of a line: Line stays 176 bytes.
// TestLineSizeWithoutForm pins the size as well; this names why here.
func TestStanzaKeepsTheLineSize(t *testing.T) {
	if got := unsafe.Sizeof(Line{}); got != 176 {
		t.Errorf("Line is %d bytes with Stanza, want 176", got)
	}
}

// The space goes before the first line of every stanza after a poem's
// first, before a stanza's title rather than between it and its verses,
// and nowhere else in a poem: not inside a stanza, not before the first
// stanza, not before or after the author. At Space 0 there is none.
//
// Goes red if the formatter reads no stanza, puts the space before the
// first stanza of a poem, or between a stanza's title and its verses.
func TestSpaceBetweenStanzas(t *testing.T) {
	lines := parseBody(t, `<section><p>Before.</p>`+
		`<poem><stanza><v>Alone,</v><v>one stanza.</v></stanza></poem>`+
		`<p>Between.</p>`+
		`<poem><title><p>Poem</p></title>`+
		`<stanza><v>One,</v><v>two.</v></stanza>`+
		`<stanza><title><p>Second</p></title><v>Three,</v></stanza>`+
		`<stanza><v>Four,</v><v>five.</v></stanza>`+
		`<text-author>Poet</text-author></poem><p>After.</p></section>`)
	for _, space := range []int{0, 1, 2} {
		got := frames(layoutRows(t, lines, Layout{Width: 30, Space: space}))
		gap := func() []string { return slicesRepeat("space", space) }
		var want []string
		want = append(want, "Before.", "Alone,", "one stanza.", "Between.", "Poem", "One,", "two.")
		want = append(want, gap()...)
		want = append(want, "Second", "Three,")
		want = append(want, gap()...)
		want = append(want, "Four,", "five.", "Poet", "After.")
		if !reflect.DeepEqual(got, want) {
			t.Errorf("space %d: rows\n%q\nwant\n%q", space, got, want)
		}
	}
}

// slicesRepeat returns n copies of s.
func slicesRepeat(s string, n int) []string {
	out := make([]string, 0, max(n, 0))
	for range n {
		out = append(out, s)
	}
	return out
}

// A poem in an epigraph and a poem in a box: the space between stanzas is
// there too, a FrameSpace row in a box with sides, and none where a box
// begins.
func TestSpaceBetweenStanzasInAnEpigraphAndABox(t *testing.T) {
	lines := parseBody(t, `<section><epigraph><poem><stanza><v>Epi one,</v></stanza><stanza><v>epi two.</v></stanza></poem></epigraph>`+
		`<p>Text.</p></section>`)
	got := frames(layoutRows(t, lines, Layout{Width: 30, Space: 1}))
	// the poem runs on into the paragraph after it, as a poem without an
	// author does (#209)
	if !reflect.DeepEqual(got, []string{"Epi one,", "space", "epi two.", "Text."}) {
		t.Errorf("a poem in an epigraph: rows %q", got)
	}

	boxed := []Line{
		{Text: "One,", Block: VerseBlock, Stanza: true, Box: InBox | BoxStart},
		{Text: "two.", Block: VerseBlock, Box: InBox},
		{Text: "Three.", Block: VerseBlock, Stanza: true, Box: InBox | BoxEnd},
	}
	rows := layoutRows(t, boxed, Layout{Width: 30, Space: 1})
	var kinds []string
	for _, r := range rows {
		kinds = append(kinds, map[Frame]string{FrameTop: "top", FrameText: strings.TrimSpace(r.Text), FrameSpace: "framespace", FrameBottom: "bottom"}[r.Frame])
	}
	if want := []string{"top", "One,", "two.", "framespace", "Three.", "bottom"}; !reflect.DeepEqual(kinds, want) {
		t.Errorf("a poem in a box: rows %q, want %q", kinds, want)
	}
}

// A row of space before a stanza carries the place of the row below it, as
// every row of space does: RowOf finds the stanza's first verse on its row
// of text, never on the space.
func TestStanzaSpaceKeepsThePlaces(t *testing.T) {
	lines := []Line{
		{Text: "One,", Block: VerseBlock, Stanza: true},
		{Text: "two.", Block: VerseBlock},
		{Text: "Three.", Block: VerseBlock, Stanza: true},
	}
	rows := layoutRows(t, lines, Layout{Width: 30, Space: 1})
	if rows[2].Frame != Space || rows[2].Line != 2 || rows[2].Offset != 0 {
		t.Fatalf("the row before the second stanza is %+v, want a Space row with the place of line 2", rows[2])
	}
	if got := RowOf(rows, 2, 0); got != 3 || rows[got].Text != "  Three." {
		t.Errorf("RowOf the second stanza is row %d %q, want row 3", got, rows[got].Text)
	}
}
