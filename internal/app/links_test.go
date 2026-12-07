package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// Links shown with their address in the reader (#193): which links show
// it, and that a place, a search and the table of contents are the same
// with readerLinks on and off, while the copy key copies the addresses.

// linksParagraph is a paragraph with a link that leads out of the book, one
// whose text is its address, a link to a note and one with an odd scheme.
const linksParagraph = `Visit <a l:href="https://example.org/a/page">the site</a> or <a l:href="https://x.example">https://x.example</a>, read the note<a l:href="#n1" type="note">1</a> and do not run <a l:href="javascript:alert(1)">this</a> at all, or <a l:href="mailto:me@example.org">write</a> to me.`

// linksBook writes an FB2 book with linksParagraph between two long
// paragraphs and a note, and returns the name of its file.
func linksBook(t *testing.T) string {
	t.Helper()
	long := strings.Repeat("Some words of the book that fill a few rows of the reader. ", 6)
	content := `<?xml version="1.0" encoding="UTF-8"?>
<FictionBook xmlns="http://www.gribuser.ru/xml/fictionbook/2.0" xmlns:l="http://www.w3.org/1999/xlink">
<description><title-info><author><last-name>Doe</last-name></author><book-title>Links</book-title></title-info></description>
<body><section><title><p>Chapter <a l:href="https://t.example">One</a></p></title>
<p>` + long + `</p>
<p>` + linksParagraph + `</p>
<p>` + long + `</p>
</section></body>
<body name="notes"><section id="n1"><title><p>1</p></title><p>The note.</p></section></body></FictionBook>
`
	path := filepath.Join(t.TempDir(), "links.fb2")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// linksSession shows the book at path in a reader width characters wide
// and rows rows high, with readerLinks as links says.
func linksSession(t *testing.T, path string, width, rows int, links bool) *Session {
	t.Helper()
	_, confDir := newTestSession(t)
	s := sessionIn(t, confDir, false)
	s.conf.Links = links
	book, err := ReadBook(s.ChooseBook(path))
	if err != nil {
		t.Fatalf("ReadBook: %v", err)
	}
	if _, err := s.Start(book, width, rows); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return s
}

// joined returns the texts of all rows, joined by a newline.
func joined(s *Session) string {
	return strings.Join(texts(s.lines), "\n")
}

func TestOutward(t *testing.T) {
	for href, want := range map[string]bool{
		"https://example.org": true, "http://x": true, "mailto:me@example.org": true,
		"javascript:alert(1)": true, "ftp+x.y-z:abc": true, "TEL:123": true,
		"#n1": false, "notes.xhtml#n1": false, "ch1.xhtml": false, "": false,
		":x": false, "1http://x": false, "a b:c": false, "../x:y/z": false, "https": false,
	} {
		if got := outward(href); got != want {
			t.Errorf("outward(%q) = %v, want %v", href, got, want)
		}
	}
}

// Which links of a line show their address, and how it is written.
func TestLinksShownOfALine(t *testing.T) {
	text := "a site, https://x.example, a note, odd, " + "esc and none"
	at := func(part string) fbutils.Span {
		k := strings.Index(text, part)
		return fbutils.Span{Start: k, End: k + len(part)}
	}
	book := &Book{parsed: []fbutils.Line{{Kind: fbutils.Paragraph, Text: text, Links: []fbutils.Link{
		{Span: at("a site"), Href: "https://example.org"},
		{Span: at("https://x.example"), Href: "https://x.example"},
		{Span: at("a note"), Href: "#n1", Note: true, Lands: true},
		{Span: at("odd"), Href: "javascript:void(0)"},
		{Span: at("esc"), Href: "https://e.example/\x1b[31mred\u009b2J\u00ad"},
		{Span: fbutils.Span{Start: 3, End: 3}, Href: "https://empty.example"},
	}}}}
	got := book.linksShown(0)
	want := []string{"https://example.org", "javascript:void(0)", "https://e.example/[31mred2J"}
	if len(got) != len(want) {
		t.Fatalf("links shown %+v, want addresses %q", got, want)
	}
	for i, l := range got {
		if l.Href != want[i] {
			t.Errorf("link %d shows %q, want %q", i, l.Href, want[i])
		}
	}
	if book.linksShown(-1) != nil || book.linksShown(1) != nil {
		t.Error("a line outside the book has links shown")
	}
}

// With readerLinks on an FB2 book shows a link out of the book as
// [text](address), and a link inside it, or one whose text is its address,
// as its text; off, it shows the text alone, as before.
func TestLinksShownInAnFB2Book(t *testing.T) {
	path := linksBook(t)
	on := joined(linksSession(t, path, 200, 20, true))
	for _, want := range []string{
		"[the site](https://example.org/a/page)", "or https://x.example,", "the note1 and",
		"[this](javascript:alert(1))", "[write](mailto:me@example.org)", "Chapter [One](https://t.example)",
	} {
		if !strings.Contains(on, want) {
			t.Errorf("with links shown the rows lack %q:\n%s", want, on)
		}
	}
	off := joined(linksSession(t, path, 200, 20, false))
	if strings.ContainsAny(off, "[]") || !strings.Contains(off, "Visit the site or https://x.example,") {
		t.Errorf("with links hidden the rows are not the text alone:\n%s", off)
	}
}

// An EPUB book's links show the same way.
func TestLinksShownInAnEPUBBook(t *testing.T) {
	path := writeEPUB(t, "links.epub",
		`<h1>One</h1><p>See <a href="https://example.org/x">the page</a> and <a href="ch2.xhtml#p">the next</a>.</p>`,
		`<h1 id="p">Two</h1><p>End.</p>`)
	on := joined(linksSession(t, path, 120, 20, true))
	if !strings.Contains(on, "See [the page](https://example.org/x) and the next.") {
		t.Errorf("rows with links shown:\n%s", on)
	}
}

// The place, a search and copying with links on and off. A place taken
// from every row at the top with links shown opens on a row that shows
// the same word with them hidden, and the other way round; turning them on
// or off keeps the place; a search finds the book's text, never the
// address, at the same place either way; the copy key copies the
// addresses with links shown and not with them hidden.
func TestLinksShownKeepPlacesSearchAndCopy(t *testing.T) {
	path := linksBook(t)
	for _, width := range []int{fbutils.MinWidth, 23, 37, 60} {
		on := linksSession(t, path, width, 10, true)
		off := linksSession(t, path, width, 10, false)
		if len(on.lines) <= len(off.lines) {
			t.Fatalf("width %d: %d rows with links shown, %d hidden", width, len(on.lines), len(off.lines))
		}
		for _, pair := range [][2]*Session{{on, off}, {off, on}} {
			from, to := pair[0], pair[1]
			for top := range from.lines {
				place := from.rowPlace(top)
				k := fbutils.RowOf(to.lines, place.Paragraph, place.Offset)
				if got := to.rowPlace(k); got.Paragraph != place.Paragraph || got.Offset > place.Offset {
					t.Errorf("width %d: place %+v opens at %+v", width, place, got)
				}
			}
		}

		// turning links on and off holds the place
		off.position = len(off.lines) / 2
		off.place = off.rowPlace(off.position)
		place, hidden := off.place, len(off.lines)
		off.ToggleLinks(width)
		if len(off.lines) != len(on.lines) || len(off.lines) == hidden {
			t.Errorf("width %d: l made %d rows of %d, want %d", width, len(off.lines), hidden, len(on.lines))
		}
		if !off.conf.Links || off.place != place || off.rowPlace(off.position).Paragraph != place.Paragraph {
			t.Errorf("width %d: l moved the place from %+v to row %d %+v", width, place, off.position, off.rowPlace(off.position))
		}
		off.ToggleLinks(width)
		if off.conf.Links || off.place != place {
			t.Errorf("width %d: l again moved the place from %+v to %+v", width, place, off.place)
		}

		for _, text := range []string{"example.org", "mailto"} {
			if r := on.Search(text, false, 0); r.Outcome != SearchNotFound {
				t.Errorf("width %d: a search for %q found the address: %+v", width, text, r)
			}
		}
		hitOn, hitOff := on.Search("write", false, 0), off.Search("write", false, 0)
		if hitOn.Outcome != SearchFound || hitOff.Outcome != SearchFound ||
			on.rowPlace(hitOn.Line).Paragraph != off.rowPlace(hitOff.Line).Paragraph {
			t.Errorf("width %d: search hits %+v and %+v differ", width, hitOn, hitOff)
		}
		marks := on.SearchMarks(hitOn.Line, 1)
		row := []rune(on.lines[hitOn.Line].Text)
		var marked strings.Builder
		for k, m := range marks[0] {
			if m {
				marked.WriteRune(row[k])
			}
		}
		if marked.String() != "write" {
			t.Errorf("width %d: the search marks %q in %q, want write", width, marked.String(), string(row))
		}

		all := on.ScreenText(0, len(on.lines))
		want := "Visit [the site](https://example.org/a/page) or https://x.example, read the note1 and do not run [this](javascript:alert(1)) at all, or [write](mailto:me@example.org) to me."
		if !strings.Contains(all, "\n"+want+"\n") {
			t.Errorf("width %d: copied with links shown:\n%s\nwant the line %q", width, all, want)
		}
		if plain := off.ScreenText(0, len(off.lines)); strings.Contains(plain, "](") {
			t.Errorf("width %d: copied with links hidden holds an address:\n%s", width, plain)
		}
	}
}

// A match on both sides of a link's address is marked on the book's text
// and spaces, and not on the address between them.
func TestLinksShownSearchMarks(t *testing.T) {
	s := linksSession(t, linksBook(t), 200, 20, true)
	r := s.Search("site or", false, 0)
	if r.Outcome != SearchFound {
		t.Fatalf("search: %+v", r)
	}
	row := []rune(s.lines[r.Line].Text)
	var marked strings.Builder
	for k, m := range s.SearchMarks(r.Line, 1)[0] {
		if m {
			marked.WriteRune(row[k])
		}
	}
	if marked.String() != "site or" {
		t.Errorf("the search marks %q in %q, want %q", marked.String(), string(row), "site or")
	}
}

// The table of contents goes to the same line of the book with links shown
// and hidden.
func TestLinksShownContents(t *testing.T) {
	path := linksBook(t)
	on := linksSession(t, path, 30, 10, true)
	off := linksSession(t, path, 30, 10, false)
	if len(on.Contents()) == 0 || len(on.Contents()) != len(off.Contents()) {
		t.Fatalf("contents %d and %d entries", len(on.Contents()), len(off.Contents()))
	}
	for i := range on.Contents() {
		on.GoToEntry(i)
		off.GoToEntry(i)
		if a, b := on.rowPlace(on.position), off.rowPlace(off.position); a.Paragraph != b.Paragraph || a.Offset != b.Offset {
			t.Errorf("entry %d: at %+v with links shown, %+v hidden", i, a, b)
		}
	}
	if !strings.Contains(joined(on), "[One](https://t.example)") || strings.Contains(joined(off), "[") {
		t.Errorf("the title with links shown and hidden:\n%s\n%s", joined(on), joined(off))
	}
}
