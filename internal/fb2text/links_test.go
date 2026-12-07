package fb2text

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// Links shown with their address (#193): FormatLayout puts [ and
// ](address) into the rows of the links Layout.Links names, marks them as
// Added, and keeps every row's place a place in the book's own text.

// link returns a link of text on the first part of it that is part.
func link(text, part, href string) Link {
	start := strings.Index(text, part)
	if start < 0 {
		panic(fmt.Sprintf("%q is not in %q", part, text))
	}
	return Link{Span: Span{start, start + len(part)}, Href: href}
}

// allLinks is a Layout.Links that shows every link of lines.
func allLinks(lines []Line) func(int) []Link {
	return func(i int) []Link { return lines[i].Links }
}

// addedChars tells for each character of a row's text whether a mark of the
// kind Added is on it.
func addedChars(r Row) []bool {
	out := make([]bool, utf8.RuneCountInString(r.Text))
	for _, m := range r.Marks {
		if m.Kind != Added {
			continue
		}
		for k := max(m.Start, 0); k < min(m.End, len(out)); k++ {
			out[k] = true
		}
	}
	return out
}

// bookCharsOf returns, for each character of a row's text, the character
// of the line's text it shows, -1 for a space the formatting added and -2
// for a character that was added (Added): matchChars with the added ones
// left out.
func bookCharsOf(r Row, text []rune) []int {
	added := addedChars(r)
	shown := []rune(r.Text)
	chars := make([]int, len(shown))
	at := r.Offset
	for i, c := range shown {
		chars[i] = -1
		if added[i] {
			chars[i] = -2
			continue
		}
		if at < len(text) && text[at] == c {
			chars[i], at = at, at+1
			continue
		}
		if c == ' ' {
			continue
		}
		for at < len(text) && text[at] == ' ' {
			at++
		}
		if at < len(text) && text[at] == c {
			chars[i], at = at, at+1
		}
	}
	return chars
}

// checkShown fails the test where the rows of lines with every link shown
// at width are not what a reader of #193 is promised: no row is wider than
// its room; the characters of the book a line's rows show, in order, are
// its text without spaces, and the added ones are each link's [ and
// ](address) in order; every row's Offset is a place in the line's text,
// in order; and every character of the text that is no space is found by
// RowOf in a row that shows it.
func checkShown(t *testing.T, what string, lines []Line, layout Layout) []Row {
	t.Helper()
	layout.Links = allLinks(lines)
	rows, err := FormatLayout(lines, layout)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}

	book := make([]strings.Builder, len(lines))
	added := make([]strings.Builder, len(lines))
	last := Row{Line: -1}
	for i, r := range rows {
		room := layout.Width - 2*r.Indent
		if c := cellsOf(r.Text, TerminalCells); c > room {
			t.Errorf("%s: row %d %q takes %d cells, more than %d", what, i, r.Text, c, room)
		}
		if r.Line < last.Line || r.Line == last.Line && r.Offset < last.Offset {
			t.Errorf("%s: row %d at %d:%d comes after %d:%d", what, i, r.Line, r.Offset, last.Line, last.Offset)
		}
		last = r
		if r.Frame.IsRule() {
			continue
		}
		text := []rune(lines[r.Line].Text)
		if r.Offset < 0 || r.Offset > len(text) {
			t.Errorf("%s: row %d has offset %d outside its line of %d characters", what, i, r.Offset, len(text))
			continue
		}
		shown := []rune(r.Text)
		for k, c := range bookCharsOf(r, text) {
			switch {
			case c >= 0:
				book[r.Line].WriteRune(text[c])
			case c == -2:
				added[r.Line].WriteRune(shown[k])
			}
		}
	}

	for i, l := range lines {
		if got, want := book[i].String(), strings.ReplaceAll(l.Text, " ", ""); strings.ReplaceAll(got, " ", "") != want {
			t.Errorf("%s: line %d shows the book's text %q, want %q", what, i, got, want)
		}
		var want strings.Builder
		adds, glue := linkAdditions(l.Text, l.Links)
		for _, a := range adds {
			if glue != 0 {
				a.text = strings.ReplaceAll(a.text, string(glue), " ")
			}
			want.WriteString(a.text)
		}
		if got := added[i].String(); got != want.String() {
			t.Errorf("%s: line %d has %q added, want %q", what, i, got, want.String())
		}

		for c, r := range []rune(l.Text) {
			if r == ' ' {
				continue
			}
			k := RowOf(rows, i, c)
			if !slicesContains(bookCharsOf(rows[k], []rune(l.Text)), c) {
				t.Errorf("%s: character %d %q of line %d is not in row %d %q, where RowOf finds it", what, c, r, i, k, rows[k].Text)
			}
		}
	}
	return rows
}

