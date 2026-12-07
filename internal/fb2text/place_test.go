package fb2text

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// A book's placement of its paragraphs (#190, step 3): Layout.Place.

// placeAll gives every line the placement p.
func placeAll(p Placement) func(int) (Placement, bool) {
	return func(int) (Placement, bool) { return p, true }
}

// placeBook is a book with a paragraph long enough to wrap, a mark on a
// word, a link and a wide character, a box with a paragraph in it, and the
// kinds of line that keep the reader's own layout.
func placeBook() []Line {
	long := "Dear Mina, the Demeter came in last night with every sail set and nobody at the wheel at all."
	inBox := "A note in a box, long enough to need more than one row of the box."
	wide := "Wide 漢字 characters, and a link to the site here."
	return []Line{
		{Kind: Title, Text: "Chapter"},
		{Text: long, Marks: []Mark{{Span: Span{15, 22}, Kind: Italic}}},
		{Text: wide, Links: []Link{link(wide, "the site", "https://example.org/a/long/address")}},
		{Kind: EmptyLine},
		{Block: VerseBlock, Text: "A verse that keeps its place,"},
		{Block: SubtitleBlock, Text: "* * *"},
		{Text: inBox, Box: InBox | BoxStart | BoxEnd, Marks: []Mark{{Span: Span{2, 6}, Kind: Bold}}},
		{Text: "J. H."},
	}
}

// placements are the placements the tests lay placeBook out by: each
// property alone, together, and past every bound.
var placements = map[string]Placement{
	"zero":         {},
	"centre":       {Align: AlignCenter},
	"right":        {Align: AlignRight},
	"left 4":       {Left: 4},
	"right 6":      {Right: 6},
	"sides 5%":     {LeftPercent: 5, RightPercent: 5},
	"indent 0":     {Indent: true},
	"indent 6":     {Indent: true, First: 6},
	"hanging":      {Left: 2, Indent: true, First: -2},
	"hanging deep": {Indent: true, First: -40},
	"centre in":    {Align: AlignCenter, Left: 5, Right: 5},
	"right in":     {Align: AlignRight, Left: 3, Right: 7, Indent: true, First: 4},
	"all":          {Left: 3, Right: 2, LeftPercent: 10, RightPercent: 3, Indent: true, First: -1, Above: 1, Below: 2},
	"huge":         {Left: 32767, Right: 32767, LeftPercent: 255, RightPercent: 255, Indent: true, First: 32767, Above: 255, Below: 255},
	"huge right":   {Align: AlignRight, Left: 32767, Indent: true, First: -32768},
	"negative":     {Left: -9, Right: -9, Indent: true, First: -32768},
}

// At every width from the least to 200, justified or not, for every
// placement: no row is wider than its room; the rows show the book's text
// and the links' addresses in order and nothing else; every character is
// found by RowOf in the row that shows it (checkShown); and the marks are
// on the characters of their line (wantMarks).
//
// Goes red if a placed row runs past its room, loses or repeats a word,
// puts a place in another row, or moves a mark off its word.
func TestPlacedRowsKeepText(t *testing.T) {
	lines := placeBook()
	for name, p := range placements {
		for width := MinWidth; width <= 200; width++ {
			for _, justify := range []bool{false, true} {
				what := fmt.Sprintf("%s, width %d, justify %v", name, width, justify)
				rows := checkShown(t, what, lines, Layout{Width: width, Justify: justify, Space: 1, Place: placeAll(p)})
				got := make([][]RowMark, len(rows))
				for i, r := range rows {
					for _, m := range r.Marks {
						if m.Kind != Added {
							got[i] = append(got[i], m)
						}
					}
				}
				noLinks := make([]Line, len(lines))
				copy(noLinks, lines)
				for i := range noLinks {
					noLinks[i].Links = nil
				}
				plain, err := FormatLayout(noLinks, Layout{Width: width, Justify: justify, Space: 1, Place: placeAll(p)})
				if err != nil {
					t.Fatal(err)
				}
				if want := wantMarks(noLinks, plain); !reflect.DeepEqual(marksOnly(plain), want) {
					t.Fatalf("%s: marks %v, want %v", what, marksOnly(plain), want)
				}
				if t.Failed() {
					return
				}
			}
		}
	}
}

// marksOnly returns the marks of each row.
func marksOnly(rows []Row) [][]RowMark {
	out := make([][]RowMark, len(rows))
	for i, r := range rows {
		out[i] = r.Marks
	}
	return out
}

