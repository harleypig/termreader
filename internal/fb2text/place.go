package fb2text

import (
	"strings"
	"unicode/utf8"
)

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
	// RuleLeft and RuleRight draw a line of characters (RuleChar) at that
	// side of each row of text, a cell of space between it and the text:
	// two cells kept at that side beside Left or Right. Where the rows would
	// have less than MinWidth with them, neither is drawn. The first row
	// does not begin left of a rule at the left.
	RuleLeft, RuleRight bool
	// Breaks are the bytes of the line's text where its rows break as the
	// book writes its lines (LineLook.Breaks), in ascending order; each row
	// is still broken at the width. The first row after a break has no
	// indent.
	Breaks []int
}

// RuleChar is the character of the line Placement.RuleLeft and RuleRight
// draw, as a box's frame draws its sides.
const RuleChar = "│"

// IsZero tells whether the placement asks for nothing.
func (p Placement) IsZero() bool {
	return p.Align == AlignStart && p.Left == 0 && p.Right == 0 && p.LeftPercent == 0 &&
		p.RightPercent == 0 && !p.Indent && p.First == 0 && p.Above == 0 && p.Below == 0 &&
		!p.RuleLeft && !p.RuleRight && len(p.Breaks) == 0
}

// MaxPlaceSpace is the most rows of space a Placement puts between two
// lines.
const MaxPlaceSpace = 3

// placed tells whether the placement asks the line something across its
// rows.
func (p Placement) placed() bool {
	return p.Align != AlignStart || p.Left > 0 || p.Right > 0 || p.LeftPercent > 0 ||
		p.RightPercent > 0 || p.Indent || p.RuleLeft || p.RuleRight || len(p.Breaks) > 0
}

// takesPlace tells whether a line of this kind and block is laid out by
// its Placement: a paragraph the reader lays out as a paragraph. A title,
// an epigraph, a verse, a subtitle and an author's line keep the reader's
// own layout, as do the rows of a section and of an empty line.
func takesPlace(l Line) bool {
	return l.Kind == Paragraph && l.Block != SubtitleBlock && l.Block != AuthorBlock &&
		l.Block != VerseBlock
}

// ruleCells is what a rule takes at its side: the rule and a space.
const ruleCells = 2

// rules returns whether the rules are drawn at the left and the right for
// a width of maxWidth cells.
func (p Placement) rules(maxWidth int) (left, right bool) {
	n := 0
	if p.RuleLeft {
		n += ruleCells
	}
	if p.RuleRight {
		n += ruleCells
	}
	if maxWidth-n < MinWidth {
		return false, false
	}
	return p.RuleLeft, p.RuleRight
}

// sides returns, for a width of maxWidth cells, the cells kept at the left
// and the right of the rows, a rule's cells among them, and the cell the
// first row begins at, as Placement says.
func (p Placement) sides(maxWidth int) (left, right, first int) {
	ruleL, ruleR := p.rules(maxWidth)
	rl, rr := 0, 0
	if ruleL {
		rl = ruleCells
	}
	if ruleR {
		rr = ruleCells
	}
	side := func(cells int16, percent uint8) int {
		return max(int(cells), 0) + int(percent)*maxWidth/100
	}
	left, right = side(p.Left, p.LeftPercent), side(p.Right, p.RightPercent)
	if room := maxWidth - rl - rr - MinWidth; left+right > room {
		room = max(room, 0)
		left = left * room / (left + right)
		right = room - left
	}
	left, right = left+rl, right+rr

	first = left
	if p.Align == AlignStart {
		if p.Indent {
			first += int(p.First)
		} else {
			first += len(paragraphIndent)
		}
	}
	first = min(max(first, 0), maxWidth-right-(MinWidth-len(paragraphIndent)))
	if ruleL {
		first = max(first, left)
	}
	return left, right, first
}

// placedRows returns the rows of a paragraph of text laid out by p for the
// width maxWidth, and where each is in text with place set, as rows does.
func placedRows(text string, p Placement, maxWidth int, justify, place bool) ([]Row, []placing) {
	left, right, first := p.sides(maxWidth)
	ruleL, ruleR := p.rules(maxWidth)
	room := maxWidth - left - right
	made, places := keptRows(text, p.Breaks, maxWidth-right-first, room, justify && p.Align == AlignStart, place)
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
		before := strings.Repeat(" ", lead)
		if ruleL {
			// the rule stands in the cells of the left space, which lead
			// always covers: a character for a space, so shift holds
			before = strings.Repeat(" ", left-ruleCells) + RuleChar + before[left-ruleCells+1:]
		}
		made[k].Text = before + made[k].Text
		if ruleR {
			made[k].Text += strings.Repeat(" ", max(maxWidth-right-cellsOf(made[k].Text, TerminalCells), 0)) +
				" " + RuleChar
		}
		if place {
			places[k].prefix += shift
		}
	}
	return made, places
}

// keptRows is rows for text broken first at the bytes breaks (its lines as
// the book writes them), each part then broken at the width: the first
// row has first cells, every other rest. A break outside the text, or not
// after the one before it, is passed over.
func keptRows(text string, breaks []int, first, rest int, justify, place bool) ([]Row, []placing) {
	if len(breaks) == 0 {
		return rows(text, first, rest, justify, place)
	}
	var made []Row
	var places []placing
	from, chars := 0, 0
	for k := 0; k <= len(breaks); k++ {
		to := len(text)
		if k < len(breaks) {
			to = breaks[k]
			if to <= from || to >= len(text) {
				continue
			}
		}
		width := rest
		if k == 0 || from == 0 {
			width = first
		}
		part, partPlaces := rows(text[from:to], width, rest, justify, place)
		if from > 0 && part[0].Text == "" {
			// a part of spaces alone shows nothing
			from, chars = to, chars+utf8.RuneCountInString(text[from:to])
			continue
		}
		for i := range part {
			part[i].Offset += chars
			if place {
				partPlaces[i].span.Start += from
				partPlaces[i].span.End += from
			}
		}
		made, places = append(made, part...), append(places, partPlaces...)
		chars += utf8.RuneCountInString(text[from:to])
		from = to
	}
	return made, places
}
