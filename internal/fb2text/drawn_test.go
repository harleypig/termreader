package fb2text

import (
	"reflect"
	"strings"
	"testing"
)

// What the reader draws before an item of a list for each list style a
// terminal can show, and its own marker for the rest. Goes red if a style
// is drawn otherwise, or a number a style cannot write is not decimal.
func TestItemMarker(t *testing.T) {
	tests := []struct {
		kind   ListKind
		number int32
		style  string
		want   string
	}{
		{NotItem, 3, "decimal", ""},
		{Unordered, 3, "", "- "},
		{Ordered, 3, "", "3. "},
		{Ordered, -2, "", "-2. "},
		{Unordered, 3, "none", ""},
		{Ordered, 3, "none", ""},
		{Ordered, 3, "disc", "• "},
		{Unordered, 3, "circle", "◦ "},
		{Unordered, 3, "square", "▪ "},
		{Unordered, 3, "decimal", "3. "},
		{Ordered, 3, "decimal-leading-zero", "03. "},
		{Ordered, 12, "decimal-leading-zero", "12. "},
		{Ordered, -3, "decimal-leading-zero", "-03. "},
		{Ordered, 4, "lower-roman", "iv. "},
		{Ordered, 1994, "upper-roman", "MCMXCIV. "},
		{Ordered, 0, "upper-roman", "0. "},
		{Ordered, 4000, "lower-roman", "4000. "},
		{Ordered, 3, "lower-alpha", "c. "},
		{Ordered, 26, "lower-latin", "z. "},
		{Ordered, 27, "upper-alpha", "AA. "},
		{Ordered, 28, "upper-latin", "AB. "},
		{Ordered, 0, "lower-alpha", "0. "},
		{Ordered, 3, "lower-greek", "γ. "},
		{Ordered, 25, "lower-greek", "αα. "},
		{Ordered, 3, "hiragana", "3. "},
		{Unordered, 3, "hiragana", "- "},
	}
	for _, tt := range tests {
		if got := ItemMarker(tt.kind, tt.number, tt.style); got != tt.want {
			t.Errorf("ItemMarker(%v, %d, %q) = %q, want %q", tt.kind, tt.number, tt.style, got, tt.want)
		}
	}
}

// drawnLines are a list's items, a row of a table and a quotation, as the
// EPUB parser hands them on since #190: the text without what is drawn.
func drawnLines() []Line {
	return []Line{
		{Kind: Paragraph, Text: "Third step of it", Begins: Ordered, Number: 3, Block: ListBlock},
		{Kind: Paragraph, Text: "Apples", Begins: Unordered, Number: 1, Block: ListBlock},
		{Kind: Paragraph, Text: "a b", Marks: []Mark{{Span: Span{Start: 2, End: 3}, Kind: Cell}}},
		{Kind: Paragraph, Text: "He said hi now.", Marks: []Mark{{Span: Span{Start: 8, End: 10}, Kind: Quoted}, {Span: Span{Start: 0, End: 2}, Kind: Bold}}},
	}
}

// FormatLayout draws a list's marker, the bar between two cells and the
// quotation marks of a quotation in the rows, each character of them under
// a RowMark of the kind Drawn, while every row keeps the place of the
// book's own text and the book's marks stay on its own characters; a list
// style the caller gives is drawn in place of the reader's own marker.
// Goes red if any of them is not drawn, is drawn unmarked or as Added, or
// moves a row's place.
func TestFormatLayoutDrawsWhatTheTextHoldsNot(t *testing.T) {
	lines := drawnLines()
	rows, err := FormatLayout(lines, Layout{Width: 40})
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		text   string
		offset int
		marks  []RowMark
	}
	var got []row
	for _, r := range rows {
		got = append(got, row{strings.TrimRight(r.Text, " "), r.Offset, r.Marks})
	}
	want := []row{
		{"  3. Third step of it", 0, []RowMark{{Start: 2, End: 5, Kind: Drawn}}},
		{"  - Apples", 0, []RowMark{{Start: 2, End: 4, Kind: Drawn}}},
		{"  a | b", 0, []RowMark{{Start: 6, End: 7, Kind: Cell}, {Start: 4, End: 6, Kind: Drawn}}},
		{`  He said "hi" now.`, 0, []RowMark{{Start: 2, End: 4, Kind: Bold}, {Start: 11, End: 13, Kind: Quoted},
			{Start: 10, End: 11, Kind: Drawn}, {Start: 13, End: 14, Kind: Drawn}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rows\n%+v\nwant\n%+v", got, want)
	}

	styles := map[int]string{0: "lower-roman", 1: "none"}
	rows, err = FormatLayout(lines, Layout{Width: 40, ListStyle: func(line int) (string, bool) {
		s, ok := styles[line]
		return s, ok
	}})
	if err != nil {
		t.Fatal(err)
	}
	if a, b := strings.TrimRight(rows[0].Text, " "), strings.TrimRight(rows[1].Text, " "); a != "  iii. Third step of it" || b != "  Apples" {
		t.Errorf("with list styles: %q, %q; want %q, %q", a, b, "  iii. Third step of it", "  Apples")
	}
}

// Where the book's lines are kept as written (Placement.Breaks), a marker
// drawn before the text moves the breaks with it: the rows break where the
// book's lines do. Goes red if the breaks are read in the text without the
// marker (the first row ends two characters early, "- o").
func TestDrawnMarkerKeepsTheBooksLineBreaks(t *testing.T) {
	lines := []Line{{Kind: Paragraph, Text: "one two", Begins: Unordered, Number: 1}}
	rows, err := FormatLayout(lines, Layout{Width: 40, Place: func(int) (Placement, bool) {
		return Placement{Breaks: []int{3}}, true
	}})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rows {
		got = append(got, strings.TrimSpace(r.Text))
	}
	if want := []string{"- one", "two"}; !reflect.DeepEqual(got, want) {
		t.Errorf("rows %q, want %q", got, want)
	}
}

// DrawnText gives the text an earlier parser wrote, and where each of its
// characters is in the text as it is now: a drawn one at the character it
// is drawn before. Goes red if a drawn character is counted as text.
func TestDrawnText(t *testing.T) {
	lines := drawnLines()
	for _, tt := range []struct {
		line  int
		text  string
		chars []int
	}{
		{1, "- Apples", []int{0, 0, 0, 1, 2, 3, 4, 5}},
		{2, "a | b", []int{0, 1, 2, 2, 2}},
		{3, `He said "hi" now.`, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 8, 9, 10, 10, 11, 12, 13, 14}},
	} {
		text, chars := DrawnText(lines[tt.line])
		if text != tt.text || !reflect.DeepEqual(chars, tt.chars) {
			t.Errorf("line %d: %q %v, want %q %v", tt.line, text, chars, tt.text, tt.chars)
		}
	}
	if text, chars := DrawnText(Line{Kind: Paragraph, Text: "plain"}); text != "plain" || chars != nil {
		t.Errorf("a line with nothing drawn: %q %v, want %q nil", text, chars, "plain")
	}
}
