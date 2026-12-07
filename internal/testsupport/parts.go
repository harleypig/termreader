package testsupport

import (
	"strings"
	"testing"
)

// Two parts for a test that builds a book around a Book of its own (#129):
// the title an FB2 book may have at the top of its body, and the content of
// an EPUB document made of one section, for a test that writes the rest of
// the archive itself.

// FB2WithBodyTitle returns b as an FB2 book in UTF-8 whose body begins with
// title, before its first section: the title of the body that FB2 allows,
// which a reader gives as a line of the book and no entry of its contents.
func FB2WithBodyTitle(tb testing.TB, b Book, title string) []byte {
	tb.Helper()
	text := FB2Text(b, "UTF-8")
	const body = "<body>\n"
	if !strings.Contains(text, body) {
		tb.Fatalf("FB2WithBodyTitle: the book has no %q", body)
	}
	return []byte(strings.Replace(text, body, body+"<title><p>"+xmlEscaper.Replace(title)+"</p></title>\n", 1))
}

// SectionXHTML returns s as the content of the body of an EPUB document, as
// EPUBFiles writes a section: its title as <h1>, its paragraphs, and each
// section inside it in a <div> with a heading one level down.
func SectionXHTML(s Section) string {
	var w strings.Builder
	epubSection(&w, s, 1, "")
	return w.String()
}
