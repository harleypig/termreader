package app

import (
	"unicode/utf8"

	"github.com/harleypig/termreader/internal/common"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// Following a link of the book, and going back (issue #289): the reader
// chooses one of the links on the screen (ScreenLinks), the session goes to
// the place it leads to (FollowLink), and the place a jump left is kept, so
// that the reader can go back to it (GoBack). A jump is following a link,
// an entry of the table of contents, a percentage and a search hit.

// backLimit is how many places a reader can go back to: the oldest is
// dropped when a jump would keep more.
const backLimit = 100

// The notices of the bottom line about a link and about going back.
const (
	NoticeNoLink       = "no link on the screen"
	NoticeNoneChosen   = "no link chosen: Tab chooses one"
	NoticeNothingBack  = "no place to go back to"
	noticeOutward      = "a link out of the book, not opened: "
	noticeNowhere      = "this link leads to no place in the book: "
	noticeHiddenTarget = "this link leads to a part of the book that its styles hide"
	noticeFallback     = "the place this link names is not in the book: shown is the start of its document"
)

// LinkRef is a link of the open book: its line and its place in the line's
// links. It stays the same at every width and with readerLinks on or off.
type LinkRef struct {
	line, index int
}

// JumpPoint is where the reader was before a jump the display makes itself
// (JumpFrom, Jumped).
type JumpPoint struct {
	place common.Place
}

// FollowResult is what following a link did: Moved is set when the reader
// went to the link's target, and View is the book as it shows it then.
// Notice is what the bottom line says until the next key; empty for
// nothing.
type FollowResult struct {
	Moved  bool
	View   BookView
	Notice string
}

// linkOf returns the link ref stands for, and whether it is one: a link of
// the book with text of its own.
func (s *Session) linkOf(ref LinkRef) (fbutils.Link, bool) {
	parsed := s.book.parsed
	if ref.line < 0 || ref.line >= len(parsed) || ref.index < 0 || ref.index >= len(parsed[ref.line].Links) {
		return fbutils.Link{}, false
	}
	l := parsed[ref.line].Links[ref.index]
	if l.Start < 0 || l.Start >= l.End || l.End > len(parsed[ref.line].Text) {
		return fbutils.Link{}, false
	}
	return l, true
}

// runeSpan returns the characters (runes) of text a link covers, from and
// up to, not including: Span counts bytes, a row's characters runes.
func runeSpan(text string, l fbutils.Link) [2]int {
	start := utf8.RuneCountInString(text[:l.Start])
	return [2]int{start, start + utf8.RuneCountInString(text[l.Start:l.End])}
}

// ScreenLinks returns the links whose text has a character on one of rows
// rows from top on, in the order they are read: the rows from the top, and
// in a row the order of the line's links. A link without text (around a
// picture) cannot be chosen and is not among them, nor is a link of a line
// the book's styles hide, which has no row.
func (s *Session) ScreenLinks(top, rows int) []LinkRef {
	top, end := max(top, 0), min(top+rows, len(s.lines))
	var links []LinkRef
	seen := map[LinkRef]bool{}
	var text []rune
	line := -1
	for row := top; row < end; row++ {
		r := s.lines[row]
		if r.Line < 0 || r.Line >= len(s.book.parsed) || len(s.book.parsed[r.Line].Links) == 0 {
			continue
		}
		if r.Line != line {
			line, text = r.Line, []rune(s.book.parsed[r.Line].Text)
		}
		chars := rowChars(r, text)
		for i := range s.book.parsed[r.Line].Links {
			ref := LinkRef{line: r.Line, index: i}
			l, ok := s.linkOf(ref)
			if !ok || seen[ref] {
				continue
			}
			span := runeSpan(s.book.parsed[r.Line].Text, l)
			for _, c := range chars {
				if c >= span[0] && c < span[1] {
					links, seen[ref] = append(links, ref), true
					break
				}
			}
		}
	}
	return links
}

// LinkMarks returns which characters of the rows the reader shows are part
// of the text of link, as SearchMarks has them for the matches of a search:
// for each of rows rows from top on, nil for a row without one, and nil as
// a whole for a link that is none. A link's address that readerLinks shows
// is not marked.
func (s *Session) LinkMarks(link LinkRef, top, rows int) [][]bool {
	l, ok := s.linkOf(link)
	if !ok {
		return nil
	}

	found := [][2]int{runeSpan(s.book.parsed[link.line].Text, l)}
	text := []rune(s.book.parsed[link.line].Text)
	top, end := max(top, 0), min(top+rows, len(s.lines))
	marks := make([][]bool, max(end-top, 0))
	for row := top; row < end; row++ {
		if s.lines[row].Line == link.line {
			marks[row-top] = rowMarks(s.lines[row], text, found)
		}
	}
	return marks
}

// FollowLink goes to the place link leads to, when it is a place of this
// book the reader shows: the row that holds the target at the top, of the
// left page with two pages. It is a jump: the place the reader leaves is
// kept for GoBack, and it is a move like those of the keys, so the place
// is saved as after any move.
//
// It does not move for a link out of the book (its address is in the
// notice: nothing is opened), for one that leads to no place in the book,
// or for one whose target is in a part the book's styles hide. A link to a
// fragment that is in no element of its EPUB document goes to the start of
// the document, and the notice says so.
func (s *Session) FollowLink(link LinkRef) FollowResult {
	l, ok := s.linkOf(link)
	switch {
	case !ok || len(s.lines) == 0:
		return FollowResult{View: s.view(), Notice: NoticeNoneChosen}
	case !l.Lands && outward(l.Href):
		return FollowResult{View: s.view(), Notice: noticeOutward + visible(l.Href)}
	case !l.Lands:
		return FollowResult{View: s.view(), Notice: noticeNowhere + visible(l.Href)}
	case s.conf.BookStyles.Hidden() && s.book.hiddenOf(l.Target.Line):
		return FollowResult{View: s.view(), Notice: noticeHiddenTarget}
	}

	result := FollowResult{Moved: true}
	if l.Fallback {
		result.Notice = noticeFallback
	}
	result.View = s.jumpTo(common.Place{Paragraph: l.Target.Line, Offset: l.Target.Offset})
	return result
}

// jumpTo moves the reader to place, keeping the place it leaves for GoBack,
// and returns what it shows then: the row that holds place at the top.
func (s *Session) jumpTo(place common.Place) BookView {
	from := s.JumpFrom()
	s.moveTo(place)
	s.Jumped(from)
	return s.view()
}

// moveTo makes place the place the book is read at, with the row that holds
// it at the top, as a move of a key: a new place falls due to be saved.
func (s *Session) moveTo(place common.Place) {
	s.tried = true
	s.entryHeld = false
	if place != s.place && !s.moved {
		s.moved, s.movedAt = true, s.now()
	}
	s.position, s.place = s.rowOfPlace(place), place
}

// JumpFrom returns where the reader is now, for Jumped: the display calls
// it before a jump it makes itself, to a search hit or a percentage.
func (s *Session) JumpFrom() JumpPoint {
	return JumpPoint{place: s.currentPlace()}
}

// Jumped keeps from, where the reader was before a jump, for GoBack, if the
// reader is at another place now; a jump that did not move keeps nothing.
func (s *Session) Jumped(from JumpPoint) {
	if len(s.lines) == 0 || s.currentPlace() == from.place {
		return
	}
	if len(s.back) == backLimit {
		s.back = s.back[1:]
	}
	s.back = append(s.back, from.place)
}

// GoBack goes back to the place the last jump left, and forgets it, so that
// the next GoBack goes to the place before; it returns what the reader
// shows then, and false with the view as it is where there is none. It is a
// move like those of the keys: the place is saved. The places are those of
// the open book, kept while the program runs; a book opened from the
// library starts with none.
func (s *Session) GoBack() (BookView, bool) {
	if len(s.back) == 0 || len(s.lines) == 0 {
		return s.view(), false
	}
	place := s.back[len(s.back)-1]
	s.back = s.back[:len(s.back)-1]
	s.moveTo(place)
	return s.view(), true
}
