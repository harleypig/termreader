package fb2text

import (
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// An element with an id and no text after a paragraph that holds only
// non-breaking spaces is an empty line, which is no line with text: the
// element lands at the beginning of the next line with text, as the EPUB
// reader has it, not at the character it would have had in the empty one
// (#160).
func TestIDAfterOnlyNonBreakingSpacesLandsAtTheNextLine(t *testing.T) {
	for _, tc := range []struct{ name, para string }{
		{"one", " " + `<a id="e"/>`},
		{"three", "   " + `<a id="e"/>`},
		{"spaces around", "     " + `<a id="e"/>` + " "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			book := testsupport.FictionBook(testsupport.Elem("description"),
				testsupport.FB2Body("", testsupport.FB2Section("",
					testsupport.Elem("p", testsupport.Link("#e", "Go")),
					testsupport.Elem("p", tc.para),
					testsupport.Elem("p", "Next."),
				)))
			_, lines, err := ParseBook(testsupport.TempFile(t, "book.fb2", book), true)
			if err != nil {
				t.Fatal(err)
			}
			// the first line is the beginning of the section
			if len(lines) != 4 || lines[2].Kind != EmptyLine || lines[3].Text != "Next." {
				t.Fatalf("lines %v", lines)
			}
			if len(lines[1].Links) != 1 {
				t.Fatalf("links %v", lines[1].Links)
			}
			l := lines[1].Links[0]
			if want := (Place{Line: 3, Offset: 0}); !l.Lands || l.Target != want {
				t.Errorf("the link lands %v at %+v, want at %+v", l.Lands, l.Target, want)
			}
		})
	}
}
