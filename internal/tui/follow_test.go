package tui

import (
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/app"
	"github.com/harleypig/termreader/internal/testsupport"
)

// Following a link (issue #289): Tab and Shift+Tab choose a link on the
// screen, Enter follows it, Backspace goes back, and the bottom line says
// what could not be done.

// linksAt opens the book of links of the tests, FB2, in a terminal of
// cols x rows with the settings conf.
func linksAt(t *testing.T, cols, rows int, conf string) *shown {
	t.Helper()
	return openBook(t, bookOptions{cols: cols, rows: rows, conf: conf, data: testsupport.LinksFB2(60), file: "links.fb2"})
}

// chosenText returns the characters drawn as the chosen link on the
// screen, the runs of them on each row joined by " ".
func (s *shown) chosenText() string {
	screen := newCanvas(s.display.width, s.display.height, s.display.cells, s.display.style)
	s.display.drawReader(screen)
	var runs []string
	for y := range screen.height {
		var row strings.Builder
		for x := range screen.width {
			if cell := screen.at(x, y); cell.look == lookLink {
				row.WriteString(cell.text)
			}
		}
		if row.Len() > 0 {
			runs = append(runs, row.String())
		}
	}
	return strings.Join(runs, " ")
}

// shows tells whether a row of the screen begins with text: the note of
// the book of links is at its end, so the reader holds it on the last
// screen rather than at the top.
func (s *shown) shows(text string) bool {
	for _, row := range s.text() {
		for _, page := range strings.Split(row, "    ") {
			if strings.HasPrefix(strings.TrimSpace(page), text) {
				return true
			}
		}
	}
	return false
}

// topRow returns the text of the row at the top of the reader.
func (s *shown) topRow() string {
	return strings.TrimSpace(s.text()[0])
}

// Tab chooses the links of the screen one after the other and goes round,
// Shift+Tab goes the other way, and the chosen one is drawn in the look of
// a chosen link, at 80x24 and at 27x17 where links wrap; Escape takes the
// choice away.
//
// Goes red if Tab skips a link or does not go round, if Shift+Tab does not
// go back, if the chosen link is not drawn in its look, or if Escape keeps
// it.
func TestTabChoosesTheLinksOfTheScreen(t *testing.T) {
	order := []string{testsupport.LinkNote, testsupport.LinkSite, testsupport.LinkChapter, testsupport.LinkNowhere}
	for _, size := range [][2]int{{80, 24}, {27, 17}} {
		s := linksAt(t, size[0], size[1], "")
		if got := s.chosenText(); got != "" {
			t.Fatalf("%dx%d: %q is chosen before any key", size[0], size[1], got)
		}
		for i := range len(order) + 1 {
			s.press("Tab")
			if got, want := s.chosenText(), order[i%len(order)]; got != want {
				t.Errorf("%dx%d: Tab %d chooses %q, want %q", size[0], size[1], i+1, got, want)
			}
		}
		s.press("BTab")
		if got := s.chosenText(); got != testsupport.LinkNowhere {
			t.Errorf("%dx%d: Shift+Tab from the first link chooses %q, want the last", size[0], size[1], got)
		}
		s.press("BTab")
		if got := s.chosenText(); got != testsupport.LinkChapter {
			t.Errorf("%dx%d: Shift+Tab from the last link chooses %q, want the one before", size[0], size[1], got)
		}
		s.press("Escape")
		if got := s.chosenText(); got != "" {
			t.Errorf("%dx%d: Escape leaves %q chosen", size[0], size[1], got)
		}
		s.press("BTab")
		if got := s.chosenText(); got != testsupport.LinkNowhere {
			t.Errorf("%dx%d: Shift+Tab with none chosen chooses %q, want the last", size[0], size[1], got)
		}
	}
}

// The chosen link looks like nothing else on a terminal without colours:
// reverse video and underlined, apart from a match of the search, which is
// reverse video alone.
//
// Goes red if the look of a chosen link loses either attribute, or becomes
// the look of a match.
func TestChosenLinkLook(t *testing.T) {
	screen := newCanvas(10, 1, 0, nil)
	link, match := screen.styles[lookLink].String(), screen.styles[lookMatch].String()
	if link == match || !strings.Contains(link, "7") || !strings.Contains(link, "4") {
		t.Errorf("the look of a chosen link is %q, the look of a match %q; want reverse video and underlined, apart", link, match)
	}
}

// Enter follows the chosen link: the note's mark shows the note at the
// top, and the note's link back the mark's paragraph; Backspace goes back
// through them, and then says there is nothing to go back to. Each move is
// saved as after any key.
//
// Goes red if Enter does not move to the target, if Backspace does not
// retrace the jumps, or if a move is not saved.
func TestEnterFollowsAndBackspaceGoesBack(t *testing.T) {
	s := linksAt(t, 80, 24, "")
	start := s.topRow()
	waits := len(s.waits)

	s.press("Tab", "Enter")
	if !s.shows(testsupport.LinkedNote) {
		t.Fatalf("Enter on the note's mark shows %q, want the note", s.text())
	}
	note := s.display.book.top
	if len(s.waits) == waits {
		t.Error("following the link started no timer of the save")
	}
	if got := s.chosenText(); got != "" {
		t.Errorf("after following, %q is still chosen", got)
	}

	s.press("Tab")
	if got := s.chosenText(); got != testsupport.LinkBack {
		t.Fatalf("Tab at the note chooses %q, want the link back", got)
	}
	s.press("Enter")
	if !strings.HasPrefix(s.topRow(), testsupport.LinkedMark) {
		t.Fatalf("Enter on the link back shows %q at the top, want the mark", s.topRow())
	}

	s.press("BSpace")
	if s.display.book.top != note {
		t.Errorf("Backspace shows line %d at the top, want the note's screen again, %d", s.display.book.top, note)
	}
	s.press("C-h")
	if s.topRow() != start {
		t.Errorf("Ctrl+H shows %q at the top, want %q", s.topRow(), start)
	}
	s.press("BSpace")
	if got := s.bottomText(); !strings.Contains(got, app.NoticeNothingBack) || s.topRow() != start {
		t.Errorf("Backspace with nothing left: the bottom line %q, the top %q", got, s.topRow())
	}
}

