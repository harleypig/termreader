package epub

import (
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// A block in a table cell after one with text begins its line with the
// cell's separator, "| " (#160), drawn by the display since #190: the text
// holds none, and the cell's text is marked as a cell from its start, so
// what lands in it lands on its text: an id on the block, an id on an
// element in it, and a link that begins with the text. Red if the mark is
// dropped (the line is drawn "B."), if a separator is written into the
// text again, or if an offset at the start of the line counts one (the
// links to b would land past "B").
func TestCellSeparatorBeforeABlock(t *testing.T) {
	data := testsupport.Bodies(t, plainMetadata, `<table><tr><td>A</td><td><p id="b">B. <span id="c">C</span></p></td><td><p><a href="#b">D</a></p></td></tr></table>`+
		`<p><a href="#b">to b</a> <a href="#c">to c</a></p>`)
	const want = "section\nparagraph |A|\nparagraph || B. C|\nparagraph || D|\nparagraph |to b to c|"
	if got := boxLines(t, data); got != want {
		t.Fatalf("lines:\n%s\nwant:\n%s", got, want)
	}
	_, lines := mustParse(t, data)
	if got, want := epubLinks(lines[3]), "D>#b@2:0"; lines[3].Text != "D" || got != want {
		t.Errorf("the text of the cell %q, links %s; want %q, %s", lines[3].Text, got, "D", want)
	}
	if got, want := epubLinks(lines[4]), "to b>#b@2:0 to c>#c@2:3"; got != want {
		t.Errorf("links %s, want %s", got, want)
	}
	if l := lines[3].Links[0]; l.Start != 0 {
		t.Errorf("the link in the cell begins at %d, want 0", l.Start)
	}
}
