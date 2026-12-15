package app

import (
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/common"
	cf "github.com/harleypig/termreader/internal/config"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// Since #190 the EPUB parser writes no list marker, no bar between table
// cells and no quotation marks of a <q> into a line's text: the display
// draws them. A place saved before that was taken in the text with them,
// and its mark is the fingerprint of that text.

// A place in a line that the display now draws something in is found
// again on the character of the text it was on: a list's item among items
// (so no neighbour has its old text either), a cell after another, a
// quotation, and a place on what is now drawn, which goes to the character
// it is drawn before. A line that only ends like the old text is not taken
// for it.
//
// Goes red if followMark reads the fingerprints of the texts only as they
// are (the place keeps its line by its number and its old character,
// which is two or more characters on), or if drawnOffset counts what is
// drawn as text.
func TestFollowMarkTextDrawnSince190(t *testing.T) {
	item := func(text string, n int32) fbutils.Line {
		return fbutils.Line{Kind: fbutils.Paragraph, Text: text, Begins: fbutils.Ordered, Number: n}
	}
	now := []fbutils.Line{
		item("Apples and pears.", 1), item("Plums, cherries and grapes.", 2), item("Nothing else.", 3),
		{Kind: fbutils.Paragraph, Text: "Name Age", Marks: []fbutils.Mark{{Span: fbutils.Span{Start: 5, End: 8}, Kind: fbutils.Cell}}},
		{Kind: fbutils.Paragraph, Text: "He said hello there.", Marks: []fbutils.Mark{{Span: fbutils.Span{Start: 8, End: 13}, Kind: fbutils.Quoted}}},
	}
	before := markedLines("1. Apples and pears.", "2. Plums, cherries and grapes.", "3. Nothing else.",
		"Name | Age", `He said "hello" there.`)

	tests := []struct {
		name         string
		line, offset int
		want         int
	}{
		{"an item among items, on a word", 1, 10, 7},
		{"an item, on its marker", 1, 1, 0},
		{"an item, past its end", 1, 31, 28},
		{"a cell after another", 3, 7, 5},
		{"in a quotation", 4, 10, 9},
		{"after a quotation", 4, 16, 14},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			saved := common.Place{Paragraph: tt.line, Offset: tt.offset, Mark: placeMark(before, tt.line)}
			got, moved := followMark(now, saved)
			if got.Paragraph != tt.line || got.Offset != tt.want || !moved {
				t.Errorf("followMark = %+v, %v; want line %d character %d, true", got, moved, tt.line, tt.want)
			}
		})
	}

	// a line moved: found by its old text, not by its number
	moved := append([]fbutils.Line{{Kind: fbutils.Paragraph, Text: "A preface."}}, now...)
	saved := common.Place{Paragraph: 1, Offset: 10, Mark: placeMark(before, 1)}
	if got, _ := followMark(moved, saved); got.Paragraph != 2 || got.Offset != 7 {
		t.Errorf("a line moved down: followMark = %+v, want line 2 character 7", got)
	}

	// another text that ends like the old one is not it
	other := []fbutils.Line{item("Apples and pears.", 1), item("Plums, cherries and figs.", 2), item("Nothing else.", 3)}
	if heldText(other[1], textMark("2. Plums, cherries and grapes.")) {
		t.Error("heldText took another text for the old one")
	}
}

// A place saved by an earlier version - a line, a character and the mark
// of its text, in the form the last file keeps - at the first character of
// a row of a long list item between two others opens at that row, on the
// character of the text it was on, and is not told as a guess: the old text
// is the text with its marker drawn (#190). Read through Session.Start, the
// entry point the display opens a book by.
//
// Goes red before the change to followMark: the place keeps its old
// character, two characters on, and the reader says the place is a guess.
func TestPlaceSavedBeforeMarkersWereDrawn(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("The rain went on and the lamp burned low on the table. ", 6))
	body := `<p>Before.</p><ul><li>A short item.</li><li>` + long + `</li><li>Another item.</li></ul><p>After.</p>`
	path := shortcutBook(t, "p { margin: 0 }", shortcutDoc("", body))
	dir := t.TempDir()

	book, err := ReadBook(path)
	if err != nil {
		t.Fatal(err)
	}
	line := -1
	for i, l := range book.parsed {
		if l.Text == long && l.Begins == fbutils.Unordered {
			line = i
		}
	}
	if line < 1 || book.parsed[line-1].Text != "A short item." {
		t.Fatalf("no item of the long text after the short one; the test needs it: %v", book.parsed)
	}

	// what an earlier version saved: the mark of the texts with their
	// markers, and the first character of a row of the long item, counted
	// in the text with "- " before it
	const width = 40
	rows, err := fbutils.FormatLayout(book.parsed, fbutils.Layout{Width: width})
	if err != nil {
		t.Fatal(err)
	}
	top := -1
	for i, r := range rows {
		if r.Line == line && r.Offset > 0 {
			top = i
			break
		}
	}
	if top < 0 {
		t.Fatal("the long item has one row; the test needs two")
	}
	mark := textMark("- "+long) + "." + textMark("- A short item.") + "." + textMark("- Another item.")
	place := common.Place{Paragraph: line, Offset: rows[top].Offset + 2, Mark: mark}

	s := sessionIn(t, dir, false)
	if err := s.conf.SaveLastFileInfo(cf.LastFileInfo{File: path, Position: 1, Length: 2, Place: &place}); err != nil {
		t.Fatal(err)
	}
	again := sessionIn(t, dir, false)
	opened, err := ReadBook(again.ChooseBook(""))
	if err != nil {
		t.Fatal(err)
	}
	view, err := again.Start(opened, width, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := (common.Place{Paragraph: line, Offset: rows[top].Offset}); again.place != want {
		t.Errorf("the place is %+v, want %+v", again.place, want)
	}
	if r := again.lines[view.Position]; r.Line != line || r.Offset != rows[top].Offset {
		t.Errorf("opened at row %d %+v, want the row of the item that begins at character %d", view.Position, r, rows[top].Offset)
	}
	if view.PlaceNotice != "" {
		t.Errorf("opened with the notice %q; the place is not a guess", view.PlaceNotice)
	}
}
