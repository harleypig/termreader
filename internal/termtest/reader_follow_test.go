//go:build terminal

package termtest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/app"
	"github.com/harleypig/termreader/internal/testsupport"
)

// Following a link of the book in a real terminal (issue #289): Tab
// chooses a link on the screen, Enter follows it, Backspace goes back, and
// the bottom line says what could not be done. The books are those of
// testsupport.LinksFB2 and LinksEPUB, whose first screen holds a footnote
// mark and a link out of the book.

// screenHas tells whether a row of the screen holds text.
func screenHas(text string) func(screen []string) bool {
	return func(screen []string) bool {
		for _, row := range screen {
			if strings.Contains(row, text) {
				return true
			}
		}
		return false
	}
}

// In FB2 and EPUB, at 80x24, at 27x17 and at 200x24 with two pages: the
// note's mark leads to the note and Backspace back to the mark; the link
// out of the book shows its address and does not move; with no link on the
// screen Tab says so; and the place a link went to is saved.
//
// Goes red if Enter does not show the note, if Backspace does not come back
// to the mark, if the link out moves or is silent, if Tab with no link is
// silent, or if the place gone to is not saved.
func TestReaderFollowLinks(t *testing.T) {
	sizes := [][2]int{{80, 24}, {app.MinTerminalWidth, app.MinTerminalHeight}, {200, 24}}
	for _, format := range []string{"fb2", "epub"} {
		for _, size := range sizes {
			t.Run(fmt.Sprintf("%s/%dx%d", format, size[0], size[1]), func(t *testing.T) {
				dir := t.TempDir()
				data := testsupport.LinksFB2(60)
				if format == "epub" {
					data = testsupport.LinksEPUB(t, 60)
				}
				book := testsupport.WriteFile(t, filepath.Join(dir, "links."+format), data)
				s := Start(t, Options{Cols: size[0], Rows: size[1], Dir: dir}, book)
				s.waitFor("the mark", screenHas(testsupport.LinkedMark))

				s.Press("Tab", "Enter")
				s.waitFor("the note", screenHas(testsupport.LinkedNote))
				s.Press("BSpace")
				s.waitFor("the mark again", screenHas(testsupport.LinkedMark))
				s.WaitTitle("[")

				s.Press("Tab", "Tab", "Enter")
				waitBottomLine(s, "╚", "a link out of")
				s.waitFor("no move", screenHas(testsupport.LinkedMark))

				s.Press("PageDown", "Tab")
				waitBottomLine(s, "╚", app.NoticeNoLink)

				s.Press("Home", "Tab", "Enter")
				s.waitFor("the note", screenHas(testsupport.LinkedNote))
				if code := s.Quit(); code != 0 {
					t.Errorf("exit code = %d, want 0", code)
				}
				if _, saved, total := s.LastFile(); saved == 0 || saved >= total {
					t.Errorf("saved position = %d/%d, want the note's screen", saved, total)
				}
			})
		}
	}
}
