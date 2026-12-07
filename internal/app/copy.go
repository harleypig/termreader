package app

import (
	"slices"
	"strings"

	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// ScreenText returns the text of the book on rows rows of the reader from
// the line top on, as the copy key copies it (issue #147): without the
// frame, and with the rows of one line of the book - a paragraph, a title -
// joined into one line again. The text is taken from the book, so that the
// spaces the formatting added to indent, centre or justify a row are not in
// it. A line of the book that begins above top or goes on below the last
// row is cut there: only what is on the screen is copied. The lines are
// separated by "\n"; a row without text, as between two sections, is an
// empty line. The rows below the last line of the book add nothing, and so
// do the lines of a box's frame (#172): of a note only its text is copied.
// With readerLinks on, the brackets and addresses of the links on the
// screen are copied where they stand, as far as they are on it (#193).
func (s *Session) ScreenText(top, rows int) string {
	top, end := max(top, 0), min(top+rows, len(s.lines))

	var out []string
	for first := top; first < end; {
		if s.lines[first].Frame.IsRule() {
			first++
			continue
		}
		next := first + 1
		for next < end && s.lines[next].Line == s.lines[first].Line {
			next++
		}
		out = append(out, s.linePart(first, next))
		first = next
	}
	return strings.Join(out, "\n")
}

// linePart returns the text of the rows from first up to next of s.lines,
// which are all of one line of the book, as that line has it.
func (s *Session) linePart(first, next int) string {
	line := s.lines[first].Line
	if line < 0 || line >= len(s.book.parsed) {
		return ""
	}
	text := []rune(s.book.parsed[line].Text)

	from, to := s.lines[first].Offset, len(text)
	if next < len(s.lines) && s.lines[next].Line == line {
		to = s.lines[next].Offset
	}
	from, to = min(max(from, 0), len(text)), min(max(to, 0), len(text))
	if added := s.withAddresses(first, next, text, from, to); added != "" {
		return added
	}
	if from >= to {
		return ""
	}
	return strings.TrimSpace(string(text[from:to]))
}

// withAddresses returns the text of the rows from first up to next of
// s.lines, which are all of one line of the book whose text is text and
// show the part of it from up to to, with the brackets and addresses of
// its links the rows show (links.go) where they show them: the addresses
// on the screen are copied with the text, as far as they are on it. It is
// empty where the rows show none.
func (s *Session) withAddresses(first, next int, text []rune, from, to int) string {
	if !slices.ContainsFunc(s.lines[first:next], hasAdded) {
		return ""
	}

	var out strings.Builder
	at := from
	for row := first; row < next; row++ {
		r := s.lines[row]
		shown := []rune(r.Text)
		for k, c := range rowChars(r, text) {
			switch {
			case c >= at:
				out.WriteString(string(text[at : c+1]))
				at = c + 1
			case c == addedChar:
				// the spaces where the row above ended come before it
				if start := min(r.Offset, len(text)); start > at {
					out.WriteString(string(text[at:start]))
					at = start
				}
				out.WriteRune(shown[k])
			}
		}
	}
	if at < to {
		out.WriteString(string(text[at:to]))
	}
	return strings.TrimSpace(out.String())
}

// hasAdded tells whether a row shows a part of a link's address.
func hasAdded(r fbutils.Row) bool {
	return slices.ContainsFunc(r.Marks, func(m fbutils.RowMark) bool { return m.Kind == fbutils.Added })
}
