package app

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// sampleBook is the path of the sample book, which TestMain writes before
// the tests run and removes after them: one file for every test, as a kept
// file was, so a test that opens it twice opens the same path.
var sampleBook string

// sampleFB2 is the sample book (#129): Jane Doe's Sample Book, sf, in
// English, number 1 of the series Samples, and one section, Chapter One,
// of a paragraph that wraps at any width, a paragraph with an emphasised
// and a strong word, an empty line and a last paragraph. checkSampleInfo
// says what a reader gives of its description.
//
// Each element begins a line of its own, so the file has the lines of the
// kept book it replaces: the tests that cut it name the line a cut is on
// (TestAddBooksNoBookOrDamaged).
func sampleFB2() []byte {
	nl := "\n"
	return testsupport.FictionBook(
		testsupport.Elem("description", nl, testsupport.Elem("title-info", nl,
			testsupport.Elem("genre", "sf"), nl,
			testsupport.Elem("author", nl, testsupport.Elem("first-name", "Jane"), nl, testsupport.Elem("last-name", "Doe"), nl), nl,
			testsupport.Elem("book-title", "Sample Book"), nl,
			testsupport.Elem("lang", "en"), nl,
			testsupport.Sequence("Samples", "1"), nl), nl),
		testsupport.FB2Body("", nl, testsupport.FB2Section("", nl,
			testsupport.Elem("title", nl, testsupport.Elem("p", "Chapter One"), nl), nl,
			testsupport.Elem("p", "The quick brown fox jumps over the lazy dog, and then keeps running through the forest until the paragraph is long enough to need wrapping at any sensible terminal width."), nl,
			testsupport.Elem("p", "A second paragraph with ", testsupport.Elem("emphasis", "emphasised"), " and ", testsupport.Elem("strong", "strong"), " words."), nl,
			testsupport.Elem("empty-line"), nl,
			testsupport.Elem("p", "Final paragraph."), nl), nl),
	)
}

// TestMain writes the sample book into a directory of its own and removes
// that directory when the tests are done, so a run leaves the temporary
// directory as it found it.
func TestMain(m *testing.M) {
	os.Exit(runWithSample(m))
}

func runWithSample(m *testing.M) int {
	dir, err := os.MkdirTemp("", "termreader-app-sample-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "sample book:", err)
		return 1
	}
	defer os.RemoveAll(dir)

	sampleBook = filepath.Join(dir, "sample.fb2")
	if err := os.WriteFile(sampleBook, sampleFB2(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "sample book:", err)
		return 1
	}
	return m.Run()
}
