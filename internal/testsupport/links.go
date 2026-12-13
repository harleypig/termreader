package testsupport

import (
	"fmt"
	"strings"
	"testing"
)

// Books with links of every kind the reader follows (#289), FB2 and EPUB,
// for the tests of following a link and going back. Their first screen
// holds a footnote mark, a link out of the book and links to other places;
// filler paragraphs of "Filler paragraph N." put the targets screens away.

// LinkTexts are the texts of the links of the books of LinksFB2 and
// LinksEPUB, by what each does, in the order they are read in the first
// two paragraphs. Neither book has all of them: FB2 has no hidden part and
// no lost part of a document.
const (
	// LinkNote leads to the note "Note one says this.", which has a link
	// LinkBack to the paragraph of the mark.
	LinkNote = "1"
	LinkBack = "Back"
	// LinkSite leads out of the book, to LinkSiteAddress.
	LinkSite        = "site"
	LinkSiteAddress = "https://example.org/page"
	// LinkChapter leads to the second chapter (FB2) or the document of the
	// notes (EPUB).
	LinkChapter = "the next part"
	// LinkNowhere leads to no place the book has.
	LinkNowhere = "no place"
	// LinkLost leads to a fragment that is in no element of its EPUB
	// document, LinkHidden to a paragraph its style hides.
	LinkLost   = "a lost part"
	LinkHidden = "a hidden part"
)

// The texts the targets of the links begin with.
const (
	LinkedNote    = "Note one says this."
	LinkedMark    = "A mark"
	LinkedChapter = "Chapter Two"
	LinkedNotes   = "Notes"
)

// filler returns n paragraphs "Filler paragraph 1." and on, each made by
// paragraph.
func filler(n int, paragraph func(text string) string) string {
	var w strings.Builder
	for i := range n {
		w.WriteString(paragraph(fmt.Sprintf("Filler paragraph %d.", i+1)))
	}
	return w.String()
}

// LinksFB2 returns an FB2 book of two chapters, each of fill filler
// paragraphs after its first, and a body of notes. The first paragraph has
// the mark LinkNote of a note and LinkSite; the second LinkChapter and
// LinkNowhere. The note has LinkBack.
func LinksFB2(fill int) []byte {
	p := func(text string) string { return Elem("p", text) }
	description := Elem("description", Elem("title-info",
		Elem("author", Elem("last-name", "Doe")), Elem("book-title", "Links")))
	return FictionBook(description,
		FB2Body("",
			FB2Section("",
				Elem("title", p("Chapter One")),
				`<p id="m1">`+LinkedMark+NoteLink("n1", LinkNote)+" and a "+Link(LinkSiteAddress, LinkSite)+".</p>",
				p("See "+Link("#c2", LinkChapter)+" and "+Link("#nowhere", LinkNowhere)+"."),
				filler(fill, p)),
			FB2Section("c2", Elem("title", p(LinkedChapter)), p("The second chapter."), filler(fill, p))),
		FB2Body("notes",
			FB2Section("n1", p(LinkedNote), p(Link("#m1", LinkBack)))),
	)
}

// LinksEPUB returns an EPUB book of two documents: the text, with fill
// filler paragraphs after its first two, and the notes, with fill filler
// paragraphs before the note. The first paragraph has the mark LinkNote and
// LinkSite; the second LinkChapter (the document of the notes), LinkLost,
// LinkNowhere (a document the book does not have) and LinkHidden, whose
// paragraph follows, hidden by the book's stylesheet. The note has LinkBack.
func LinksEPUB(tb testing.TB, fill int) []byte {
	tb.Helper()
	p := func(text string) string { return "<p>" + text + "</p>\n" }
	a := func(href, text string) string { return `<a href="` + href + `">` + text + "</a>" }
	text := "<h1>Chapter One</h1>\n" +
		`<p id="m1">` + LinkedMark + `<a role="doc-noteref" href="ch2.xhtml#n1">` + LinkNote + "</a> and a " + a(LinkSiteAddress, LinkSite) + ".</p>\n" +
		p("See "+a("ch2.xhtml", LinkChapter)+", "+a("ch2.xhtml#lost", LinkLost)+", "+a("outside.xhtml#x", LinkNowhere)+" and "+a("#hid", LinkHidden)+".") +
		`<p id="hid" class="gone">Hidden text.</p>` + "\n" +
		filler(fill, p)
	notes := "<h1>" + LinkedNotes + "</h1>\n" + filler(fill, p) +
		`<p id="n1">` + LinkedNote + " " + a("ch1.xhtml#m1", LinkBack) + "</p>\n"
	files := BodiesFiles(OPFMetadata(Book{Title: "Links", Authors: []Author{{Last: "Doe"}}}), text, notes)
	for i := range files {
		if files[i].Name == "OEBPS/ch1.xhtml" {
			files[i].Content = []byte(Stylesheet(string(files[i].Content), "links.css"))
		}
	}
	files = append(files, Text("OEBPS/links.css", ".gone { display: none; }\n"))
	return ZipFiles(tb, files)
}
