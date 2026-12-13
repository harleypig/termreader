package app

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/harleypig/termreader/internal/common"
	cf "github.com/harleypig/termreader/internal/config"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// spaceRowsBook writes an EPUB of two chapters of four long paragraphs each,
// with a box of two paragraphs (an author's note) after the second: with
// readerParagraphSpace = 1 it has rows of space between paragraphs outside
// the box (fbutils.Space) and inside it (fbutils.FrameSpace).
func spaceRowsBook(t *testing.T) string {
	t.Helper()
	long := strings.Repeat("A paragraph of the story that wraps into rows. ", 4)
	note := `<div class="author-note-card webToEpub-author-note"><div class="author-note-header">Author's note</div>` +
		`<div class="author-note"><p>` + long + `</p><p>` + long + `</p></div></div>`
	body := `<h1>One</h1><p>` + long + `</p><p>` + long + `</p>` + note + `<p>` + long + `</p><p>` + long + `</p>`
	return testsupport.TempFile(t, "spaced.epub", testsupport.Bodies(t, "<dc:title>Spaced</dc:title>", body, body))
}

// spacedStart starts a session in dir on the book at path, or on the last
// one read for "", with readerParagraphSpace at space and the library off,
// in a reader 60 characters wide and 10 rows high.
func spacedStart(t *testing.T, dir, path string, space int) (*Session, BookView) {
	t.Helper()
	s := sessionIn(t, dir, false)
	s.conf.ParagraphSpace = space
	book, err := ReadBook(s.ChooseBook(path))
	if err != nil {
		t.Fatalf("ReadBook: %v", err)
	}
	view, err := s.Start(book, 60, 10)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	return s, view
}

// firstRow returns the first row of the formatted book of the given kind
// that has a row of text after it.
func firstRow(t *testing.T, s *Session, frame fbutils.Frame) int {
	t.Helper()
	for i, r := range s.lines {
		if r.Frame == frame && i+1 < len(s.lines) && !s.lines[i+1].Frame.IsRule() {
			return i
		}
	}
	t.Fatalf("the book has no row of kind %d before a row of text", frame)
	return -1
}

// A row of space between two paragraphs at the top of the reader stays at
// the top (#160): when the book is laid out again at another width and
// back, when a setting is changed while reading, and when the book is
// opened again. Outside a box (Space) and inside one (FrameSpace).
//
// Goes red if a row of space holds the place of the paragraph below it
// (placeAt as rowPlace): each of those then puts that paragraph's first row
// at the top, one row lower.
func TestSpaceRowStaysAtTheTop(t *testing.T) {
	path := spaceRowsBook(t)
	for _, frame := range []fbutils.Frame{fbutils.Space, fbutils.FrameSpace} {
		t.Run(map[fbutils.Frame]string{fbutils.Space: "space", fbutils.FrameSpace: "in a box"}[frame], func(t *testing.T) {
			dir := t.TempDir()
			s, view := spacedStart(t, dir, path, 1)
			top := firstRow(t, s, frame)
			below := s.lines[top+1]
			s.ReaderMoved(top, view.Lines)

			// at the top: a row of this kind, and the paragraph's first row
			// right below it
			check := func(s *Session, position int, what string) {
				t.Helper()
				if position < 0 || position+1 >= len(s.lines) || s.lines[position].Frame != frame ||
					s.lines[position+1].Line != below.Line || s.lines[position+1].Offset != below.Offset {
					t.Errorf("%s: row %d at the top; want the row of space before line %d", what, position, below.Line)
				}
			}

			view = s.ReaderResized(44, 10)
			view = s.ReaderResized(60, 10)
			check(s, view.Position, "after a resize and back")

			conf := s.conf
			conf.Margin++
			check(s, s.Configure(&conf, 60).Book.Position, "after readerMargin changed")
			conf.Margin--
			check(s, s.Configure(&conf, 60).Book.Position, "after readerMargin changed back")

			if err := s.Finish(); err != nil {
				t.Fatal(err)
			}
			again, view := spacedStart(t, dir, "", 1)
			check(again, view.Position, "opened again")
			if view.PlaceNotice != "" {
				t.Errorf("opened again with the notice %q", view.PlaceNotice)
			}
		})
	}
}

// A place saved by an earlier version (0.13.0) at a row of space is the
// place of the paragraph below it, which no version can tell from one at
// that paragraph's first row: it opens at that row, as it did. A place of
// an earlier version one character past the end of its line, whose line is
// not the text it was saved on (the book's file has changed since), is a
// guess at the last row of that line, as it was: not the row of space after
// it, which only a place saved on its own text means (#160).
//
// Goes red if rowOfPlace takes a place past the end of a line for the row
// of space after it without the line's text agreeing with the mark.
func TestSpaceRowPlaceOfAnEarlierVersion(t *testing.T) {
	path := spaceRowsBook(t)
	dir := t.TempDir()
	s, view := spacedStart(t, dir, path, 1)
	top := firstRow(t, s, fbutils.Space)
	below := s.lines[top+1]
	above := s.lines[top-1]
	length := utf8.RuneCountInString(s.book.parsed[above.Line].Text)

	cases := []struct {
		name  string
		place common.Place
		want  int
	}{
		{
			"the paragraph below, with its mark",
			common.Place{Paragraph: below.Line, Offset: below.Offset, Mark: placeMark(s.book.parsed, below.Line)},
			top + 1,
		},
		{"the paragraph below, without a mark", common.Place{Paragraph: below.Line, Offset: below.Offset}, top + 1},
		{"past the end of the line above, without a mark", common.Place{Paragraph: above.Line, Offset: length + 1}, top - 1},
		{
			"past the end of the line above, with the mark of other text",
			common.Place{Paragraph: above.Line, Offset: length + 1, Mark: textMark("other text") + ".."},
			top - 1,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			place := tt.place
			if err := s.conf.SaveLastFileInfo(cf.LastFileInfo{File: path, Position: 0, Length: view.Lines, Place: &place}); err != nil {
				t.Fatal(err)
			}
			_, got := spacedStart(t, dir, "", 1)
			if got.Position != tt.want {
				t.Errorf("opened at row %d, want %d", got.Position, tt.want)
			}
		})
	}
}
