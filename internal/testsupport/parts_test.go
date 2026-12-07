package testsupport_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/harleypig/termreader/internal/epub"
	"github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// What the readers give of the two parts of parts.go, so that a test that
// uses one gets the book it describes. The book has a title with the three
// characters XML escapes, so an unescaped part is no XML at all.
//
// FB2WithBodyTitle goes red if the title is left out, put anywhere but
// before the first section (inside a section it would be a section title
// and an entry of the contents), not escaped, or if anything else of the
// book changes. SectionXHTML goes red if it writes a section other than
// EPUBFiles does: a book of one section read through it must give exactly
// the lines and the contents EPUB gives.
func TestParts(t *testing.T) {
	book := testsupport.Book{
		Title:    "Parts",
		Authors:  []testsupport.Author{{First: "Jane", Last: "Doe"}},
		Language: "en",
		Sections: []testsupport.Section{{
			Title:      "Chapter <One> & \"more\"",
			Paragraphs: []string{"A " + testsupport.Em("first") + " paragraph.", "A second paragraph."},
			Sections:   []testsupport.Section{{Title: "Inner", Paragraphs: []string{"Inside."}}},
		}},
	}
	dir := t.TempDir()

	t.Run("FB2WithBodyTitle", func(t *testing.T) {
		const heading = "Heading <of> the & \"body\""
		plain := testsupport.WriteFile(t, filepath.Join(dir, "plain.fb2"), testsupport.FB2(t, book))
		headed := testsupport.WriteFile(t, filepath.Join(dir, "headed.fb2"), testsupport.FB2WithBodyTitle(t, book, heading))

		infoPlain, linesPlain, entriesPlain, err := fb2text.ParseBookContents(plain)
		if err != nil {
			t.Fatal(err)
		}
		info, lines, entries, err := fb2text.ParseBookContents(headed)
		if err != nil {
			t.Fatalf("the book with a body title is not read: %v", err)
		}
		if len(lines) == 0 || lines[0].Kind != fb2text.Title || lines[0].Text != heading {
			t.Fatalf("first line = %+v, want the title %q", lines[:min(len(lines), 1)], heading)
		}
		if !reflect.DeepEqual(lines[1:], linesPlain) {
			t.Errorf("after the title the lines are\n%+v\nwant those of the book without one\n%+v", lines[1:], linesPlain)
		}
		if !reflect.DeepEqual(info, infoPlain) {
			t.Errorf("description = %+v, want %+v", info, infoPlain)
		}
		// The contents count from the first line of the book, so the body
		// title moves each entry down a line and adds none.
		if len(entries) != len(entriesPlain) {
			t.Fatalf("contents = %+v, want the %d entries of the book without a body title", entries, len(entriesPlain))
		}
		for i, e := range entries {
			if want := entriesPlain[i]; e.Title != want.Title || e.Depth != want.Depth || e.Line != want.Line+1 {
				t.Errorf("entry %d = %+v, want %+v a line further down", i, e, want)
			}
		}
	})

	t.Run("SectionXHTML", func(t *testing.T) {
		whole := testsupport.WriteFile(t, filepath.Join(dir, "whole.epub"), testsupport.EPUB(t, book))
		parts := testsupport.WriteFile(t, filepath.Join(dir, "parts.epub"),
			testsupport.Bodies(t, testsupport.OPFMetadata(book), testsupport.SectionXHTML(book.Sections[0])))

		_, want, wantEntries, err := epub.ParseBookContents(whole)
		if err != nil {
			t.Fatal(err)
		}
		_, got, gotEntries, err := epub.ParseBookContents(parts)
		if err != nil {
			t.Fatalf("the document of SectionXHTML is not read: %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("lines through SectionXHTML\n%+v\nwant those of EPUB\n%+v", got, want)
		}
		// The reader counts heading levels from the highest one in the
		// book, so a section written a level down reads the same: the
		// document itself must be the one EPUBFiles writes.
		files := testsupport.EPUBFiles(t, book)
		if doc := testsupport.XHTML(book.Sections[0].Title, testsupport.SectionXHTML(book.Sections[0])); string(files[3].Content) != doc {
			t.Errorf("%s through SectionXHTML is\n%s\nwant\n%s", files[3].Name, doc, files[3].Content)
		}
		if !reflect.DeepEqual(gotEntries, wantEntries) {
			t.Errorf("contents through SectionXHTML\n%+v\nwant those of EPUB\n%+v", gotEntries, wantEntries)
		}
	})
}
