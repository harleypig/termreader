package epub

import (
	"errors"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// A damaged book's notice quotes the name of the missing or damaged
// document to as much of its start as fits in fb2text.MaxQuoted columns,
// as every message quotes a name (#160): a book can name a document with a
// name of any length, and the notice would be longer than the screen. The
// error keeps the name whole for a caller that asks for it.
//
// Goes red if the message quotes the name whole, or if the error's Name is
// cut too.
func TestALongDocumentNameIsCutInTheMessage(t *testing.T) {
	long := strings.Repeat("chapter-", 30) + "end.xhtml"
	metadata := testsupport.OPFMetadata(testsupport.SampleBook(t, testsupport.Latin))
	book := testsupport.OEBPS(t, testsupport.PackageOf(metadata, "ch1.xhtml", long),
		testsupport.Text("ch1.xhtml", testsupport.XHTML("", "<p>One.</p>")))

	_, lines, err := ParseBook(testsupport.TempFile(t, "book.epub", book), true)
	var missing *MissingFileError
	if !errors.As(err, &missing) || len(lines) == 0 {
		t.Fatalf("error %v, lines %v; want a MissingFileError and the first document", err, lines)
	}
	if missing.Name != long {
		t.Errorf("Name %q, want the whole name %q", missing.Name, long)
	}
	if want := "the book is damaged: the EPUB lacks the document " + fb2text.Shortened(long); err.Error() != want {
		t.Errorf("message\n%q\nwant\n%q", err, want)
	}

	// A document that is there and damaged is named the same way.
	if got, want := damaged(long, fb2text.ErrTooLarge).Error(),
		"the book is damaged: "+fb2text.Shortened(long)+": it is too large"; got != want {
		t.Errorf("message\n%q\nwant\n%q", got, want)
	}
}