// A link out of the book shows its address in the bottom line and does not
// move; Enter with no link chosen, and Tab and Enter with no link on the
// screen, say so; the next key takes the notice away.
//
// Goes red if a link out moves the reader or its address is not shown, or
// if a key of links with nothing to act on is silent.
func TestLinkNotices(t *testing.T) {
	s := linksAt(t, 80, 24, "")
	s.press("Enter")
	if got := s.bottomText(); !strings.Contains(got, app.NoticeNoneChosen) {
		t.Errorf("Enter with no link chosen: the bottom line says %q", got)
	}

	top := s.display.book.top
	s.press("Tab", "Tab", "Enter")
	if got := s.bottomText(); !strings.Contains(got, testsupport.LinkSiteAddress) || s.display.book.top != top {
		t.Errorf("Enter on the link out: the bottom line %q, the top %d (was %d)", got, s.display.book.top, top)
	}
	s.press("Down")
	if got := s.bottomText(); strings.Contains(got, testsupport.LinkSiteAddress) {
		t.Errorf("after the next key the bottom line still says %q", got)
	}

	s.press("PageDown")
	for _, key := range []string{"Tab", "BTab", "Enter"} {
		s.press(key)
		if got := s.bottomText(); !strings.Contains(got, app.NoticeNoLink) {
			t.Errorf("%s with no link on the screen: the bottom line says %q", key, got)
		}
	}
}

// A chosen link stays chosen while the text moves and it is on the screen,
// and is given up when it leaves it.
//
// Goes red if a link scrolled off the screen stays chosen and comes back
// chosen, or if a move that keeps it on the screen drops it.
func TestChosenLinkLeavesWithTheScreen(t *testing.T) {
	s := linksAt(t, 80, 24, "")
	s.press("Tab", "Tab", "Tab")
	if got := s.chosenText(); got != testsupport.LinkChapter {
		t.Fatalf("chosen %q, want %q", got, testsupport.LinkChapter)
	}
	s.press("Down")
	if got := s.chosenText(); got != testsupport.LinkChapter {
		t.Errorf("one line down the choice is %q, want it kept", got)
	}
	s.press("PageDown", "PageUp")
	if got := s.chosenText(); got != "" {
		t.Errorf("a page down and back, %q is chosen", got)
	}
}

// With two pages the links of both pages are chosen: at the end of the
// book the link back of the note is on the right page; and a link followed
// shows its target, at the top of the left page where it can be.
//
// Goes red if Tab does not reach the right page, or Enter does not go to
// the target with two pages.
func TestLinksWithTwoPages(t *testing.T) {
	s := linksAt(t, 200, 24, "readerPages = two\n")
	if s.display.book.pages != 2 {
		t.Fatalf("%d pages, want two", s.display.book.pages)
	}
	s.press("Tab", "Enter")
	if !s.shows(testsupport.LinkedNote) {
		t.Errorf("with two pages the note's mark shows %q", s.text())
	}

	s.press("End", "Tab")
	if got := s.chosenText(); got != testsupport.LinkBack {
		t.Fatalf("Tab on the last screen of two pages chooses %q, want the link back", got)
	}
	s.press("Enter")
	if !strings.HasPrefix(s.topRow(), testsupport.LinkedMark) {
		t.Errorf("the link back shows %q at the top, want the mark", s.topRow())
	}
}

// A search hit, a percentage and an entry of the table of contents are
// jumps too: Backspace goes back to the place each left.
//
// Goes red if any of the three keeps no place to go back to.
func TestBackspaceAfterOtherJumps(t *testing.T) {
	s := linksAt(t, 80, 24, "")
	start := s.topRow()

	s.press("/")
	s.enter("Filler paragraph 40.")
	if !strings.HasPrefix(s.topRow(), "Filler paragraph 40.") {
		t.Fatalf("the search shows %q at the top", s.topRow())
	}
	s.press("BSpace")
	if s.topRow() != start {
		t.Errorf("Backspace after a search shows %q, want %q", s.topRow(), start)
	}

	s.typeText("50")
	s.press("Enter")
	if s.topRow() == start {
		t.Fatal("going to 50% did not move")
	}
	s.press("BSpace")
	if s.topRow() != start {
		t.Errorf("Backspace after a percentage shows %q, want %q", s.topRow(), start)
	}

	s.press("t", "Down", "Enter")
	if s.display.contentsOpen || s.topRow() == start {
		t.Fatalf("the table of contents did not go to the second chapter: %q", s.topRow())
	}
	s.press("BSpace")
	if s.topRow() != start {
		t.Errorf("Backspace after the table of contents shows %q, want %q", s.topRow(), start)
	}
}
