//go:build terminal

package termtest

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// A book whose file ends in the middle of its text is shown up to there, and
// says so where the text ends and again after the program has ended (issue
// #117).
func TestDamagedBookSaysSo(t *testing.T) {
	dir := t.TempDir()
	text := TestdataText(t, "english.fb2")
	cut := text[:strings.Index(text, "Averyvery")+5]
	book := testsupport.WriteFile(t, filepath.Join(dir, "cut.fb2"), []byte(cut))
	// The parser names the line the file ends on, counted from the file
	// rather than pinned: it moves with how the sample book is laid out.
	syntaxError := "XML syntax error on line " + strconv.Itoa(strings.Count(cut, "\n")+1)

	s := Start(t, Options{Dir: dir}, book)
	s.WaitFor("Short.")
	// End shows the last page, with the notice above the marker of the
	// end, which is waited for so that the screen below is the one at the
	// end. The last line is on the screen: the title shows 100%.
	s.Press("End")
	s.WaitFor(endMarker)
	s.WaitTitle("[100%]")
	screen := s.WaitFor("*** The book is damaged and its text ends here: " + syntaxError + ":")
	if joined := strings.Join(screen, "\n"); !strings.Contains(joined, "unexpected EOF ***") || !strings.Contains(joined, endMarker) {
		t.Errorf("the end of the text is not the notice and the marker:\n%s", joined)
	}

	// The message is not lost when the screen is given back. The book was
	// shown, so it is no failure: the exit code is 0.
	if code := s.Quit(); code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	want := "termreader: the book " + book + " is damaged and its text ends early: " + syntaxError + ": unexpected EOF\n"
	if got := s.Stderr(); got != want {
		t.Errorf("standard error = %q, want %q", got, want)
	}
}