// A placement that asks for nothing, and a Place that gives none, lay a
// book out as no Place does, at every width.
//
// Goes red if the zero placement changes a row: a book whose styles say
// nothing of layout must draw as it did.
func TestZeroPlacementChangesNothing(t *testing.T) {
	lines := placeBook()
	for width := MinWidth; width <= 200; width++ {
		for _, justify := range []bool{false, true} {
			want := layoutRows(t, lines, Layout{Width: width, Justify: justify, Space: 1})
			zero := layoutRows(t, lines, Layout{Width: width, Justify: justify, Space: 1, Place: placeAll(Placement{})})
			none := layoutRows(t, lines, Layout{Width: width, Justify: justify, Space: 1,
				Place: func(int) (Placement, bool) { return Placement{Align: AlignRight}, false }})
			if !reflect.DeepEqual(zero, want) || !reflect.DeepEqual(none, want) {
				t.Fatalf("width %d justify %v: rows\n%q\n%q\nwant\n%q", width, justify, rowTexts(zero), rowTexts(none), rowTexts(want))
			}
		}
	}
}

// Each property alone, at a width of 30: where the rows stand.
//
// Goes red if a centred row keeps the indent or loses the spare cell to
// the left, a right row does not end at the right of its room, an indent
// is not kept on every row, or a hanging indent hangs the wrong rows.
func TestPlacedRowsStand(t *testing.T) {
	text := "one two three four five six seven eight nine"
	for _, c := range []struct {
		name string
		p    Placement
		want []string
	}{
		{"centre", Placement{Align: AlignCenter}, []string{
			center("one two three four five six", 30), center("seven eight nine", 30),
		}},
		{"right", Placement{Align: AlignRight}, []string{
			"   one two three four five six", "              seven eight nine",
		}},
		{"left 4 right 6", Placement{Left: 4, Right: 6}, []string{
			"      one two three four", "    five six seven eight", "    nine",
		}},
		{"indent 0", Placement{Indent: true}, []string{
			"one two three four five six", "seven eight nine",
		}},
		{"hanging", Placement{Left: 4, Indent: true, First: -4}, []string{
			"one two three four five six", "    seven eight nine",
		}},
		{"hanging past the edge", Placement{Left: 2, Indent: true, First: -9}, []string{
			"one two three four five six", "  seven eight nine",
		}},
		// centred in a room of 20 from cell 4
		{"centre in", Placement{Align: AlignCenter, Left: 4, Right: 6}, []string{
			"    " + center("one two three four", 20),
			"    " + center("five six seven eight", 20),
			"    " + center("nine", 20),
		}},
	} {
		rows := layoutRows(t, []Line{{Text: text}}, Layout{Width: 30, Place: placeAll(c.p)})
		got := rowTexts(rows)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: rows\n%q\nwant\n%q", c.name, got, c.want)
		}
	}
}

// Past every bound the rows keep MinWidth cells, the first row keeps the
// room a paragraph's first row has at the least width, and no row begins
// left of the width.
//
// Goes red if the sides are not bounded (rows narrower than MinWidth, or a
// row of one word per row), or a hanging indent runs off the left.
func TestPlacementBounds(t *testing.T) {
	for _, width := range []int{MinWidth, 21, 40, 80, 200} {
		for name, p := range placements {
			left, right, first := p.sides(width)
			if left < 0 || right < 0 || width-left-right < MinWidth {
				t.Errorf("%s at %d: sides %d and %d leave %d cells", name, width, left, right, width-left-right)
			}
			if first < 0 || width-right-first < MinWidth-len(paragraphIndent) {
				t.Errorf("%s at %d: the first row begins at %d with %d cells", name, width, first, width-right-first)
			}
		}
	}
}

