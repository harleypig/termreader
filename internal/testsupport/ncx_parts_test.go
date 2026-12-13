package testsupport_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/epub"
	"github.com/harleypig/termreader/internal/testsupport"
)

// What the EPUB reader makes of a table of contents written with the parts
// of ncx_parts.go, so that an NCX made of them is the table it reads as.
// The book has no navigation document, so the NCX is the only table the
// reader can find, and a label holds the characters XML escapes.
//
// Goes red if PackageWithNCX leaves the NCX out of the manifest (no table
// at all) or reads the documents in another order; if NavPoint drops the
// #fragment of its src (the inner entry lands on the first line of its
// document, not on "Middle."), writes its inner points after itself rather
// than inside (the inner entry at depth 1), or leaves its label or id
// unescaped (no XML, no table); or if NCX loses a point. The spine's toc
// attribute is not checked: this reader finds the NCX by its media type
// without it, so dropping it stays green.
func TestNCXParts(t *testing.T) {
	const odd = `Inside "<&>"`
	ncx := testsupport.NCX("T",
		testsupport.NavPoint("p1", "One", "a.xhtml",
			testsupport.NavPoint(`p"2`, odd, "a.xhtml#mid")),
		testsupport.NavPoint("p3", "Two", "b.xhtml"))
	data := testsupport.OEBPS(t,
		testsupport.PackageWithNCX(`<dc:title>T</dc:title>`, "toc.ncx", "a.xhtml", "b.xhtml"),
		testsupport.Text("toc.ncx", ncx),
		testsupport.Text("a.xhtml", testsupport.XHTML("", `<p>Start.</p><p>More.</p><p id="mid">Middle.</p>`)),
		testsupport.Text("b.xhtml", testsupport.XHTML("", `<p>Second.</p>`)))

	_, lines, entries, err := epub.ParseContents(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("the book of the parts is not read: %v\n%s", err, ncx)
	}

	var texts []string
	for _, l := range lines {
		if l.Text != "" {
			texts = append(texts, l.Text)
		}
	}
	if got, want := strings.Join(texts, " "), "Start. More. Middle. Second."; got != want {
		t.Errorf("the documents read as %q, want %q", got, want)
	}

	want := []struct {
		title string
		depth int
		text  string
	}{
		{"One", 1, "Start."},
		{odd, 2, "Middle."},
		{"Two", 1, "Second."},
	}
	if len(entries) != len(want) {
		t.Fatalf("%d entries %+v, want %d\n%s", len(entries), entries, len(want), ncx)
	}
	for i, w := range want {
		e := entries[i]
		if e.Title != w.title || e.Depth != w.depth || e.Line >= len(lines) || lines[e.Line].Text != w.text {
			t.Errorf("entry %d = %+v, want %q at depth %d on the line %q", i, e, w.title, w.depth, w.text)
		}
	}
}
