package epub

import (
	"fmt"
	"testing"

	"github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// What stands after a run of ordinary and non-breaking spaces, a link's
// target or a picture, has its place counted past every space of the run
// that is in the text, in both readers (#292).
//
// Falsifier: the run counted as one character, as only its ordinary or only
// its non-breaking spaces, as the book writes it before white space is made
// single, or in bytes, of which a non-breaking space has two.
func TestPlacesAfterAMixedRunOfSpaces(t *testing.T) {
	const n = "\u00a0"
	for _, c := range []struct {
		before, text string
		// at is the character of text that the "b" after before is
		at int
	}{
		{"a" + n + " ", "a" + n + " b", 3},
		{"a " + n, "a " + n + "b", 3},
		{"a" + n + " " + n, "a" + n + " " + n + "b", 4},
		{"a \n " + n + n + "  " + n + " ", "a " + n + n + " " + n + " b", 7},
	} {
		t.Run(fmt.Sprintf("%q", c.before), func(t *testing.T) {
			fb2 := testsupport.FictionBook("", testsupport.FB2Body("", testsupport.FB2Section("",
				`<p>`+c.before+`<strong id="t">b</strong></p>`,
				`<p>`+c.before+`<image l:href="#p.png"/>b</p>`,
				`<p><a l:href="#t">go</a></p>`)))
			_, fb2Lines, err := fb2text.ParseBook(testsupport.TempFile(t, "book.fb2", fb2), true)
			if err != nil {
				t.Fatal(err)
			}
			_, epubLines := mustParse(t, testsupport.Bodies(t, plainMetadata,
				`<p>`+c.before+`<b id="t">b</b></p>`+
					`<p>`+c.before+`<img src="p.png"/>b</p>`+
					`<p><a href="#t">go</a></p>`))

			for name, lines := range map[string][]fb2text.Line{"FB2": fb2Lines, "EPUB": epubLines} {
				if len(lines) < 3 {
					t.Fatalf("%s: lines %v", name, lines)
				}
				target := len(lines) - 3
				withTarget, withPicture, withLink := lines[target], lines[target+1], lines[target+2]
				if withTarget.Text != c.text || withPicture.Text != c.text {
					t.Errorf("%s: texts %q and %q, want %q", name, withTarget.Text, withPicture.Text, c.text)
				}
				want := fmt.Sprintf("go>#t@%d:%d", target, c.at)
				if got := epubLinks(withLink); got != want {
					t.Errorf("%s: link %s, want %s", name, got, want)
				}
				if p := withPicture.Pictures; len(p) != 1 || p[0].Place != fb2text.InLine || p[0].At != c.at {
					t.Errorf("%s: pictures %+v, want one in the line at %d", name, p, c.at)
				}
			}
		})
	}
}