// The rows of space a placement asks for, against the reader's own.
//
// Goes red if the book's space is added to the reader's rather than the
// larger taken, if it takes the reader's away, if it is not bounded, if it
// is put after a section's start or before an empty line, if an empty line
// does not count, or if it lands inside a box at the box's edge.
func TestPlacementSpace(t *testing.T) {
	para := func(text string) Line { return Line{Text: text} }
	frames := func(rows []Row) string {
		var out []string
		for _, r := range rows {
			switch {
			case r.Frame == Space:
				out = append(out, "_")
			case r.Frame == FrameSpace:
				out = append(out, "|_|")
			case r.Frame == FrameTop:
				out = append(out, "top")
			case r.Frame == FrameBottom:
				out = append(out, "bottom")
			case r.Text == "":
				out = append(out, "empty")
			default:
				out = append(out, strings.TrimSpace(r.Text))
			}
		}
		return strings.Join(out, " ")
	}
	for _, c := range []struct {
		name   string
		lines  []Line
		place  map[int]Placement
		space  int
		frames string
	}{
		{"reader's alone", []Line{para("a"), para("b")}, nil, 1, "a _ b"},
		{"book above more", []Line{para("a"), para("b")}, map[int]Placement{1: {Above: 2}}, 1, "a _ _ b"},
		{"book less than reader", []Line{para("a"), para("b")}, map[int]Placement{1: {Above: 1}}, 2, "a _ _ b"},
		{"larger of below and above", []Line{para("a"), para("b")}, map[int]Placement{0: {Below: 2}, 1: {Above: 1}}, 0, "a _ _ b"},
		{"bounded", []Line{para("a"), para("b")}, map[int]Placement{1: {Above: 200}}, 0, "a _ _ _ b"},
		{"where the reader puts none", []Line{{Kind: Title, Text: "T"}, para("b")}, map[int]Placement{1: {Above: 1}}, 2, "T _ b"},
		{"after a title's below is not read", []Line{{Kind: Title, Text: "T"}, para("b")}, map[int]Placement{0: {Below: 3}}, 0, "T b"},
		{"after a section start", []Line{para("a"), {Kind: SectionStart}, para("b")}, map[int]Placement{2: {Above: 2}}, 0, "a empty b"},
		{"before an empty line", []Line{para("a"), {Kind: EmptyLine}, para("b")}, map[int]Placement{0: {Below: 2}}, 0, "a empty b"},
		{"an empty line counts", []Line{para("a"), {Kind: EmptyLine}, para("b")}, map[int]Placement{2: {Above: 2}}, 0, "a empty _ b"},
		{"not above the first row", []Line{para("a")}, map[int]Placement{0: {Above: 3}}, 0, "a"},
		{"outside a box that begins", []Line{para("a"), {Text: "b", Box: InBox | BoxStart | BoxEnd}}, map[int]Placement{1: {Above: 1}}, 1, "a _ top b bottom"},
		{"outside a box that ends", []Line{{Text: "a", Box: InBox | BoxStart | BoxEnd}, para("b")}, map[int]Placement{0: {Below: 2}}, 0, "top a bottom _ _ b"},
		{"inside a box", []Line{{Text: "a", Box: InBox | BoxStart}, {Text: "b", Box: InBox | BoxEnd}}, map[int]Placement{1: {Above: 2}}, 0, "top a |_| |_| b bottom"},
		{"a verse keeps the reader's", []Line{para("a"), {Block: VerseBlock, Text: "v"}}, map[int]Placement{1: {Above: 2}}, 0, "a v"},
	} {
		place := func(i int) (Placement, bool) { p, ok := c.place[i]; return p, ok }
		rows := layoutRows(t, c.lines, Layout{Width: 30, Space: c.space, Place: place})
		if got := frames(rows); got != c.frames {
			t.Errorf("%s: rows %q, want %q", c.name, got, c.frames)
		}
		// every row of space has the place of the row of text below it
		for i, r := range rows {
			if r.Frame.IsRule() && r.Frame.isAbove() {
				if k := RowOf(rows, r.Line, r.Offset); rows[k].Frame.IsRule() {
					t.Errorf("%s: row %d of space leads RowOf to %d, no row of text", c.name, i, k)
				}
			}
		}
	}
}

// A paragraph in a box is placed in the box's inner width, between its
// sides, and keeps its frame.
func TestPlacementInABox(t *testing.T) {
	lines := []Line{{Text: "J. H.", Box: InBox | BoxStart | BoxEnd}}
	rows := layoutRows(t, lines, Layout{Width: 30, Place: placeAll(Placement{Align: AlignRight})})
	// the inner width is 30 - 2*2 = 26
	if got, want := rows[1].Text, strings.Repeat(" ", 21)+"J. H."; got != want || rows[1].Frame != FrameText || rows[1].Indent != FrameIndent {
		t.Errorf("the right line in a box is %q (frame %v indent %d), want %q", got, rows[1].Frame, rows[1].Indent, want)
	}
}
