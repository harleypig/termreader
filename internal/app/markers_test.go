package app

import (
	"strings"
	"testing"

	cf "github.com/harleypig/termreader/internal/config"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// What the display draws for the book and is no text of it (#190): a
// list's marker, the bar between two cells and the quotation marks of a
// quotation.

// markerLines are lines as the EPUB parser hands them on since #190: an
// item of a list with a link in it, a row of a table and a quotation.
func markerLines() []fbutils.Line {
	return []fbutils.Line{
		{Kind: fbutils.Paragraph, Text: "See here now", Begins: fbutils.Unordered, Number: 1,
			Links: []fbutils.Link{{Span: fbutils.Span{Start: 4, End: 8}, Href: "x.html"}}},
		{Kind: fbutils.Paragraph, Text: "Name Age", Marks: []fbutils.Mark{{Span: fbutils.Span{Start: 5, End: 8}, Kind: fbutils.Cell}}},
		{Kind: fbutils.Paragraph, Text: "He said hello there.", Marks: []fbutils.Mark{{Span: fbutils.Span{Start: 8, End: 13}, Kind: fbutils.Quoted}}},
	}
}

// A search finds the text across what is drawn in it, and marks the
// book's characters of the match and none of what is drawn; copying gives
// the book's text without what is drawn, a link's address shown with it
// included. Goes red if what is drawn is taken for text the formatting
// added (the bar between two matched words is marked) or for a link's
// address (copied with the text).
func TestSearchAndCopyLeaveOutWhatIsDrawn(t *testing.T) {
	lines := markerLines()
	rows, err := fbutils.FormatLayout(lines, fbutils.Layout{Width: 40, Links: func(i int) []fbutils.Link { return lines[i].Links }})
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{book: Book{parsed: lines}, lines: rows}
	if got := texts(rows); !strings.HasPrefix(got[0], "  - See [here](x.html) now") || !strings.HasPrefix(got[1], "  Name | Age") ||
		!strings.HasPrefix(got[2], `  He said "hello" there.`) {
		t.Fatalf("the rows are %q", got)
	}

	for _, tt := range []struct {
		phrase string
		row    int
		want   string
	}{
		{"name age", 1, "Name Age"},
		{"said hello there", 2, "said hello there"},
		{"see here", 0, "See here"},
	} {
		got := s.Search(tt.phrase, false, len(rows)-1)
		if got.Outcome != SearchWrapped && got.Outcome != SearchFound || got.Line != tt.row {
			t.Errorf("Search(%q) = %+v, want row %d", tt.phrase, got, tt.row)
			continue
		}
		marks := s.SearchMarks(tt.row, 1)
		var marked []rune
		for k, r := range []rune(rows[tt.row].Text) {
			if marks[0][k] {
				marked = append(marked, r)
			}
		}
		if string(marked) != tt.want {
			t.Errorf("Search(%q) marked %q, want %q", tt.phrase, string(marked), tt.want)
		}
	}

	want := "See [here](x.html) now\nName Age\nHe said hello there."
	if got := s.ScreenText(0, len(rows)); got != want {
		t.Errorf("copied %q, want %q", got, want)
	}
}

// A book's list style (CSS list-style-type, passed from the list to its
// items) is drawn with the layout part on, and the reader's own markers
// with it off; the text and the places are the same either way. Goes red
// if the form's list style does not reach the layout, or reaches it with
// the part off.
func TestListStyleOfTheBook(t *testing.T) {
	css := `ol.r { list-style-type: upper-roman } ul.n { list-style: none } ul.s { list-style: square inside }`
	body := `<ol class="r"><li>First</li><li>Second</li></ol><ul class="n"><li>Plain</li></ul>` +
		`<ul class="s"><li>Boxed</li></ul><ul><li>Dash</li></ul><ol start="4"><li>Four</li></ol>`
	book, err := ReadBookLooks(shortcutBook(t, css, shortcutDoc(`<link rel="stylesheet" href="s.css"/>`, body)), true)
	if err != nil {
		t.Fatal(err)
	}
	var on, off cf.Config
	if err := off.SetOption("readerBookStyles = boxes looks hidden"); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		conf cf.Config
		want []string
	}{
		{"on", on, []string{"I. First", "II. Second", "Plain", "▪ Boxed", "- Dash", "4. Four"}},
		{"layout off", off, []string{"1. First", "2. Second", "- Plain", "- Boxed", "- Dash", "4. Four"}},
	} {
		rows, _ := shownBook(t, tt.conf, book, 40)
		var got []string
		for _, r := range rows {
			if text := strings.TrimSpace(r.Text); text != "" {
				got = append(got, text)
			}
		}
		if strings.Join(got, "|") != strings.Join(tt.want, "|") {
			t.Errorf("%s: rows %q, want %q", tt.name, got, tt.want)
		}
		checkPlacesFound(t, tt.name, book.parsed, rows, nil)
	}
}