// slicesContains tells whether s holds v.
func slicesContains(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func TestLinksShownAsTextAndAddress(t *testing.T) {
	text := "Read the site for more."
	lines := []Line{{Kind: Paragraph, Text: text, Links: []Link{link(text, "the site", "https://example.org")}}}
	rows := checkShown(t, "short", lines, Layout{Width: 60})
	want := []string{"  Read [the site](https://example.org) for more."}
	if got := rowTexts(rows); !reflect.DeepEqual(got, want) {
		t.Fatalf("rows %q, want %q", got, want)
	}
	wantMarks := []RowMark{{Start: 7, End: 8, Kind: Added}, {Start: 16, End: 38, Kind: Added}}
	if !reflect.DeepEqual(rows[0].Marks, wantMarks) {
		t.Errorf("marks %v, want %v", rows[0].Marks, wantMarks)
	}

	// without Links, and with Links that names none, the rows are those
	// of a book without links
	plain, err := FormatLayout(lines, Layout{Width: 60})
	if err != nil {
		t.Fatal(err)
	}
	none, err := FormatLayout(lines, Layout{Width: 60, Links: func(int) []Link { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(plain, none) || plain[0].Text != "  "+text || plain[0].Marks != nil {
		t.Errorf("rows without links shown %+v and %+v, want the text alone", plain, none)
	}
}

// A link at the end of a row, one that goes on in the next row, and an
// address that goes to the next row on its own keep every place.
func TestLinksShownWrap(t *testing.T) {
	text := "One two three four five six seven eight nine ten eleven twelve."
	lines := []Line{{Kind: Paragraph, Text: text, Links: []Link{
		link(text, "four five", "https://four.example/five"),
		link(text, "twelve", "mailto:twelve@example.org"),
	}}}
	for _, width := range []int{MinWidth, 24, 30, 40, 80} {
		for _, justify := range []bool{false, true} {
			checkShown(t, fmt.Sprintf("width %d justify %v", width, justify), lines, Layout{Width: width, Justify: justify})
		}
	}

	rows := checkShown(t, "width 30", lines, Layout{Width: 30})
	want := []string{
		"  One two three [four",
		"five](https://four.example/fiv",
		"e) six seven eight nine ten",
		"eleven",
		"[twelve](mailto:twelve@example",
		".org).",
	}
	if got := rowTexts(rows); !reflect.DeepEqual(got, want) {
		t.Fatalf("rows %q, want %q", got, want)
	}
	// a row that begins inside an address has the place right after the
	// link's text
	if got, want := rows[2].Offset, strings.Index(text, " six"); got != want {
		t.Errorf("row 2 begins at %d, want %d", got, want)
	}
	if got, want := rows[5].Offset, strings.Index(text, "."); got != want {
		t.Errorf("row 5 begins at %d, want %d", got, want)
	}
}

// An address longer than a whole row is cut where the row is full, as a
// word that long is, and goes on in the rows below.
func TestLinksShownLongAddress(t *testing.T) {
	text := "See it here."
	href := "https://example.org/" + strings.Repeat("a", 100)
	lines := []Line{{Kind: Paragraph, Text: text, Links: []Link{link(text, "it", href)}}}
	rows := checkShown(t, "long", lines, Layout{Width: MinWidth})
	if len(rows) < 4 {
		t.Fatalf("rows %q: the address is not cut", rowTexts(rows))
	}
}

// Two links in a row, a link whose text and address are wide characters
// and right-to-left text, a link in a title, a centred subtitle, an
// author's line, an epigraph, a list item and a box: every one keeps its
// places and its room.
func TestLinksShownEverywhere(t *testing.T) {
	two := "a b and c d"
	wide := "見る 日本語のページ です"
	rtl := "שלום עולם לכולם"
	title := "Chapter with a link"
	sub := "A subtitle"
	author := "The Author"
	epi := "An epigraph line"
	item := "An item of a list"
	boxed := "A note in a box with a link"
	lines := []Line{
		{Kind: Title, Text: title, Links: []Link{link(title, "link", "https://t.example")}},
		{Kind: Paragraph, Text: two, Links: []Link{link(two, "a b", "https://a.example"), link(two, "c d", "https://c.example")}},
		{Kind: Paragraph, Text: wide, Links: []Link{link(wide, "日本語のページ", "https://例え.jp/ページ")}},
		{Kind: Paragraph, Text: rtl, Links: []Link{link(rtl, "עולם", "https://he.example/עולם")}},
		{Kind: Paragraph, Block: SubtitleBlock, Text: sub, Links: []Link{link(sub, "subtitle", "https://s.example")}},
		{Kind: Paragraph, Block: AuthorBlock, Text: author, Links: []Link{link(author, "Author", "https://au.example")}},
		{Kind: Epigraph, Text: epi, Links: []Link{link(epi, "epigraph", "https://e.example/a/long/one")}},
		{Kind: EpigraphAuthor, Text: "Someone"},
		{Kind: Paragraph, Block: ListBlock, List: 1, Item: 1, Text: item, Links: []Link{link(item, "list", "https://l.example")}},
		{Kind: Paragraph, Text: boxed, Box: InBox | BoxStart | BoxEnd, Links: []Link{link(boxed, "link", "https://b.example/x")}},
	}
	for _, width := range []int{MinWidth, 25, 33, 50, 120} {
		for _, justify := range []bool{false, true} {
			checkShown(t, fmt.Sprintf("width %d justify %v", width, justify), lines, Layout{Width: width, Justify: justify, Space: 1, BoxMargin: 2})
		}
	}

	rows := checkShown(t, "width 60", lines, Layout{Width: 60})
	byLine := map[int][]string{}
	for _, r := range rows {
		byLine[r.Line] = append(byLine[r.Line], r.Text)
	}
	wants := map[int]string{
		0: center("Chapter with a [link](https://t.example)", 60),
		1: "  [a b](https://a.example) and [c d](https://c.example)",
		4: center("A [subtitle](https://s.example)", 60),
		5: strings.Repeat(" ", 60-len("The [Author](https://au.example)")) + "The [Author](https://au.example)",
	}
	for line, want := range wants {
		if got := byLine[line]; len(got) != 1 || got[0] != want {
			t.Errorf("line %d: rows %q, want %q", line, got, want)
		}
	}
	// the epigraph is as wide as it is shown: its longest line, with the
	// address, ends at the right edge
	if got := byLine[6]; len(got) != 1 || !strings.HasSuffix(got[0], "(https://e.example/a/long/one) line") || len(got[0]) != 60 {
		t.Errorf("epigraph rows %q, want one ending at the right edge", got)
	}
}

// What is added is in no mark of the book: a mark on a link's text covers
// the text and not the brackets, and one that begins before the link is
// cut around its bracket. The added marks come after the book's.
func TestLinksShownMarks(t *testing.T) {
	text := "an italic link here and bold around link two"
	lines := []Line{{
		Kind: Paragraph, Text: text,
		Marks: []Mark{on(text, "italic link", Italic), on(text, "bold around link two", Bold)},
		Links: []Link{link(text, "link", "https://one.example"), link(text, "link two", "https://two.example")},
	}}
	rows := checkShown(t, "marks", lines, Layout{Width: 120})
	got := shownMarks(rows)
	want := []string{
		"0: italic|italic |",
		"0: italic|link|",
		"0: bold|bold around |",
		"0: bold|link two|",
		"0: added|[|",
		"0: added|](https://one.example)|",
		"0: added|[|",
		"0: added|](https://two.example)|",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("marks %q, want %q", got, want)
	}
}

// A link without text, one that begins inside the one before, and one
// that is not inside the text or splits a character are not shown.
func TestLinksShownSkipped(t *testing.T) {
	text := "plain words é here"
	e := strings.Index(text, "é")
	lines := []Line{{Kind: Paragraph, Text: text, Links: []Link{
		{Span: Span{3, 3}, Href: "https://empty.example"},
		link(text, "plain words", "https://one.example"),
		link(text, "words", "https://inside.example"),
		{Span: Span{e + 1, e + 2}, Href: "https://split.example"},
		{Span: Span{len(text) - 2, len(text) + 5}, Href: "https://outside.example"},
	}}}
	rows := checkShown(t, "skipped", lines, Layout{Width: 80})
	if want := "  [plain words](https://one.example) é here"; rows[0].Text != want {
		t.Errorf("row %q, want %q", rows[0].Text, want)
	}
}

// Rows with links shown and hidden hold the same places: a place taken
// from the top row of either, at any width, opens on a row of the other
// that shows the same character.
func TestLinksShownPlacesBothWays(t *testing.T) {
	text := strings.Repeat("Words before [a link](x) and after it, ", 8)
	var links []Link
	for at := 0; ; {
		k := strings.Index(text[at:], "a link")
		if k < 0 {
			break
		}
		links = append(links, Link{Span: Span{at + k, at + k + len("a link")}, Href: "https://example.org/a/rather/long/address"})
		at += k + 1
	}
	lines := []Line{{Kind: Paragraph, Text: text, Links: links}}
	runes := []rune(text)
	for _, width := range []int{MinWidth, 31, 47} {
		hidden, _ := FormatLayout(lines, Layout{Width: width})
		shown, _ := FormatLayout(lines, Layout{Width: width, Links: allLinks(lines)})
		for _, pair := range [][2][]Row{{hidden, shown}, {shown, hidden}} {
			for _, top := range pair[0] {
				k := RowOf(pair[1], top.Line, top.Offset)
				first := top.Offset
				for first < len(runes) && runes[first] == ' ' {
					first++
				}
				if first < len(runes) && !slicesContains(bookCharsOf(pair[1][k], runes), first) {
					t.Errorf("width %d: place %d opens on row %q, which does not show it", width, top.Offset, pair[1][k].Text)
				}
			}
		}
	}
}
