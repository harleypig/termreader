package testsupport_test

import (
	"path/filepath"
	"testing"

	"github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// What the FB2 reader gives of a book made of the parts of fb2_parts.go, so
// that a book written element by element is the book it reads as. Every
// attribute a part writes holds the characters XML escapes, so an
// unescaped one is no XML at all and the book is not read.
//
// Each check goes red when its part writes another element or attribute
// than it says: FictionBook without the description or a body (the reader
// takes no element by its namespace, so a missing one goes unseen), Elem with white space around its content (a space in the text),
// FB2Section without its id (the note link lands nowhere), FB2Body without
// its name (the note is not a note), Sequence without its number,
// NoteLink without type="note" or with another
// href, Link with a "#", Image with another href than PictureBinary's id
// (a picture with nothing to show), Style without its name, CDATA as text
// (its < and & are no XML) and an empty CDATA that adds a space.
func TestFB2Parts(t *testing.T) {
	e := testsupport.Elem
	const odd = `"Odd" <&> name`
	book := testsupport.FictionBook(
		e("description",
			e("title-info",
				e("genre", "prose"),
				e("author", e("first-name", "Jane"), e("last-name", "Doe")),
				e("book-title", "Parts"),
				e("lang", "en"),
				testsupport.Sequence(odd, "4", testsupport.Sequence("Inner", "1")),
			),
		),
		testsupport.FB2Body("",
			testsupport.FB2Section("",
				e("title", e("p", "One")),
				e("p", "A", testsupport.NoteLink("n1", "[1]"), " and ", testsupport.Link("http://example.com/?a=1&b=2", "a site"), "."),
				e("empty-line"),
				e("p", "Pic", testsupport.Image("pic.png"), " here."),
				e("p", testsupport.Style(odd, "la", "lorem"), " noth", testsupport.CDATA(""), "ing ", testsupport.CDATA("a < b && c"), "."),
			),
		),
		testsupport.FB2Body("notes", testsupport.FB2Section("n1", e("p", "The note."))),
		testsupport.PictureBinary("pic.png"),
	)
	path := testsupport.WriteFile(t, filepath.Join(t.TempDir(), "parts.fb2"), book)

	info, lines, err := fb2text.ParseBook(path, true)
	if err != nil {
		t.Fatalf("the book of the parts is not read: %v\n%s", err, book)
	}
	if info.Title != "Parts" || info.FirstName != "Jane" || info.LastName != "Doe" || info.Sequence != odd || info.SequenceNumber != "4" {
		t.Errorf("description = %+v, want the book Parts by Jane Doe, number 4 of %q", info, odd)
	}

	var texts []string
	for _, l := range lines {
		texts = append(texts, l.Kind.String()+" "+l.Text)
	}
	want := []string{
		fb2text.SectionStart.String() + " ",
		fb2text.Title.String() + " One",
		fb2text.Paragraph.String() + " A[1] and a site.",
		fb2text.EmptyLine.String() + " ",
		fb2text.Paragraph.String() + " Pic here.",
		fb2text.Paragraph.String() + " lorem nothing a < b && c.",
		fb2text.SectionStart.String() + " ",
		fb2text.Paragraph.String() + " The note.",
	}
	if len(texts) != len(want) {
		t.Fatalf("lines\n%q\nwant\n%q", texts, want)
	}
	for i := range want {
		if texts[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, texts[i], want[i])
		}
	}

	links := lines[2].Links
	if len(links) != 2 {
		t.Fatalf("links of %q = %+v, want a note and a site", lines[2].Text, links)
	}
	if l := links[0]; l.Href != "#n1" || !l.Note || !l.Lands {
		t.Errorf("the note link = %+v, want a note to #n1 that lands", l)
	}
	if l := links[1]; l.Href != "http://example.com/?a=1&b=2" || l.Note {
		t.Errorf("the link = %+v, want one to the site that is no note", l)
	}
	if lines[7].Note != "n1" {
		t.Errorf("the line of the note says note %q, want n1", lines[7].Note)
	}

	if p := lines[4].Pictures; len(p) != 1 || p[0].Ref != "#pic.png" {
		t.Errorf("pictures of %q = %+v, want #pic.png", lines[4].Text, p)
	}

	var styled []string
	for _, m := range lines[5].Marks {
		if m.Kind == fb2text.Styled {
			styled = append(styled, m.Name+": "+lines[5].Text[m.Start:m.End])
		}
	}
	if len(styled) != 1 || styled[0] != odd+": lorem" {
		t.Errorf("styled parts = %q, want %q", styled, odd+": lorem")
	}
}

// The markup of the parts, where how it is written matters to the text: no
// part adds white space, an element without content is empty, and an
// attribute that is empty is not written.
func TestFB2PartsMarkup(t *testing.T) {
	tests := []struct{ got, want string }{
		{testsupport.Elem("p", "a", testsupport.Elem("strong", "b"), "c"), "<p>a<strong>b</strong>c</p>"},
		{testsupport.Elem("empty-line"), "<empty-line/>"},
		{testsupport.FB2Section("", "x"), "<section>x</section>"},
		{testsupport.FB2Body(""), "<body/>"},
		{testsupport.Sequence("S", ""), `<sequence name="S"/>`},
		{testsupport.Style("s", "", "t"), `<style name="s">t</style>`},
		{testsupport.CDATA(""), "<![CDATA[]]>"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("got %s, want %s", tt.got, tt.want)
		}
	}
}
