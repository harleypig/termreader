package epub

import (
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// A non-breaking space at the end of a paragraph is something the book
// says, and both readers hand it on (#160, #195): the FB2 and the EPUB of
// one book give the same texts, so the places saved in an FB2 book and
// what a search finds in it stay where they were. The rows shown do not
// carry it.
func TestBothReadersKeepANonBreakingSpaceAtTheEnd(t *testing.T) {
	paras := []string{
		"One. ",
		"Two.  ",
		"Three.  ",
		"Four " + testsupport.Em("five") + " ",
	}
	b := testsupport.SampleBook(t, testsupport.Latin)
	b.Sections = []testsupport.Section{{Title: "Chapter", Paragraphs: paras}}

	_, fb2Lines, err := fb2text.ParseBook(testsupport.TempFile(t, "book.fb2", testsupport.FB2(t, b)), true)
	if err != nil {
		t.Fatal(err)
	}
	_, epubLines, err := ParseBook(testsupport.TempFile(t, "book.epub", testsupport.EPUB(t, b)), true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"One. ", "Two.  ", "Three. ", "Four five "}
	for name, lines := range map[string][]fb2text.Line{"FB2": fb2Lines, "EPUB": epubLines} {
		got := textsOf(lines, len(want))
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}

	for name, lines := range map[string][]fb2text.Line{"FB2": fb2Lines, "EPUB": epubLines} {
		for _, width := range []int{4, 5, 6, 80} {
			for _, justify := range []bool{false, true} {
				rows, _ := fb2text.FormatBook(lines, width, justify)
				for _, r := range rows {
					if strings.HasSuffix(r, " ") {
						t.Errorf("%s, width %d, justify %v: a row ends in a non-breaking space: %q in %q",
							name, width, justify, r, rows)
					}
				}
			}
		}
	}
}

// textsOf returns the texts of the last n lines.
func textsOf(lines []fb2text.Line, n int) []string {
	var texts []string
	for _, l := range lines[max(len(lines)-n, 0):] {
		texts = append(texts, l.Text)
	}
	return texts
}
