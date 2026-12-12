package tui

import (
	"fmt"
	"strings"
	"testing"
)

// Walking a whole book with a page key forward shows every row of text on
// some screen (#220): the rounding passes over rows of space only, so the
// screens one press apart leave no row of text between them. Checked for
// Page Down, half a page down and a click in the bottom band, and for Page
// Up, b, Ctrl+B, half a page up and a click in the top band walking back,
// with one and two pages, at an odd and an even
// height, and with one, two and three rows of space between paragraphs, in
// a book whose paragraphs take one, two or three rows, so that the rounding
// meets runs of space it lands in the middle of.
//
// Goes red if Page Down or a click rounds on past a row of text (it rounds
// by more than the space, or on again from a row of text): seen red with
// the rounding taken one row further, at 40x24 with two rows of space. The
// half pages keep half a screen of the one before, so a rounding wrong by a
// row or two leaves them green; they are walked to hold them to the same
// bar should their step ever grow.
//
// The back keys go red if they round back by two or more rows of space:
// that moves the bottom of the screen up past the one row a page keeps from
// the screen before, so a row of text above the old top is on neither
// screen (seen red at 27x17 with two rows of space before PageTarget
// rounded forward there instead).
func TestPageKeysShowEveryRow(t *testing.T) {
	paragraphs := make([]string, 90)
	for i := range paragraphs {
		paragraphs[i] = fmt.Sprintf("Paragraph %02d %s", i+1, strings.Repeat("goes on for a while. ", i%3*2))
	}
	keys := []struct {
		name string
		down bool
		move func(s *shown)
	}{
		{"PageDown", true, func(s *shown) { s.press("PageDown") }},
		{"d", true, func(s *shown) { s.press("d") }},
		{"a click in the bottom band", true, func(s *shown) { s.click(0, 10, s.display.height) }},
		{"u", false, func(s *shown) { s.press("u") }},
		{"PageUp", false, func(s *shown) { s.press("PageUp") }},
		{"b", false, func(s *shown) { s.press("b") }},
		{"Ctrl+B", false, func(s *shown) { s.press("C-b") }},
		{"a click in the top band", false, func(s *shown) { s.click(0, 10, 1) }},
	}
	walked := 0
	for _, size := range []struct {
		cols, rows int
		pages      string
	}{{27, 17, "one"}, {40, 24, "one"}, {40, 25, "one"}, {200, 25, "two"}} {
		for space := 1; space <= 3; space++ {
			for _, k := range keys {
				name := fmt.Sprintf("%dx%d %s pages, space %d, %s", size.cols, size.rows, size.pages, space, k.name)
				walked++
				t.Run(name, func(t *testing.T) {
					s := openBook(t, bookOptions{cols: size.cols, rows: size.rows, book: paragraphsBook(paragraphs...),
						conf: fmt.Sprintf("readerParagraphSpace = %d\nreaderPages = %s\n", space, size.pages)})
					walkShowsEveryRow(t, s, k.down, k.move)
				})
			}
		}
	}
	// the floor: every size, space and key above was walked
	if walked != 4*3*8 {
		t.Errorf("walked %d books, want %d", walked, 4*3*8)
	}
}

// walkShowsEveryRow presses a key from the first line (down) or the last
// position until the reader stops moving, and fails the test for the first
// row of text that was on none of the screens it showed.
func walkShowsEveryRow(t *testing.T, s *shown, down bool, move func(s *shown)) {
	t.Helper()
	if !down {
		s.press("End")
	}

	shown, lines := s.display.shownRows(), s.display.book.lines
	seen := make([]bool, lines)
	see := func() {
		for i := s.display.book.top; i < min(s.display.book.top+shown, lines); i++ {
			seen[i] = true
		}
	}

	see()
	for presses := 0; ; presses++ {
		from := s.display.book.top
		move(s)
		if s.display.book.top == from {
			break
		}

		see()
		if presses > lines {
			t.Fatal("the key never stops")
		}
	}

	for i, ok := range seen {
		if !ok && !isSpaceRow(s, i) {
			t.Errorf("line %d, a row of text, is on no screen", i)
			break
		}
	}
}
