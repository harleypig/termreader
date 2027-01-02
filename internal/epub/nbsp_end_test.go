package epub

import (
	"slices"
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

// Wherever a non-breaking space stands in a paragraph, at its beginning,
// beside a space or after its last word, both readers hand on the same text
// and show the same row, with none after the last word (#292).
//
// Falsifier: the EPUB reader leaving out those at the beginning or beside a
// space, as it did, or a row keeping those with a space between them at the
// end.
func TestBothReadersNonBreakingSpacesAlike(t *testing.T) {
	const n = "\u00a0"
	for _, c := range []struct{ para, text, row string }{
		{n + "a b", n + "a b", "  " + n + "a b"},
		{n + " a", n + " a", "  " + n + " a"},
		{" " + n + "  " + n + "a", n + " " + n + "a", "  " + n + " " + n + "a"},
		{"a" + n + " b", "a" + n + " b", "  a" + n + " b"},
		{"a " + n + " b", "a " + n + " b", "  a " + n + " b"},
		{"a " + n, "a " + n, "  a"},
		{"a" + n + " ", "a" + n, "  a"},
		{"a" + n + " " + n, "a" + n + " " + n, "  a"},
		{"a " + n + " " + n + n + " ", "a " + n + " " + n + n, "  a"},
	} {
		fb2 := testsupport.FictionBook("", testsupport.FB2Body("", testsupport.FB2Section("", testsupport.Elem("p", c.para))))
		_, fb2Lines, err := fb2text.ParseBook(testsupport.TempFile(t, "book.fb2", fb2), true)
		if err != nil {
			t.Fatal(err)
		}
		_, epubLines := mustParse(t, testsupport.Bodies(t, plainMetadata, "<p>"+c.para+"</p>"))
		for name, lines := range map[string][]fb2text.Line{"FB2": fb2Lines, "EPUB": epubLines} {
			if got := textsOf(lines, 1); got[0] != c.text {
				t.Errorf("%q: %s has the text %q, want %q", c.para, name, got[0], c.text)
			}
			rows, err := fb2text.FormatBook(lines, 40, false)
			if err != nil {
				t.Fatal(err)
			}
			if got := rows[len(rows)-1]; got != c.row {
				t.Errorf("%q: %s shows %q, want %q", c.para, name, got, c.row)
			}
		}
	}
}

// A line kept as the book writes it (white-space) breaks where it is
// written, the non-breaking spaces that set in the next one kept (#292).
//
// Falsifier: the break noted at another space of the gap than the line
// break, or the non-breaking spaces dropped beside it.
func TestKeptLineBreaksBesideNonBreakingSpaces(t *testing.T) {
	const n = "\u00a0"
	lines, table := styledForm(t, styledBook(t, "p { white-space: pre-wrap }", "<p>a"+n+" \n"+n+n+"b\n"+n+"\nc</p>"))
	last := len(lines) - 1
	want := "a" + n + " " + n + n + "b " + n + " c"
	if lines[last].Text != want {
		t.Fatalf("text %q, want %q", lines[last].Text, want)
	}
	var got []string
	at := 0
	for _, b := range table.Lines[last].Breaks {
		got, at = append(got, want[at:b]), b
	}
	got = append(got, want[at:])
	if wantParts := []string{"a" + n, " " + n + n + "b", " " + n, " c"}; !slices.Equal(got, wantParts) {
		t.Errorf("broken into %q, want %q", got, wantParts)
	}
}
