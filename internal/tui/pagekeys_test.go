package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// A page key never leaves a row of space at the top of the reader (#220).

// pagedBook is a reader to press page keys in, and what each key is.
type pagedBook struct {
	name string
	open func(t *testing.T) *shown
}

// pagedBooks are the readers the tests below press keys in: a book of
// one-row paragraphs, so every other row is space, at 80x24 with one row of
// space and with two, with two pages, in the smallest terminal, and a box
// of such paragraphs that begins the book.
func pagedBooks() []pagedBook {
	spaced := func(cols, rows, space int, more string) func(t *testing.T) *shown {
		return func(t *testing.T) *shown {
			return openBook(t, bookOptions{cols: cols, rows: rows,
				conf: fmt.Sprintf("readerParagraphSpace = %d\nreaderMargin = 0\n%s", space, more)})
		}
	}
	return []pagedBook{
		{"80x24", spaced(80, 24, 1, "readerPages = one\n")},
		// 23 rows of text: a page of 22 is no multiple of the 3 rows of a
		// paragraph and its space, so some presses round
		{"80x25, two rows of space", spaced(80, 25, 2, "readerPages = one\n")},
		{"two pages", spaced(200, 24, 1, "readerPages = two\n")},
		{"27x17", spaced(27, 17, 1, "")},
		{"a box at the top", func(t *testing.T) *shown {
			return openBoxBook(t, bookOptions{conf: "readerPages = one\nreaderParagraphSpace = 1\nreaderMargin = 0\n"},
				boxNote(boxParagraphs("Note", 30)...)+strings.Join(wrapP(boxParagraphs("After", 30)), ""))
		}},
	}
}

// wrapP returns each paragraph as an EPUB <p>.
func wrapP(paragraphs []string) []string {
	out := make([]string, len(paragraphs))
	for i, p := range paragraphs {
		out[i] = "<p>" + p + "</p>"
	}
	return out
}

// isSpaceRow tells whether line of the book as the session formats it is a
// row of space between two paragraphs.
func isSpaceRow(s *shown, line int) bool {
	f := s.session.BookRow(line).Frame
	return f == fb2text.Space || f == fb2text.FrameSpace
}

// checkPaged checks one press of a key that moves by step rows, down for
// step above 0: the top is a row of text, and every row it moved past step
// is space, so no text is skipped. Moving on, the key moved at least step
// rows unless it was stopped by the end of the book. Moving back it may
// stop short of step, where going back would have lost a row of text
// (TestPageKeysShowEveryRow checks that), but then only over space.
func checkPaged(t *testing.T, s *shown, key string, from, step int) {
	t.Helper()
	top := s.display.book.top
	if isSpaceRow(s, top) {
		t.Errorf("%s from line %d: the top is line %d, a row of space", key, from, top)
	}
	want := from + step
	switch {
	case step > 0 && want >= s.display.lastPageTop(), step < 0 && want <= 0:
		// stopped by an end, which is checked by the caller
	case step < 0 && top > want:
		for line := want; line < top; line++ {
			if !isSpaceRow(s, line) {
				t.Errorf("%s from line %d went to line %d, short of %d rows over text at line %d", key, from, top, -step, line)
				break
			}
		}
	case step > 0 && top < want:
		t.Errorf("%s from line %d went to line %d, less than %d rows", key, from, top, step)
	default:
		lo, hi := min(want, top), max(want, top)
		for line := lo; line < hi; line++ {
			if step > 0 && !isSpaceRow(s, line) || step < 0 && !isSpaceRow(s, line+1) {
				t.Errorf("%s from line %d went to line %d, past text at line %d", key, from, top, line)
				break
			}
		}
	}
}

