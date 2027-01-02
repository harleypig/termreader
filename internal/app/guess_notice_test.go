package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/harleypig/termreader/internal/common"
	cf "github.com/harleypig/termreader/internal/config"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// A place saved in the form of 0.13.0 - a line, a character and the mark
// of its text, without the file's size and time - whose text a later
// version does not read as it was opens beside it and the reader is told
// once that the place is a guess (#160); one whose text is read as it was,
// or with words put before it, or one saved before marks were kept, opens
// without a word.
//
// Where the file has not changed, the notice does not say it has (#292).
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
		{"read otherwise by a later version alone", nil, false, ReadOtherwiseNotice},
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
			if tt.later == nil {
				// the mark of a text no version reads in the file now
				place.Mark = placeMark([]fbutils.Line{{Kind: fbutils.Paragraph, Text: "Text as it was read then."}}, 0)
			}
			s := sessionIn(t, dir, false)
			if err := s.conf.SaveLastFileInfo(cf.LastFileInfo{File: path, Position: 1, Length: 2, Place: &place}); err != nil {
				t.Fatal(err)
			}
			if tt.later != nil {
				if err := os.WriteFile(path, tt.later, 0o600); err != nil {
					t.Fatal(err)
				}
				// made after the place was saved, by more than the clock's step
				later := time.Now().Add(time.Hour)
				if err := os.Chtimes(path, later, later); err != nil {
					t.Fatal(err)
				}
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

// A place saved with the size and the time of its book's file goes by them,
// not by the age of the last file, to tell whether the book has changed
// (#292). In each case the last file's age says the opposite of the two.
//
// Goes red if the size or the time is not compared, if either answer is
// always given, or if the age of the last file decides.
func TestGuessNoticeGoesByTheFileSavedWithThePlace(t *testing.T) {
	for _, tt := range []struct {
		name string
		// how the saved size and time differ from the file's
		size int64
		time time.Duration
		// how much later than the book's file the last file was saved
		lastFile time.Duration
		want     string
	}{
		{"the same file", 0, 0, -time.Hour, ReadOtherwiseNotice},
		{"another size", 1, 0, time.Hour, GuessNotice},
		{"another time", 0, time.Second, time.Hour, GuessNotice},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := testsupport.TempFile(t, "guess.fb2", testsupport.FB2(t, testsupport.SampleBook(t, testsupport.Latin)))
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			place := common.Place{
				Paragraph: 2,
				Offset:    3,
				// of a text that is not in the book
				Mark:     placeMark([]fbutils.Line{{Kind: fbutils.Paragraph, Text: "Text as it was read then."}}, 0),
				FileSize: info.Size() + tt.size,
				FileTime: info.ModTime().Add(tt.time).UTC().Format(time.RFC3339Nano),
			}
			s := sessionIn(t, dir, false)
			if err := s.conf.SaveLastFileInfo(cf.LastFileInfo{File: path, Position: 1, Length: 2, Place: &place}); err != nil {
				t.Fatal(err)
			}
			saved := info.ModTime().Add(tt.lastFile)
			if err := os.Chtimes(filepath.Join(dir, common.LASTFILE), saved, saved); err != nil {
				t.Fatal(err)
			}

			again := sessionIn(t, dir, false)
			book, err := ReadBook(again.ChooseBook(""))
			if err != nil {
				t.Fatal(err)
			}
			view, err := again.Start(book, 60, 0)
			if err != nil {
				t.Fatal(err)
			}
			if view.PlaceNotice != tt.want {
				t.Errorf("opened with the notice %q, want %q", view.PlaceNotice, tt.want)
			}
		})
	}
}
