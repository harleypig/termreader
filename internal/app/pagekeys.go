package app

import fbutils "github.com/harleypig/termreader/internal/fb2text"

// A page key never leaves a row of space at the top of the reader (#220):
// where the row it would put there is one of the empty rows between two
// paragraphs (readerParagraphSpace), it goes on to the row of text after
// the space when it moves on. Moving back it goes back to the row of text
// before the space where the screen it then shows still reaches every row
// of text above the old top; where that would leave a row of text on
// neither screen, it goes on to the row of text after the space instead and
// moves less than a page. Showing every row of text outranks moving a full
// page, and it only costs that where a run of two or more rows of space is
// rounded back over. The line keys and the wheel move by rows and are not
// rounded.

// PageTarget returns the line that becomes the top line of the reader when
// a page key moves the text by lines rows from topLine: down for a number
// above 0, up for one below, and never past the first line or lastTop, as
// ScrollTarget. shown is the number of rows the reader shows at once, on
// all of its pages. A row of space it would land on is rounded to a row of
// text as above. Where lastTop is itself a row of space, which End still
// goes to, a key that moves on stops at the row of text before it, or stays
// where it is when that row is not below topLine.
func (s *Session) PageTarget(topLine, lines, lastTop, shown int) int {
	return pageTarget(topLine, lines, lastTop, shown, s.spaceRow())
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
func pageTarget(topLine, lines, lastTop, shown int, space func(int) bool) int {
	target := ScrollTarget(topLine, lines, lastTop)
	if space == nil || lines == 0 || !space(target) {
		return target
	}

	if target < topLine {
		// the first row of the book is never space: space stands only
		// between two paragraphs
		back := target
		for back > 0 && space(back) {
			back--
		}
		if lines > 0 {
			// held back from past the last position: no screen to keep
			return back
		}
		// the rows between the new screen's last row and the old top
		for i := back + shown; i < topLine; i++ {
			if !space(i) {
				on := target
				for on < topLine && space(on) {
					on++
				}
				if on < topLine {
					return on
				}
				break
			}
		}
		return back
	}

	for target < lastTop && space(target) {
		target++
	}
	for target > topLine && space(target) {
		target--
	}
	return target
}
