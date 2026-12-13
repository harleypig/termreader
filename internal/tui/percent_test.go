package tui

import (
	"strconv"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/app"
	"github.com/harleypig/termreader/internal/common"
)

// Going to a percentage of the book in the display (issue #283): the entry
// line % and a digit open, what the bottom line shows, the keys in it, and
// what a jump does to the place and to the marks of a search.

// titlePercent returns the percent the title of the reader shows: the
// number in its leading "[N%]".
func titlePercent(t *testing.T, s *shown) string {
	t.Helper()
	title := s.display.book.title
	end := strings.Index(title, "%]")
	if !strings.HasPrefix(title, "[") || end < 0 {
		t.Fatalf("the title %q does not begin with a percent", title)
	}
	return title[1:end]
}

// % opens the entry line, which shows "go to ", what is typed, a block
// and "% of the book"; Enter goes there; the title shows the number.
//
// Goes red if % opens no line, if the line does not show what is typed, or
// if Enter does not go to the line whose percent is the number.
func TestPercentEntryLine(t *testing.T) {
	s := openBook(t, bookOptions{})
	s.press("%")
	if !s.display.search.entering || !s.display.search.percent {
		t.Fatal("% did not open the entry line of a percentage")
	}
	s.typeText("42")
	if got := s.bottomText(); got != "go to 42 % of the book" {
		t.Errorf("the bottom line is %q, want %q", got, "go to 42 % of the book")
	}
	s.press("Enter")
	if s.display.search.entering {
		t.Error("Enter left the entry line open")
	}
	if got := titlePercent(t, s); got != "42" {
		t.Errorf("after 42 Enter the title shows %s%%", got)
	}
	if got := common.PercentRead(s.display.book.top-1, s.display.book.lines); got >= 42 {
		t.Errorf("the line before %d shows %d%% already: not the first line at 42%%", s.display.book.top, got)
	}
}

// A digit and . open the line with themselves typed, % after the number
// goes there, and every other key is typed into the line rather than acting
// as a key of the reader: q does not quit, and a letter is refused at
// Enter.
//
// Goes red if a digit opens the line empty, if % is typed instead of going,
// or if a key of the reader acts while the line is open.
func TestPercentFromADigit(t *testing.T) {
	s := openBook(t, bookOptions{})
	s.press("3")
	if s.display.search.typed != "3" || !s.display.search.percent {
		t.Fatalf("3 opened %+v, want the line of a percentage with 3 typed", s.display.search)
	}
	s.press("0", "%")
	if got := titlePercent(t, s); got != "30" || s.display.search.entering {
		t.Errorf("3 0 %% shows %s%%, open %v; want 30%%, closed", got, s.display.search.entering)
	}

	s.press(".")
	if s.display.search.typed != "." {
		t.Fatalf(". opened the line with %q typed", s.display.search.typed)
	}
	top := s.display.book.top
	s.press("q", "j", "Enter")
	if s.display.book.top != top {
		t.Errorf("q j typed into the line moved the reader from %d to %d", top, s.display.book.top)
	}
	if got := s.bottomText(); !strings.HasPrefix(got, "not a percentage: .qj") {
		t.Errorf("the bottom line is %q, want the refusal of .qj", got)
	}
}

// What cannot be gone to is refused with a notice and leaves the place;
// Escape leaves without moving; the notice goes with the next key.
//
// Goes red if a refused number moves the place, if the notice is not shown
// or stays after the next key, or if Escape moves the place.
func TestPercentRefused(t *testing.T) {
	for typed, notice := range map[string]string{
		"":     "no percentage typed: a number from 0 to 100",
		"150":  "more than 100%: 150 - a number from 0 to 100",
		"1.2.": "not a percentage: 1.2. - a number from 0 to 100",
	} {
		s := readerAt(t)
		s.press("%")
		s.typeText(typed)
		s.press("Enter")
		s.wantAt(50)
		if got := s.bottomText(); got != notice {
			t.Errorf("%q: the bottom line is %q, want %q", typed, got, notice)
		}
		s.press("Down")
		if got := s.bottomText(); got != app.KeyHint(app.ViewReader) {
			t.Errorf("%q: after Down the bottom line is %q, want the hint", typed, got)
		}
	}

	s := readerAt(t)
	s.press("9", "9", "Escape")
	s.wantAt(50)
	if s.display.search.entering {
		t.Error("Escape left the entry line open")
	}
}

// 100 goes to the last position, as End does, and 0 to the first line.
// A jump is a move: a save falls due, and the marks of a search stay.
//
// Goes red if 100 goes past the last position or stops short of it, if 0
// is not the first line, or if a jump makes no save due.
func TestPercentEndsAndSave(t *testing.T) {
	s := readerAt(t)
	s.press("/")
	s.enter("Paragraph 060")
	marks := s.markedText()

	s.press("%")
	s.typeText("100")
	s.press("Enter")
	s.wantAt(longBookEnd)
	if got := titlePercent(t, s); got != "100" {
		t.Errorf("100 shows %s%%", got)
	}
	s.press("0", "Enter")
	s.wantAt(0)
	if _, due := s.session.SaveWait(); !due {
		t.Error("a jump made no save due")
	}
	s.press("%")
	s.typeText("49")
	s.press("Enter")
	if s.markedText() != marks || marks == "" {
		t.Errorf("the marks of the search are %q after a jump to them, want %q", s.markedText(), marks)
	}
}

// At every size from the smallest terminal to two pages, every whole
// percentage goes to the first line that shows it, or to the end of the
// book where that line is past the last position.
//
// Goes red if a width or two pages make a jump land one line off, or past
// the last position.
func TestPercentAtEverySize(t *testing.T) {
	for _, size := range [][2]int{{app.MinTerminalWidth, app.MinTerminalHeight}, {80, 24}, {200, 30}} {
		s := openBook(t, bookOptions{cols: size[0], rows: size[1]})
		end, lines := s.display.lastPageTop(), s.display.book.lines
		for p := range 101 {
			s.press("%")
			s.typeText(strconv.Itoa(p))
			s.press("Enter")
			top := s.display.book.top
			if top > end || top < end && common.PercentRead(top, lines) < p {
				t.Errorf("%dx%d: %d%% goes to line %d of %d (end %d), which shows %d%%", size[0], size[1], p, top, lines, end, common.PercentRead(top, lines))
			}
			if top > 0 && common.PercentRead(top-1, lines) >= p {
				t.Errorf("%dx%d: %d%% goes to line %d, but line %d shows it already", size[0], size[1], p, top, top-1)
			}
		}
	}
}