// Every page key lands on a row of text, moving on and moving back, at
// every size, with one page and two, and with a box at the top: Page Down
// and Page Up, the half pages, and a click in the band of a page turn.
//
// Goes red if a page key moves by its rows without rounding (a space row at
// the top), rounds the wrong way (moves less than its rows), or rounds over
// a row of text.
func TestPageKeysLandOnText(t *testing.T) {
	for _, b := range pagedBooks() {
		t.Run(b.name, func(t *testing.T) {
			keys := []struct {
				down, up string
				step     func(d display) int
			}{
				{"PageDown", "PageUp", func(d display) int { return d.page() }},
				{"d", "u", func(d display) int { return d.halfPage() }},
			}
			for _, k := range keys {
				s := b.open(t)
				step, last := k.step(s.display), s.display.lastPageTop()
				rounded := false
				for presses := 0; ; presses++ {
					from := s.display.book.top
					s.press(k.down)
					checkPaged(t, s, k.down, from, step)
					rounded = rounded || s.display.book.top > from+step && from+step < last
					if s.display.book.top == from {
						break
					}
					if presses > s.display.book.lines {
						t.Fatalf("%s never stops", k.down)
					}
				}
				if !rounded && k.down == "PageDown" {
					t.Errorf("%s never landed where it had to round: the test does not test", k.down)
				}
				for s.display.book.top > 0 {
					from := s.display.book.top
					s.press(k.up)
					checkPaged(t, s, k.up, from, -step)
					if s.display.book.top == from {
						t.Fatalf("%s from line %d does not move", k.up, from)
					}
				}
			}

			// a click in the bottom band turns a page as Page Down does
			s := b.open(t)
			for range 3 {
				from := s.display.book.top
				s.click(0, 10, s.display.height) // the mouse counts rows from 1
				checkPaged(t, s, "a click", from, s.display.page())
			}
		})
	}
}

// The line keys and the wheel move by rows, as before: they stop on a row
// of space.
//
// Goes red if the rounding of the page keys reaches the line keys.
func TestLineKeysStopOnSpace(t *testing.T) {
	s := openBook(t, bookOptions{conf: "readerPages = one\nreaderParagraphSpace = 1\nreaderMargin = 0\n"})
	s.press("Down")
	if top := s.display.book.top; top != 1 || !isSpaceRow(s, top) {
		t.Errorf("Down from the first line went to line %d, want the row of space at 1", top)
	}
	s.press("Home")
	s.send(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if top := s.display.book.top; top != 3 || !isSpaceRow(s, top) {
		t.Errorf("the wheel went to line %d, want the row of space at 3", top)
	}
}

// Page Down then Page Up comes back where Page Down did not round. Where
// it rounded by k rows, Page Up goes back a page from there, to the row k
// below the place Page Down left, or to the row of text before it where
// that is space: in a book of one-row paragraphs that is the place left,
// and in one of longer paragraphs it can be a row of the same paragraph
// below it.
//
// Goes red if Page Up rounds forward, or Page Down back.
func TestPageDownThenUp(t *testing.T) {
	long := make([]string, 60)
	for i := range long {
		long[i] = fmt.Sprintf("Paragraph %02d %s", i+1, strings.Repeat("is long enough to take three rows. ", 6))
	}
	for _, tt := range []struct {
		name  string
		book  testsupport.Book
		exact bool
	}{
		{"one-row paragraphs", longSample(), true},
		{"long paragraphs", paragraphsBook(long...), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := openBook(t, bookOptions{book: tt.book, conf: "readerPages = one\nreaderParagraphSpace = 1\nreaderMargin = 0\n"})
			page := s.display.page()
			for range 8 {
				from := s.display.book.top
				s.press("PageDown")
				moved := s.display.book.top - from
				s.press("PageUp")
				back := s.display.book.top
				want := from + moved - page
				for isSpaceRow(s, want) {
					want--
				}
				if back != want {
					t.Errorf("Page Down from %d moved %d and Page Up came back to %d, want %d", from, moved, back, want)
				}
				if tt.exact && back != from {
					t.Errorf("Page Down from %d and Page Up came back to %d", from, back)
				}
				s.press("PageDown")
			}
		})
	}
}

