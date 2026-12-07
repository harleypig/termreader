package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// Links shown in rows that are indented, centred or set to the right, and
// addresses with spaces (#193, the tester's findings on #265).

// indentedLinksBook writes an FB2 book with a link in an epigraph, in a
// subtitle and in a poem's author, and one whose address has spaces, and
// returns the name of its file.
func indentedLinksBook(t *testing.T) string {
	t.Helper()
	content := `<?xml version="1.0" encoding="UTF-8"?>
<FictionBook xmlns="http://www.gribuser.ru/xml/fictionbook/2.0" xmlns:l="http://www.w3.org/1999/xlink">
<description><title-info><book-title>E</book-title></title-info></description>
<body><section><epigraph><p>An epigraph with <a l:href="https://epi.example/long/path">a link</a> in it.</p></epigraph>
<p>Text.</p>
<subtitle>A subtitle with <a l:href="https://sub.example/long/path">a link</a> in it</subtitle>
<poem><stanza><v>A verse</v></stanza><text-author>An author with <a l:href="https://au.example/long/path">a link</a> in it</text-author></poem>
<p>Spaces in <a l:href="https://sp.example/a b  c d e f g h">an address</a> are kept as they are.</p>
</section></body></FictionBook>`
	path := filepath.Join(t.TempDir(), "e.fb2")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// The copy key copies a link of an indented, centred or right-set line
// whose address is broken over rows as the book's text with [ and
// ](address) put in, and nothing else, and an address with spaces as it
// is written; a search's marks on such a row sit on the book's text.
func TestLinksShownCopyIndentedAddress(t *testing.T) {
	path := indentedLinksBook(t)
	wants := []string{
		"An epigraph with [a link](https://epi.example/long/path) in it.",
		"A subtitle with [a link](https://sub.example/long/path) in it",
		"An author with [a link](https://au.example/long/path) in it",
		"Spaces in [an address](https://sp.example/a b  c d e f g h) are kept as they are.",
	}
	for width := fbutils.MinWidth; width <= 80; width++ {
		for _, justify := range []bool{false, true} {
			s := linksSession(t, path, width, 20, true)
			if justify {
				conf := s.conf
				conf.Justify = true
				s.Configure(&conf, width)
			}
			got := s.ScreenText(0, len(s.lines))
			for _, want := range wants {
				if !strings.Contains(got, want) {
					t.Errorf("width %d justify %v: copied\n%s\nwant the line %q", width, justify, got, want)
				}
			}

			for _, find := range []string{"in it.", "epigraph with a", "subtitle with a link in", "author with a link in"} {
				r := s.Search(find, false, -1)
				if r.Outcome != SearchFound {
					t.Fatalf("width %d: no match for %q", width, find)
				}
				if got := markedText(s, r.Line, find); got != strings.ReplaceAll(find, " ", "") {
					t.Errorf("width %d justify %v: the search for %q marks %q", width, justify, find, got)
				}
			}
		}
	}
}

// markedText returns the characters the search marks in the rows of the
// line of the book row is in, from row on, without spaces.
func markedText(s *Session, row int, find string) string {
	var out strings.Builder
	marks := s.SearchMarks(row, len(find))
	for k, m := range marks {
		if s.lines[row+k].Line != s.lines[row].Line {
			break
		}
		text := []rune(s.lines[row+k].Text)
		for c, on := range m {
			if on && text[c] != ' ' {
				out.WriteRune(text[c])
			}
		}
	}
	return out.String()
}

// The rows show an address character for character: with the added
// characters left out they are the book's text, and the added ones joined
// across rows are [ and ](address) as handed in, its spaces too.
func TestLinksShownAddressWithSpacesKept(t *testing.T) {
	text := "Spaces in an address are kept, and   so is the text."
	href := "https://sp.example/a b  c   d e f g h i j k l"
	k := strings.Index(text, "an address")
	lines := []fbutils.Line{{Kind: fbutils.Paragraph, Text: text, Links: []fbutils.Link{
		{Span: fbutils.Span{Start: k, End: k + len("an address")}, Href: href},
	}}}
	for width := fbutils.MinWidth; width <= 80; width++ {
		for _, justify := range []bool{false, true} {
			rows, err := fbutils.FormatLayout(lines, fbutils.Layout{
				Width: width, Justify: justify, Links: func(int) []fbutils.Link { return lines[0].Links },
			})
			if err != nil {
				t.Fatal(err)
			}
			var added, book strings.Builder
			for _, r := range rows {
				shown := []rune(r.Text)
				for c, ch := range rowChars(r, []rune(text)) {
					if ch == addedChar {
						added.WriteRune(shown[c])
					} else if shown[c] != ' ' {
						book.WriteRune(shown[c])
					}
				}
			}
			if want := strings.ReplaceAll(text, " ", ""); book.String() != want {
				t.Errorf("width %d justify %v: the book's text %q, want %q", width, justify, book.String(), want)
			}
			if want := "[](" + href + ")"; added.String() != want {
				t.Errorf("width %d justify %v: added %q, want %q", width, justify, added.String(), want)
			}
		}
	}
}

// l, l from a top row that is not inside an address comes back to it.
// From one inside an address it opens on the row that holds the character
// just after the address, the last row of the address: every row inside
// it begins at that place, and RowOf gives the last row that begins at a
// place, which a search for the text after a link needs (#193, a default
// taken).
func TestLinksShownPlaceAfterALink(t *testing.T) {
	long := "https://long.example/" + strings.Repeat("a", 5000)
	content := `<?xml version="1.0" encoding="UTF-8"?>
<FictionBook xmlns="http://www.gribuser.ru/xml/fictionbook/2.0" xmlns:l="http://www.w3.org/1999/xlink">
<description><title-info><book-title>L</book-title></title-info></description>
<body><section><p>` + strings.Repeat("Words before the link. ", 20) + `See <a l:href="` + long + `">the link</a> and words after it. ` +
		strings.Repeat("More words after. ", 40) + `</p></section></body></FictionBook>`
	path := filepath.Join(t.TempDir(), "l.fb2")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	const width = 25
	s := linksSession(t, path, width, 15, true)

	// every row inside the address: l, l opens on its last row
	end := -1
	for i, r := range s.lines {
		if strings.Contains(r.Text, "link](") {
			end = i
		}
	}
	if end < 0 {
		t.Fatal("no row holds the end of the link's text")
	}
	inside := 0
	for top := end + 1; top < len(s.lines) && s.rowPlace(top).Offset == s.rowPlace(end+1).Offset; top++ {
		inside++
	}
	if inside < 150 {
		t.Fatalf("%d rows inside the address, want the 5,000 characters broken over more", inside)
	}
	for _, top := range []int{end + 1, end + inside/2, end + inside} {
		s.position = top
		s.place = s.rowPlace(top)
		s.ToggleLinks(width)
		s.ToggleLinks(width)
		if s.position != end+inside {
			t.Errorf("from row %d inside the address, l, l opens on row %d, want %d", top, s.position, end+inside)
		}
	}

	// every other row comes back to itself
	for top := range s.lines {
		if top > end && top <= end+inside {
			continue
		}
		s.position = top
		s.place = s.rowPlace(top)
		s.ToggleLinks(width)
		s.ToggleLinks(width)
		if s.position != top {
			t.Fatalf("from row %d %q, l, l opens on row %d %q", top, s.lines[top].Text, s.position, s.lines[s.position].Text)
		}
	}
}
