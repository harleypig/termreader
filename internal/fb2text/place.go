package fb2text

import "strings"

// Where a book asks a paragraph to stand (#190, step 3): the caller turns
// what a book's styles say into a Placement for each line, and the
// formatter lays the line's rows out by it as far as the reader's own
// layout allows. The text of the line never changes: a placement moves
// rows across the width and puts rows of space between lines, and every
// row keeps the Line and Offset it has without one.

// Align is where the rows of a line stand across the room a Placement
// leaves them.
type Align uint8

// The ways a line's rows stand.
const (
	// AlignStart is the reader's own: the rows begin at the left of their
	// room, the first with its indent, and are stretched where Layout says
	// Justify.
	AlignStart Align = iota
	// AlignCenter puts each row in the middle of its room, the extra cell
	// at the right, as a title is centred.
	AlignCenter
	// AlignRight ends each row at the right of its room.
	AlignRight
)

// Placement is how a line is laid out across and around its rows, as a
// book's styles ask (Layout.Place). The zero value asks for nothing.
type Placement struct {
	// Align is where the rows stand. A centred or right row is never
	// stretched and has no first-row indent.
	Align Align
	// Left and Right are cells of space kept between each side of the width
	// and the line's rows, with LeftPercent and RightPercent percent of the
	// width added. Less than 0 counts as 0. Where both together would leave
	// the rows less than MinWidth cells, they shrink in proportion until the
	// rows have MinWidth.
	Left, Right               int16
	LeftPercent, RightPercent uint8
	// Indent tells that First is the indent of the line's first row in
	// place of the paragraph's own: cells right of where the other rows
	// begin, or left of it where First is negative (a hanging indent). The
	// first row never begins left of the width, and keeps at least
	// MinWidth less the paragraph's own indent cells, the room the first
	// row of a paragraph has at the least width.
	Indent bool
	First  int16
	// Above and Below are rows of space asked for above and below the line;
	// see Layout.Place for how they meet the reader's own.
	Above, Below uint8
}

// MaxPlaceSpace is the most rows of space a Placement puts between two
// lines.
const MaxPlaceSpace = 3

// placed tells whether the placement asks the line something across its
// rows.
func (p Placement) placed() bool {
	return p.Align != AlignStart || p.Left > 0 || p.Right > 0 || p.LeftPercent > 0 ||
		p.RightPercent > 0 || p.Indent
}

// takesPlace tells whether a line of this kind and block is laid out by
// its Placement: a paragraph the reader lays out as a paragraph. A title,
// an epigraph, a verse, a subtitle and an author's line keep the reader's
// own layout, as do the rows of a section and of an empty line.
func takesPlace(l Line) bool {
	return l.Kind == Paragraph && l.Block != SubtitleBlock && l.Block != AuthorBlock &&
		l.Block != VerseBlock
}

// sides returns, for a width of maxWidth cells, the cells kept at the left
// and the right of the rows, and the cell the first row begins at, as
// Placement says.
func (p Placement) sides(maxWidth int) (left, right, first int) {
	side := func(cells int16, percent uint8) int {
		return max(int(cells), 0) + int(percent)*maxWidth/100
	}
	left, right = side(p.Left, p.LeftPercent), side(p.Right, p.RightPercent)
	if room := maxWidth - MinWidth; left+right > room {
		room = max(room, 0)
		left = left * room / (left + right)
		right = room - left
	}

	first = left
	if p.Align == AlignStart {
		if p.Indent {
			first += int(p.First)
		} else {
			first += len(paragraphIndent)
		}
	}
	first = min(max(first, 0), maxWidth-right-(MinWidth-len(paragraphIndent)))
	return left, right, first
}

// placedRows returns the rows of a paragraph of text laid out by p for the
// width maxWidth, and where each is in text with place set, as rows does.
func placedRows(text string, p Placement, maxWidth int, justify, place bool) ([]Row, []placing) {
	left, right, first := p.sides(maxWidth)
	room := maxWidth - left - right
	made, places := rows(text, maxWidth-right-first, room, justify && p.Align == AlignStart, place)
	for k := range made {
		if made[k].Text == "" {
			continue
		}
		// shift is the cells before the row's text; centre writes its own
		// spaces at both ends, as a title's
		shift, lead := left, left
		switch {
		case p.Align == AlignCenter:
			shift += max(room-cellsOf(made[k].Text, TerminalCells), 0) / 2
			made[k].Text = center(made[k].Text, room)
		case p.Align == AlignRight:
			shift += max(room-cellsOf(made[k].Text, TerminalCells), 0)
			lead = shift
		case k == 0:
			shift, lead = first, first
		}
		made[k].Text = strings.Repeat(" ", lead) + made[k].Text
		if place {
			places[k].prefix += shift
		}
	}
	return made, places
}
