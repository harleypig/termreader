package epub

import (
	"fmt"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// When the work of finding boxes by the stylesheets reaches its bound, the
// boxes stop in the middle of the book; the list of what was passed over -
// which -show-passed-over and -styles tell - says so once, at the document
// where it stopped (#160). A book whose boxes are all found says nothing
// of it.
//
// Goes red if the bound is reached and the list does not say so, says so
// more than once, or names another document; or if a book that stays
// within it is said to have reached it.
func TestBoxWorkSpentIsPassedOver(t *testing.T) {
	const paragraphs = 10000
	book := func(css string) string {
		body := strings.Repeat(`<p class="a">x</p>`, paragraphs)
		files := []testsupport.File{
			testsupport.Text("ch1.xhtml", testsupport.XHTML("", "<p>Before.</p>")),
			testsupport.Text("ch2.xhtml", testsupport.Stylesheet(testsupport.XHTML("", body), "style.css")),
			testsupport.Text("ch3.xhtml", testsupport.Stylesheet(testsupport.XHTML("", body), "style.css")),
			testsupport.Text("style.css", css),
		}
		metadata := "<dc:title>Spent</dc:title>"
		data := testsupport.OEBPS(t, testsupport.PackageOf(metadata, "ch1.xhtml", "ch2.xhtml", "ch3.xhtml"), files...)
		return testsupport.TempFile(t, "spent.epub", data)
	}
	// the books whose last line is in a box
	var boxes []string
	told := func(path string) []string {
		t.Helper()
		_, lines, table, err := ParseBookStyles(path)
		if err != nil {
			t.Fatal(err)
		}
		if lines[len(lines)-1].Box != 0 {
			boxes = append(boxes, path)
		}
		var found []string
		for _, p := range table.PassedOver {
			if strings.Contains(p.Why, "finding boxes") {
				found = append(found, p.What)
			}
		}
		return found
	}

	hostile := strings.Repeat(`.a{border:1px solid}`, maxStyleSize/20)
	if got := told(book(hostile)); len(got) != 1 || got[0] != "OEBPS/ch2.xhtml" {
		t.Errorf("past the bound the list says %q; want it once, of OEBPS/ch2.xhtml", got)
	}

	var ordinary strings.Builder
	for i := range 300 {
		fmt.Fprintf(&ordinary, ".calibre%d { margin: 0 0 0 %dpx; border-top: 0 }\n", i, i)
	}
	ordinary.WriteString(".a { border: 1px solid }\n")
	within := book(ordinary.String())
	if got := told(within); len(got) != 0 {
		t.Errorf("within the bound the list says %q", got)
	}
	// the test needs the boxes to stop in the one and not in the other
	if len(boxes) != 1 || boxes[0] != within {
		t.Fatalf("the last line is in a box in %d of the books; the test needs it in the ordinary one only", len(boxes))
	}
}
