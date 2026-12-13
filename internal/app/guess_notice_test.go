package app

import (
	"os"
	"testing"

	"github.com/harleypig/termreader/internal/common"
	cf "github.com/harleypig/termreader/internal/config"
	"github.com/harleypig/termreader/internal/testsupport"
)

// A place saved in the form of 0.13.0 - a line, a character and the mark
// of its text, without the file's size and time - whose text a later
// version does not read as it was opens beside it and the reader is told
// once that the place is a guess (#160); one whose text is read as it was,
// or with words put before it, or one saved before marks were kept, opens
// without a word.
//
// Goes red if findPlace does not tell a place that followMark could not
// put on its own text, or tells one it could.
func TestGuessNoticeForTextReadOtherwise(t *testing.T) {
	book := func(second string) []byte {
		b := testsupport.SampleBook(t, testsupport.Latin)
		if second != "" {
			b.Sections[0].Paragraphs[1] = second
		}
		return testsupport.FB2(t, b)
	}
	original := testsupport.SampleBook(t, testsupport.Latin).Sections[0].Paragraphs[1]

	tests := []struct {
		name   string
		later  []byte
		noMark bool
		want   string
	}{
		{"read as it was", book(""), false, ""},
		{"words put before it", book("1. " + original), false, ""},
		{"read otherwise", book("A paragraph the later version reads otherwise."), false, GuessNotice},
		{"read otherwise, saved without a mark", book("A paragraph the later version reads otherwise."), true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := testsupport.TempFile(t, "guess.fb2", book(""))
			old, err := ReadBook(path)
			if err != nil {
				t.Fatal(err)
			}
			line := -1
			for i, l := range old.parsed {
				if l.Text == original {
					line = i
				}
			}
			if line < 0 {
				t.Fatal("the book has no line of the second paragraph; the test needs it")
			}
			place := common.Place{Paragraph: line, Offset: 3, Mark: placeMark(old.parsed, line)}
			if tt.noMark {
				place.Mark = ""
			}
			s := sessionIn(t, dir, false)
			if err := s.conf.SaveLastFileInfo(cf.LastFileInfo{File: path, Position: 1, Length: 2, Place: &place}); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, tt.later, 0o600); err != nil {
				t.Fatal(err)
			}

			again := sessionIn(t, dir, false)
			later, err := ReadBook(again.ChooseBook(""))
			if err != nil {
				t.Fatal(err)
			}
			view, err := again.Start(later, 60, 0)
			if err != nil {
				t.Fatal(err)
			}
			if view.PlaceNotice != tt.want {
				t.Errorf("opened with the notice %q, want %q", view.PlaceNotice, tt.want)
			}
			if again.lines[view.Position].Line != line {
				t.Errorf("opened at line %d of the book, want %d", again.lines[view.Position].Line, line)
			}
			// told once
			if next := again.view(); next.PlaceNotice != "" {
				t.Errorf("the next view says %q too", next.PlaceNotice)
			}
		})
	}
}