// Page Down, Page Up, Page Down settles where a back key rounds forward
// rather than lose a row of text (two rows of space): from every place Page
// Down reaches, one Page Up and Page Down comes back to the same top or to
// one at most the space below it, and a second goes nowhere new. The counter
// never goes up on a Page Up.
//
// Goes red if the back key's forward rounding makes the pair drift on down
// the book, or if the counter runs backwards.
func TestPageUpDownSettles(t *testing.T) {
	paragraphs := make([]string, 60)
	for i := range paragraphs {
		paragraphs[i] = fmt.Sprintf("Paragraph %02d %s", i+1, strings.Repeat("goes on for a while. ", i%3*2))
	}
	s := openBook(t, bookOptions{cols: 27, rows: 17, book: paragraphsBook(paragraphs...),
		conf: "readerParagraphSpace = 2\nreaderTopLine = <%{pages}>\n"})
	counter := func() int {
		var at, of int
		if _, err := fmt.Sscanf(strings.Fields(s.title())[0], "<%d/%d>", &at, &of); err != nil {
			t.Fatalf("the title %q has no counter: %v", s.title(), err)
		}
		return at
	}
	for presses := 0; ; presses++ {
		if presses > s.display.book.lines {
			t.Fatal("Page Down never reaches the end")
		}
		from := s.display.book.top
		if from+s.display.page() >= s.display.lastPageTop() {
			// at the end Page Down is held back, so it moves less than a
			// page and the pair does not come back to it
			break
		}
		s.press("PageDown")
		p1 := s.display.book.top
		before := counter()
		s.press("PageUp")
		if counter() > before {
			t.Errorf("Page Up from line %d took the counter from %d to %d", p1, before, counter())
		}
		s.press("PageDown")
		p2 := s.display.book.top
		s.press("PageUp", "PageDown")
		p3 := s.display.book.top
		if p2 < p1 || p2 > p1+2 || p3 != p2 {
			t.Errorf("from line %d Page Up and Page Down went to %d, and again to %d", p1, p2, p3)
		}
	}
}

// The page counter follows the keys: each Page Down from the top adds one,
// and the counter reaches its total exactly where Page Down stops, with
// the percent at 100 there.
//
// Goes red if the counter still counts screens of rows-1 rows while the
// keys round past space (it reaches its total too soon, or never).
func TestPageCounterFollowsTheKeys(t *testing.T) {
	for _, b := range []struct {
		name       string
		cols, rows int
		more       string
	}{
		{"80x24", 80, 24, "readerPages = one\n"},
		{"two pages", 200, 24, "readerPages = two\n"},
		{"27x17", 27, 17, ""},
	} {
		t.Run(b.name, func(t *testing.T) {
			s := openBook(t, bookOptions{cols: b.cols, rows: b.rows, conf: b.more +
				"readerParagraphSpace = 1\nreaderMargin = 0\nreaderTopLine = <%{pages}> %{percent}%%\n"})
			counter := func() (int, int) {
				var at, of int
				if _, err := fmt.Sscanf(strings.Fields(s.title())[0], "<%d/%d>", &at, &of); err != nil {
					t.Fatalf("the title %q has no counter: %v", s.title(), err)
				}
				return at, of
			}
			_, total := counter()
			for want := 1; ; want++ {
				at, of := counter()
				if at != want || of != total {
					t.Fatalf("after %d presses the counter is %d/%d, want %d/%d", want-1, at, of, want, total)
				}
				from := s.display.book.top
				s.press("PageDown")
				if s.display.book.top == from {
					if at != total {
						t.Errorf("Page Down stops at %d/%d", at, of)
					}
					if !strings.HasSuffix(s.title(), " 100%") {
						t.Errorf("where Page Down stops the title is %q, want 100%%", s.title())
					}
					break
				}
			}
		})
	}
}

// With readerParagraphSpace = 0 a page key moves by its rows exactly, as it
// did before.
func TestPageKeysWithoutSpace(t *testing.T) {
	s := openBook(t, bookOptions{conf: "readerPages = one\n"})
	page := s.display.page()
	s.press("PageDown", "PageDown")
	if top := s.display.book.top; top != 2*page {
		t.Errorf("two presses of Page Down went to line %d, want %d", top, 2*page)
	}
	s.press("u")
	if top, want := s.display.book.top, 2*page-s.display.halfPage(); top != want {
		t.Errorf("half a page up went to line %d, want %d", top, want)
	}
}
