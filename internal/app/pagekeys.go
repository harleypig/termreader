package app

import fbutils "github.com/harleypig/termreader/internal/fb2text"

// A page key never leaves a row of space at the top of the reader (#220):
// where the row it would put there is one of the empty rows between two
// paragraphs (readerParagraphSpace), it goes on to the row of text after
// the space when it moves on, and back to the row of text before it when it
// moves back. So it never moves less than a page, and it passes over
// nothing but space. The line keys and the wheel move by rows and are not
// rounded.

// PageTarget returns the line that becomes the top line of the reader when
// a page key moves the text by lines rows from topLine: down for a number
// above 0, up for one below, and never past the first line or lastTop, as
// ScrollTarget. A row of space it would land on is rounded to a row of text
// as above. Where lastTop is itself a row of space, which End still goes
// to, a key that moves on stops at the row of text before it, or stays
// where it is when that row is not below topLine.
func (s *Session) PageTarget(topLine, lines, lastTop int) int {
	return pageTarget(topLine, lines, lastTop, s.spaceRow())
}

// spaceRow returns whether a row of the book as it is formatted now is a row
// of space between two paragraphs, or nil where there is none to find:
// without space between paragraphs every row is text or a frame, and a page
// key moves as it did before #220.
func (s *Session) spaceRow() func(int) bool {
	if s.conf.ParagraphSpace <= 0 {
		return nil
	}
	rows := s.lines
	return func(i int) bool {
		if i < 0 || i >= len(rows) {
			return false
		}
		f := rows[i].Frame
		return f == fbutils.Space || f == fbutils.FrameSpace
	}
}

// pageTarget is PageTarget with space telling a row of space; nil is none.
func pageTarget(topLine, lines, lastTop int, space func(int) bool) int {
	target := ScrollTarget(topLine, lines, lastTop)
	if space == nil || lines == 0 || !space(target) {
		return target
	}

	if lines < 0 || target < topLine {
		// the first row of the book is never space: space stands only
		// between two paragraphs
		for target > 0 && space(target) {
			target--
		}
		return target
	}

	for target < lastTop && space(target) {
		target++
	}
	for target > topLine && space(target) {
		target--
	}
	return target
}
