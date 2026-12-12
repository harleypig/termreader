package app

import (
	"math"

	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// The layout of an EPUB book's styles (#190, step 3): with the layout part
// of readerBookStyles on, a paragraph stands where the normal form of the
// book's styles asks, as far as a terminal and the reader's own settings
// allow. The form's look of a line is turned into an fbutils.Placement,
// which FormatLayout lays the line out by (fbutils.Layout.Place):
//
//   - text-align center, and right or end: the rows centred, or ending at
//     the right. left and start keep the reader's own layout, and justify
//     is the reader's to say (readerJustify).
//   - margin and padding at the left and the right: cells kept free at
//     that side, the two added; a percentage is of the page's width.
//   - text-indent: the first row's indent, in place of the reader's own,
//     negative for a hanging one. A percentage is not taken.
//   - margin and padding above and below: rows of space, the two added.
//   - a border at the left or the right alone (border-left, as a quotation
//     often has): a line of characters at that side, fbutils.RuleChar.
//     Borders on all four sides are a box, the boxes part's.
//   - page-break-before and break-before, page-break-after and
//     break-after, asking for a new page: at least a row of space above or
//     below, never a new screen, so that a place never moves.
//   - white-space pre, pre-wrap, pre-line and break-spaces: the rows
//     broken where the book's lines break, and still at the width. Runs of
//     spaces stay as the text has them, one.
//
// Across, an em is 2 cells; down, 1 row. A px is a sixteenth of an em, a
// pt a twelfth, a pc an em, an in 6 em, a cm 6/2.54 em, a mm and a q a
// tenth and a fortieth of that, an ex and a ch half an em. Each is rounded
// to the nearest whole cell or row. A length in another unit, or a
// keyword, is not taken. FormatLayout bounds what is taken by the width
// and by fbutils.MaxPlaceSpace, so no book can make a row narrow or a gap
// tall.
//
// Space that every paragraph the form has a look for has at a side is the
// page's (a book's body, or a block around every chapter): the reader's
// margin (readerMargin) stands in its place, so it is taken off every
// paragraph's.

// emCells and emRows are an em across, in cells, and down, in rows.
const (
	emCells = 2
	emRows  = 1
)

// inEm returns a length in em, and false for one in no unit that has an
// em measure (a percentage, a keyword, the viewport's units).
func inEm(l fbutils.Length) (float64, bool) {
	if !l.Said {
		return 0, false
	}
	var per float64
	switch l.Unit {
	case "em", "rem":
		per = 1
	case "px":
		per = 1.0 / 16
	case "pt":
		per = 1.0 / 12
	case "pc":
		per = 1
	case "in":
		per = 6
	case "cm":
		per = 6 / 2.54
	case "mm":
		per = 6 / 25.4
	case "q":
		per = 6 / 101.6
	case "ex", "ch":
		per = 0.5
	case "":
		return 0, l.Num == 0
	default:
		return 0, false
	}
	return l.Num * per, true
}

// whole returns n rounded to the nearest whole number, within lo and hi.
func whole(n float64, lo, hi int) int {
	if math.IsNaN(n) {
		return 0
	}
	return int(math.Round(math.Min(math.Max(n, float64(lo)), float64(hi))))
}

// across returns a length across in cells, and in percent of the page's
// width where it is a percentage.
func across(l fbutils.Length) (cells, percent int) {
	if l.Said && (l.Unit == "%" || l.Unit == "vw") {
		return 0, whole(l.Num+l.Percent, -100, 100)
	}
	em, _ := inEm(l)
	return whole(em*emCells, math.MinInt16, math.MaxInt16), whole(l.Percent, -100, 100)
}

// down returns a length down in rows.
func down(l fbutils.Length) int {
	em, _ := inEm(l)
	return whole(em*emRows, 0, fbutils.MaxPlaceSpace)
}

// side is the space at one side of a paragraph, in cells and in percent of
// the width.
type side struct {
	cells, percent int
}

// sideOf returns the space a margin and a padding put at one side; less
// than none is none.
func sideOf(margin, padding fbutils.Length) side {
	mc, mp := across(margin)
	pc, pp := across(padding)
	return side{max(mc+pc, 0), max(mp+pp, 0)}
}

// placementOf returns where the look s asks a paragraph to stand, its
// sides as given: left and right are taken apart, so that the page's
// space can be taken off them.
func placementOf(s fbutils.Style) (p fbutils.Placement, left, right side) {
	switch s.Align {
	case "center":
		p.Align = fbutils.AlignCenter
	case "right", "end":
		p.Align = fbutils.AlignRight
	}
	if em, ok := inEm(s.Indent); ok {
		p.Indent, p.First = true, int16(whole(em*emCells, math.MinInt16, math.MaxInt16))
	}
	p.Above = uint8(min(down(s.Margin[0])+down(s.Padding[0]), fbutils.MaxPlaceSpace))
	p.Below = uint8(min(down(s.Margin[2])+down(s.Padding[2]), fbutils.MaxPlaceSpace))
	if newPage(s.BreakBefore) {
		p.Above = max(p.Above, 1)
	}
	if newPage(s.BreakAfter) {
		p.Below = max(p.Below, 1)
	}
	if !(drawn(s.Border[0]) && drawn(s.Border[1]) && drawn(s.Border[2]) && drawn(s.Border[3])) {
		p.RuleLeft, p.RuleRight = drawn(s.Border[3]), drawn(s.Border[1])
	}
	return p, sideOf(s.Margin[3], s.Padding[3]), sideOf(s.Margin[1], s.Padding[1])
}

// newPage tells whether a break-before or break-after asks for a new page.
func newPage(word string) bool {
	switch word {
	case "page", "always", "left", "right", "recto", "verso":
		return true
	}
	return false
}

// drawn tells whether a side's border is drawn: it has a style that draws,
// and no width of 0.
func drawn(b fbutils.Border) bool {
	switch b.Style {
	case "", "none", "hidden":
		return false
	}
	return !(b.Width.Said && b.Width.Num == 0 && b.Width.Unit == "")
}

// keptLines tells whether a look keeps the book's lines as written.
func keptLines(s fbutils.Style) bool {
	switch s.WhiteSpace {
	case "pre", "pre-wrap", "pre-line", "break-spaces":
		return true
	}
	return false
}

// hiddenLines returns, by the index of each line of a book, whether the
// form of its styles leaves it out: a line with text whose look is left
// out (display: none) or invisible (visibility: hidden or collapse), where
// no rule the reader does not read could show it (Style.Unsure). nil where
// none is, and where every line with text would be: a book is never shown
// empty.
func hiddenLines(parsed []fbutils.Line, form *fbutils.Styles) []bool {
	var out []bool
	shown := false
	for i := range parsed {
		if parsed[i].Text == "" {
			continue
		}
		hide := false
		if i < len(form.Lines) && !form.Lines[i].Tags {
			if n := form.Lines[i].Style; n > 0 && n < len(form.Table) {
				s := &form.Table[n]
				hide = !s.Unsure && (s.Display == "none" || s.Visibility == "hidden" || s.Visibility == "collapse")
			}
		}
		if !hide {
			shown = true
			continue
		}
		if out == nil {
			out = make([]bool, len(parsed))
		}
		out[i] = true
	}
	if !shown {
		return nil
	}
	return out
}

// hiddenOf tells whether the book leaves the line out, for
// fbutils.Layout.Hide.
func (b *Book) hiddenOf(line int) bool {
	return line < len(b.hidden) && b.hidden[line]
}

// placements returns where each line of a book stands, by its index, as
// the form of its styles asks (the package notes above); nil where no line
// stands other than where the reader puts it, so that a book whose styles
// say nothing of layout keeps nothing. Only a paragraph with text and a
// look of the form is placed. parsed is not changed.
func placements(parsed []fbutils.Line, form *fbutils.Styles) []fbutils.Placement {
	// a placement depends on the look alone, so each look of the table is
	// worked out once, when a line first has it
	type look struct {
		p           fbutils.Placement
		left, right side
		done        bool
	}
	looks := make([]look, len(form.Table))
	placed := func(i int) (int, bool) {
		l := &parsed[i]
		if i >= len(form.Lines) || form.Lines[i].Tags || l.Kind != fbutils.Paragraph || l.Text == "" {
			return 0, false
		}
		n := form.Lines[i].Style
		return n, n >= 0 && n < len(looks)
	}

	// the page's space: what every placed paragraph has at each side
	page := [2]side{{math.MaxInt, math.MaxInt}, {math.MaxInt, math.MaxInt}}
	for i := range parsed {
		n, ok := placed(i)
		if !ok {
			continue
		}
		lk := &looks[n]
		if !lk.done {
			lk.p, lk.left, lk.right = placementOf(form.Table[n])
			lk.done = true
		}
		for k, s := range [2]side{lk.left, lk.right} {
			page[k] = side{min(page[k].cells, s.cells), min(page[k].percent, s.percent)}
		}
	}

	var out []fbutils.Placement
	for i := range parsed {
		n, ok := placed(i)
		if !ok {
			continue
		}
		lk := looks[n]
		p := lk.p
		p.Left = int16(min(lk.left.cells-page[0].cells, math.MaxInt16))
		p.Right = int16(min(lk.right.cells-page[1].cells, math.MaxInt16))
		p.LeftPercent = uint8(min(lk.left.percent-page[0].percent, 100))
		p.RightPercent = uint8(min(lk.right.percent-page[1].percent, 100))
		if keptLines(form.Table[n]) {
			p.Breaks = form.Lines[i].Breaks
		}
		if p.IsZero() {
			continue
		}
		if out == nil {
			out = make([]fbutils.Placement, len(parsed))
		}
		out[i] = p
	}
	return out
}

// placeOf gives where a line stands as the book's styles ask, for
// fbutils.Layout.Place: ok is false for a line that stands where the
// reader puts it.
func (b *Book) placeOf(line int) (fbutils.Placement, bool) {
	if line < len(b.placed) && !b.placed[line].IsZero() {
		return b.placed[line], true
	}
	return fbutils.Placement{}, false
}
