package tui

import (
	"fmt"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// markedChars counts the characters the marks of a search mark.
func markedChars(marks [][]bool) int {
	n := 0
	for _, row := range marks {
		for _, m := range row {
			if m {
				n++
			}
		}
	}
	return n
}

// The preview of the settings screen marks a kept search as the kind of
// search the changes give finds it (#160): with readerSearch changed to
// regexp, a.b marks axb as well as a.b, and a search that is no regular
// expression marks nothing. The running program keeps the plain search all
// the while, so back on the screen and with the change dropped the marks
// are the plain ones again.
//
// Goes red if the preview marks the search as the kind the screen was
// opened with (SearchMarks in place of SearchMarksAs), or if showing it
// changes the kept search.
func TestSettingsPreviewMarksTheChangedSearchKind(t *testing.T) {
	var paragraphs []string
	for i := 1; i <= 30; i++ {
		paragraphs = append(paragraphs, fmt.Sprintf("Line %02d: axb and a.b (of the book).", i))
	}
	book := func() testsupport.Book { return paragraphsBook(paragraphs...) }

	for _, test := range []struct {
		name, search string
		// none is set where the search is no pattern of the new kind
		none bool
	}{
		{"a pattern of both kinds", "a.b", false},
		{"no regular expression", "(of", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			s := openBook(t, bookOptions{conf: settingsConf, book: book()})
			s.press("/")
			s.enter(test.search)
			s.press("Home")
			plain := markedChars(s.display.searchMarks())
			if plain == 0 {
				t.Fatal("the search marks nothing")
			}

			s.press("s")
			s.selectSetting("readerSearch", "")
			s.press("Right", "p")
			if !s.display.settings.previewing {
				t.Fatal("p did not show the preview")
			}
			got := markedChars(s.display.searchMarks())
			switch {
			case test.none && got != 0:
				t.Errorf("the preview marks %d characters; the search is no pattern of the new kind", got)
			case !test.none && got != 2*plain:
				t.Errorf("the preview marks %d characters, want %d: a.b and axb", got, 2*plain)
			}
			if s.session.Config().SearchRegexp {
				t.Error("the preview gave the program the new kind")
			}

			s.press("Escape")
			if back := markedChars(s.display.searchMarks()); back != plain {
				t.Errorf("back on the screen %d characters are marked, want %d", back, plain)
			}
			s.press("Escape", "Left", "Enter")
			if s.display.settingsOpen {
				t.Fatal("the screen did not close")
			}
			if after := markedChars(s.display.searchMarks()); after != plain {
				t.Errorf("after Drop %d characters are marked, want %d", after, plain)
			}
		})
	}
}
