package app

import (
	"os"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/common"
	cf "github.com/harleypig/termreader/internal/config"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// markedLines returns lines of the book that are paragraphs of these texts.
func markedLines(texts ...string) []fbutils.Line {
	lines := make([]fbutils.Line, len(texts))
	for i, text := range texts {
		lines[i] = fbutils.Line{Kind: fbutils.Paragraph, Text: text}
	}
	return lines
}

// A later version that puts words before the text of a line - a list's
// marker, a number - moves a saved place in that line past them (#160):
// where the neighbours find the line, and where only the saved number does
// because the neighbours were changed the same way. Words put after the
// text, or none, move nothing; a text that is not the old one after some
// words keeps the old character.
//
// Goes red if followMark keeps the saved character in such a line (the
// place lands that many characters early, which can be a row early), or if
// ownShift takes a text that only ends like the old one for it.
func TestFollowMarkWordsPutBefore(t *testing.T) {
	old := markedLines("The first one.", "The second paragraph, of some length.", "The third one.")
	saved := common.Place{Paragraph: 1, Offset: 11, Mark: placeMark(old, 1)}

	tests := []struct {
		name  string
		lines []fbutils.Line
		want  common.Place
		moved bool
	}{
		{"a marker before the line", markedLines("The first one.", "- The second paragraph, of some length.", "The third one."), common.Place{Paragraph: 1, Offset: 13}, true},
		{"a marker before every line", markedLines("- The first one.", "- The second paragraph, of some length.", "- The third one."), common.Place{Paragraph: 1, Offset: 13}, true},
		{"a number of two words", markedLines("The first one.", "Note 12: The second paragraph, of some length.", "The third one."), common.Place{Paragraph: 1, Offset: 20}, true},
		{"a line added before as well", markedLines("A preface.", "The first one.", "1. The second paragraph, of some length.", "The third one."), common.Place{Paragraph: 2, Offset: 14}, true},
		{"words after the text", markedLines("The first one.", "The second paragraph, of some length. [1]", "The third one."), common.Place{Paragraph: 1, Offset: 11}, true},
		{"another text after words", markedLines("The first one.", "- The second paragraph, of other length.", "The third one."), common.Place{Paragraph: 1, Offset: 11}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, moved := followMark(tt.lines, saved)
			if got.Paragraph != tt.want.Paragraph || got.Offset != tt.want.Offset || moved != tt.moved {
				t.Errorf("followMark = %+v, %v; want %+v, %v", got, moved, tt.want, tt.moved)
			}
		})
	}

	// more words before the text than ownShift looks past: not found
	many := strings.Repeat("word ", maxAddedWords+1)
	if _, ok := ownShift(many+"The second paragraph, of some length.", textMark("The second paragraph, of some length.")); ok {
		t.Errorf("ownShift found the text after %d words", maxAddedWords+1)
	}
	if shift, ok := ownShift(strings.Repeat("word ", maxAddedWords)+"x", textMark("x")); !ok || shift != 5*maxAddedWords {
		t.Errorf("ownShift after %d words = %d, %v; want %d, true", maxAddedWords, shift, ok, 5*maxAddedWords)
	}
}

// wordsBook returns an FB2 book of three sections whose second paragraph of
// the second section is long enough to take several rows at 60 columns,
// with before put before its text.
func wordsBook(t *testing.T, before string) []byte {
	t.Helper()
	b := testsupport.SampleBook(t, testsupport.Latin)
	b.Sections[1].Paragraphs[1] = before + strings.Repeat("The rain went on and the lamp burned low on the table. ", 8)
	return testsupport.FB2(t, b)
}

// A place saved in the form of 0.13.0 - a line, a character and the mark
// of the text, without the file's size and time - at the first character
// of a row of a long paragraph that a later version reads with a marker
// before it opens with the row that holds that character of the text at
// the top (#160), not the row before it. The width is the first at which
// the two characters of the marker take a row's first character into the
// row before.
//
// Goes red if followMark keeps the saved character: the row before is at
// the top then.
func TestPlaceOfAnEarlierVersionWordsPutBefore(t *testing.T) {
	dir := t.TempDir()
	path := testsupport.TempFile(t, "words.fb2", wordsBook(t, ""))
	oldBook, err := ReadBook(path)
	if err != nil {
		t.Fatal(err)
	}
	newPath := testsupport.TempFile(t, "later.fb2", wordsBook(t, "- "))
	newBook, err := ReadBook(newPath)
	if err != nil {
		t.Fatal(err)
	}
	long := -1
	for i, line := range oldBook.parsed {
		if strings.HasPrefix(line.Text, "The rain went on") {
			long = i
		}
	}
	if long < 0 || !strings.HasPrefix(newBook.parsed[long].Text, "- The rain") {
		t.Fatal("the books do not have the long paragraph at one line; the test needs it")
	}

	// a width, and the first character of a row of the old paragraph that
	// is in the row before in the later one unless moved by the marker
	width, offset := 0, 0
	for w := fbutils.MinWidth; w <= 80 && width == 0; w++ {
		oldRows, err := fbutils.FormatLayout(oldBook.parsed, fbutils.Layout{Width: w})
		if err != nil {
			t.Fatal(err)
		}
		newRows, err := fbutils.FormatLayout(newBook.parsed, fbutils.Layout{Width: w})
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range oldRows {
			if r.Line == long && r.Offset > 0 &&
				fbutils.RowOf(newRows, long, r.Offset) != fbutils.RowOf(newRows, long, r.Offset+2) {
				width, offset = w, r.Offset
				break
			}
		}
	}
	if width == 0 {
		t.Fatal("no width puts a row's first character in the row before; the test needs one")
	}

	s := sessionIn(t, dir, false)
	place := common.Place{Paragraph: long, Offset: offset, Mark: placeMark(oldBook.parsed, long)}
	if err := s.conf.SaveLastFileInfo(cf.LastFileInfo{File: path, Position: 1, Length: 2, Place: &place}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(newPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	again := sessionIn(t, dir, false)
	book, err := ReadBook(again.ChooseBook(""))
	if err != nil {
		t.Fatal(err)
	}
	view, err := again.Start(book, width, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := fbutils.RowOf(again.lines, long, offset+2); view.Position != want {
		t.Errorf("at %d columns opened at row %d, %+v; want row %d, which holds %q", width, view.Position,
			again.lines[view.Position], want, string([]rune(oldBook.parsed[long].Text)[offset:offset+12]))
	}
	if view.PlaceNotice != "" {
		t.Errorf("opened with the notice %q; the place is not a guess", view.PlaceNotice)
	}
}
