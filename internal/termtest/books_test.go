//go:build terminal

package termtest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// The books these tests write, built from a testsupport.Book when a test
// runs (#129), so that a test says what its book is. The two sample books,
// english.fb2 and platform-russian.fb2, are the books of the golden files
// of internal/fb2text, built in internal/testsupport (sampleFB2Book).

// fb2File writes b as a UTF-8 FB2 book called name into dir and returns its
// path.
func fb2File(t *testing.T, dir, name string, b testsupport.Book) string {
	t.Helper()
	return testsupport.WriteFile(t, filepath.Join(dir, name), testsupport.FB2(t, b))
}

// fb2FileHeaded is fb2File with heading as the title of the body, above
// the first section (testsupport.FB2WithBodyTitle): a line of the book
// that is no entry of its contents.
func fb2FileHeaded(t *testing.T, dir, name, heading string, b testsupport.Book) string {
	t.Helper()
	return testsupport.WriteFile(t, filepath.Join(dir, name), testsupport.FB2WithBodyTitle(t, b, heading))
}

// oneSection is a book in English of one author, first and last name, and
// the paragraphs, in one section without a title. An author with neither
// name is no author: the book names none.
func oneSection(first, last, title string, paragraphs ...string) testsupport.Book {
	var authors []testsupport.Author
	if first != "" || last != "" {
		authors = []testsupport.Author{{First: first, Last: last}}
	}
	return testsupport.Book{
		Title: title, Authors: authors, Genre: "prose", Language: "en",
		Sections: []testsupport.Section{{Paragraphs: paragraphs}},
	}
}

// longBook is a book of longSampleLines paragraphs "Paragraph NNN of the
// long book.", each short enough to be one line at any width the tests
// use, so that line n of the text is paragraph n+1 and the tests of moving
// through a book can count lines without formatting it.
func longBook() testsupport.Book {
	paragraphs := make([]string, longSampleLines)
	for i := range paragraphs {
		paragraphs[i] = fmt.Sprintf("Paragraph %03d of the long book.", i+1)
	}
	return oneSection("Jane", "Doe", "The Long Sample", paragraphs...)
}

// lastNameBook is a book of one paragraph whose author has a last name and
// no first name.
func lastNameBook() testsupport.Book {
	return oneSection("", "Voltaire", "A Book By One Name",
		"The only paragraph of a book whose author has no first name.")
}

// cyrillicBook is a book of two paragraphs whose names and text are all in
// Cyrillic letters.
func cyrillicBook() testsupport.Book {
	return oneSection("Лев", "Толстой", "Война и мир",
		"Первая строка книги.", "Вторая строка книги.")
}

// longBookFile writes longBook into dir as reader-long.fb2 and returns its
// path.
func longBookFile(t *testing.T, dir string) string {
	t.Helper()
	return fb2File(t, dir, "reader-long.fb2", longBook())
}
