//go:build terminal

package termtest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/app"
)

// Going to a percentage of the book in a real terminal (issue #283): % and
// a digit open the entry line in the bottom line of the frame, Enter and %
// go there, a number that cannot be gone to is refused in the bottom line,
// Escape leaves without moving, and the place gone to is saved.
//
// The book is longBook, 120 paragraphs: a line each at 80 columns, two at
// 27.

// percentTop is the line going to tenths/10 percent of a book of total
// lines puts at the top, worked out here and not taken from the program:
// the first line whose percent, as the title shows it, is that or more;
// never past the last position.
func percentTop(tenths, total, last int) int {
	line := (tenths*total+999)/1000 - 1
	return min(max(line, 0), last)
}

// At 80x24: % and Enter, a digit and %, 0 and 100, a decimal, a number
// above 100, anything but a number, an empty line and Escape; and the
// place saved at the end.
//
// Goes red if % or a digit opens no entry line, if the line gone to is not
// the one whose percent is the number typed (the title would show another
// figure), if a refused number moves the place or says nothing, if Escape
// moves it, or if the place gone to is not saved.
func TestReaderPercent(t *testing.T) {
	r := openReader(t, longBook(), readerOptions{})
	total, last := len(r.Lines), r.LastPage()

	r.Press("%")
	waitBottomLine(r.Session, "╚", "go to ")
	r.Type("25")
	r.Press("Enter")
	at := percentTop(250, total, last)
	r.WaitAt(at)
	r.WaitTitle("[25%]")

	// a digit opens the line with itself typed, and % goes there
	r.Press("6")
	waitBottomLine(r.Session, "╚", "go to 6")
	r.Type("0%")
	at = percentTop(600, total, last)
	r.WaitAt(at)

	// refused: the place stays and the bottom line says why
	r.Press("%")
	r.Type("150")
	r.Press("Enter")
	waitBottomLine(r.Session, "╚", "more than 100%: 150 - a number from 0 to 100")
	r.WaitAt(at)

	r.Press("%")
	r.Type("abc")
	r.Press("Enter")
	waitBottomLine(r.Session, "╚", "not a percentage: abc")
	r.WaitAt(at)

	r.Press("%")
	r.Press("Enter")
	waitBottomLine(r.Session, "╚", "no percentage typed")
	r.WaitAt(at)

	// Escape leaves the line without moving
	r.Press("1")
	r.Press("Escape")
	waitBottomLine(r.Session, "╚", app.KeyHint(app.ViewReader))
	r.WaitAt(at)

	// 100 is the last position, and 0 the first line
	r.Press("%")
	r.Type("100")
	r.Press("Enter")
	r.WaitAt(last)
	r.Press("0", "Enter")
	r.WaitAt(0)

	r.Press("%")
	r.Type("37.5")
	r.Press("Enter")
	at = percentTop(375, total, last)
	r.WaitAt(at)

	if code := r.Quit(); code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if _, saved, got := r.LastFile(); saved != at || got != total {
		t.Errorf("saved position = %d/%d, want %d/%d", saved, got, at, total)
	}
}

// In the smallest terminal, 27x17, where a paragraph of longBook takes two
// rows, and at 200x24, with two pages: the title shows the percent typed,
// a refused number leaves it and says so in the bottom line as far as it
// fits, and the place saved is the line gone to. With two pages the line
// is at the top of the left page.
//
// Goes red if the line gone to does not show the percent typed at either
// size, if a refused number moves the place, or if the saved place is
// another line.
func TestReaderPercentSmallAndTwoPages(t *testing.T) {
	for _, size := range [][2]int{{app.MinTerminalWidth, app.MinTerminalHeight}, {200, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			dir := t.TempDir()
			s := Start(t, Options{Cols: size[0], Rows: size[1], Dir: dir}, longBookFile(t, dir))
			s.WaitTitle("[0%]")

			s.Press("%")
			s.Type("40")
			s.Press("Enter")
			s.WaitTitle("[40%]")
			if size[0] == 200 {
				// 40% of 120 lines is line 48, counted from 1
				s.waitFor("line 48 at the top of the left page", func(screen []string) bool {
					return strings.HasPrefix(screen[1], "║  Paragraph 048 ")
				})
			}

			s.Press("%")
			s.Type("101")
			s.Press("Enter")
			waitBottomLine(s, "╚", "more than 100%")
			s.WaitTitle("[40%]")

			// at 75% the two pages would show the last line, and 100%
			s.Press("6", "0", "%")
			s.WaitTitle("[60%]")

			if code := s.Quit(); code != 0 {
				t.Errorf("exit code = %d, want 0", code)
			}
			if _, saved, total := s.LastFile(); (saved+1)*100/total != 60 || saved > 0 && saved*100/total >= 60 {
				t.Errorf("saved position = %d/%d, want the first line at 60%%", saved, total)
			}
		})
	}
}
