package fb2text

import (
	"reflect"
	"strings"
	"testing"
)

// A subtitle centred and a poem's or a quotation's author set to the right
// (#222): the display's choice in the formatter, made from Line.Block.

// alignedBook has a subtitle and an author's line in each place #222 names.
func alignedBook() []Line {
	return []Line{
		{Kind: Title, Text: "Chapter"},
		{Block: SubtitleBlock, Text: "Right after the title"},
		{Text: "A paragraph."},
		{Block: SubtitleBlock, Text: "* * *"},
		{Text: "Another paragraph."},
		{Block: VerseBlock, Text: "A verse,"},
		{Block: VerseBlock, Text: "and another."},
		{Block: AuthorBlock, Text: "The Poet"},
		{Block: CiteBlock, Text: "A quotation."},
		{Block: AuthorBlock, Text: "First of two"},
		{Block: AuthorBlock, Text: "and second"},
		{Text: "After."},
	}
}

// Each row of a subtitle stands centred in the width, as a title's does,
// with the extra space at the right; each row of an author's line ends at
// the right edge. Every other row is as before, and the space between the
// paragraphs too.
//
// Goes red if a subtitle or an author keeps the paragraph's indent, if the
// centring is off by the spare cell, or if another kind of row moves.
func TestSubtitleCentredAuthorRight(t *testing.T) {
	for _, space := range []int{0, 1} {
		rows := layoutRows(t, alignedBook(), Layout{Width: 30, Space: space})
		var got []string
		for _, r := range rows {
			got = append(got, r.Text)
		}
		gap := []string{}
		if space == 1 {
			gap = []string{""}
		}
		want := []string{
			center("Chapter", 30),
			"    Right after the title     ",
		}
		// no space next to a subtitle, before an author, or after a poem's
		// author (#187, #209): only after the quotation's author
		want = append(want, "  A paragraph.",
			"            * * *             ",
			"  Another paragraph.", "  A verse,", "  and another.",
			"                      The Poet",
			"  A quotation.",
			"                  First of two",
			"                    and second")
		want = append(want, gap...)
		want = append(want, "  After.")
		if !reflect.DeepEqual(got, want) {
			t.Errorf("space %d: rows\n%q\nwant\n%q", space, got, want)
		}
	}
}

// A subtitle or an author longer than a row wraps as a title does, at the
// full width and never stretched, and then each of its rows is centred, or
// set to the right. Their Offset is where each row begins in the line, so a
// place in it is found as in any line.
func TestLongSubtitleAndAuthorWrap(t *testing.T) {
	lines := []Line{
		{Block: SubtitleBlock, Text: "A subtitle long enough to need three rows"},
		{Block: AuthorBlock, Text: "An author whose name is long"},
	}
	for _, justify := range []bool{false, true} {
		rows := layoutRows(t, lines, Layout{Width: 20, Justify: justify})
		var got []string
		for _, r := range rows {
			got = append(got, r.Text)
			if cellsOf(r.Text, TerminalCells) > 20 {
				t.Errorf("row %q is wider than 20", r.Text)
			}
		}
		want := []string{
			center("A subtitle long", 20),
			"enough to need three",
			center("rows", 20),
			"An author whose name",
			strings.Repeat(" ", 20-len("is long")) + "is long",
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("justify %v: rows\n%q\nwant\n%q", justify, got, want)
		}
		for _, r := range rows {
			text := []rune(lines[r.Line].Text)
			trimmed := strings.TrimSpace(r.Text)
			if !strings.HasPrefix(string(text[r.Offset:]), trimmed) {
				t.Errorf("row %q has offset %d, where the line goes on %q", r.Text, r.Offset, string(text[r.Offset:]))
			}
		}
	}
}

// A subtitle and an author in a box are centred and set to the right in
// the box's inner width, between its sides.
func TestSubtitleAndAuthorInABox(t *testing.T) {
	lines := []Line{
		{Block: SubtitleBlock, Text: "Sub", Box: InBox | BoxStart},
		{Block: AuthorBlock, Text: "Author", Box: InBox | BoxEnd},
	}
	rows := layoutRows(t, lines, Layout{Width: 30})
	// the inner width is 30 - 2*2 = 26
	if got, want := rows[1].Text, center("Sub", 26); got != want {
		t.Errorf("the subtitle in a box is %q, want %q", got, want)
	}
	if got, want := rows[2].Text, strings.Repeat(" ", 20)+"Author"; got != want {
		t.Errorf("the author in a box is %q, want %q", got, want)
	}
}

// The marks of a subtitle and of an author stay on their words: the cells
// that centre or shift a row lie in no mark.
func TestSubtitleAndAuthorMarks(t *testing.T) {
	lines := []Line{
		{Block: SubtitleBlock, Text: "a bold word", Marks: []Mark{{Span: Span{2, 6}, Kind: Bold}}},
		{Block: AuthorBlock, Text: "The Poet", Marks: []Mark{{Span: Span{4, 8}, Kind: Emphasised}}},
	}
	rows := layoutRows(t, lines, Layout{Width: 21})
	got := shownMarks(rows)
	want := []string{"0: bold|bold|", "1: emphasised|Poet|"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("marks %q, want %q", got, want)
	}
}

// The subtitle and the author of an FB2 book are drawn so from what the
// parser hands on.
func TestSubtitleAndAuthorOfAnFB2Book(t *testing.T) {
	_, parsed, err := ParseBook(goldenFB2(t, "english"), true)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := FormatRows(parsed, 40, false)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]string{}
	for _, r := range rows {
		switch strings.TrimSpace(r.Text) {
		case "* * *", "Quoted Person":
			found[strings.TrimSpace(r.Text)] = r.Text
		}
	}
	if got, want := found["* * *"], center("* * *", 40); got != want {
		t.Errorf("the subtitle is %q, want %q", got, want)
	}
	if got, want := found["Quoted Person"], strings.Repeat(" ", 40-13)+"Quoted Person"; got != want {
		t.Errorf("the quotation's author is %q, want %q", got, want)
	}
}
