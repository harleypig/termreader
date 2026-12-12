package epub

import (
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// The boxes read a stylesheet as the form does (#190): a class as written,
// and no stylesheet linked for print. The classes of a tool's author's
// note stay matched in any letter case.

// Falsifier: a class matched in any letter case.
func TestBoxClassAsWritten(t *testing.T) {
	for _, c := range []struct {
		class, css string
		want       string
	}{
		{"Note", ".Note { border: 1px solid }", boxedTwo},
		{"Note", ".note { border: 1px solid }", plainTwo},
		{"note", ".Note { border: 1px solid }", plainTwo},
	} {
		html := strings.Replace(twoParagraphs, `class="n"`, `class="`+c.class+`"`, 1)
		if got := boxLines(t, styledBook(t, c.css, html)); got != c.want {
			t.Errorf("class %q, %q:\n%s\nwant\n%s", c.class, c.css, got, c.want)
		}
	}
}

// Falsifier: a stylesheet linked with media="print" read for the boxes.
func TestBoxPrintSheet(t *testing.T) {
	for media, want := range map[string]string{"print": plainTwo, "screen": boxedTwo, "": boxedTwo} {
		doc := strings.Replace(testsupport.Stylesheet(testsupport.XHTML("", twoParagraphs), "style.css"),
			`href="style.css"`, `href="style.css" media="`+media+`"`, 1)
		data := testsupport.OEBPS(t, testsupport.PackageOf(plainMetadata, "ch1.xhtml"),
			testsupport.Text("ch1.xhtml", doc), testsupport.Text("style.css", ".n { border: 1px solid }"))
		if got := boxLines(t, data); got != want {
			t.Errorf("media %q:\n%s\nwant\n%s", media, got, want)
		}
	}
}

// At-rules the form does not read are looked into only so deep: past
// maxUndoDepth any hidden block could be shown.
//
// Falsifier: the nesting followed without a bound.
func TestUndoDepthBound(t *testing.T) {
	deep := strings.Repeat("@supports (q: 1) { ", 1000) + ".h { display: block }" + strings.Repeat(" }", 1000)
	sheet := parseFormSheet(deep, "deep")
	if !sheet.undoAny || len(sheet.undo) != 0 {
		t.Errorf("undoAny %v, %d rules, want any and none read", sheet.undoAny, len(sheet.undo))
	}
	shallow := parseFormSheet("@supports (q: 1) { .h { display: block } }", "shallow")
	if shallow.undoAny || len(shallow.undo) != 1 {
		t.Errorf("shallow: undoAny %v, %d rules, want one rule", shallow.undoAny, len(shallow.undo))
	}
}
