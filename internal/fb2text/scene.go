package fb2text

import "strings"

// What a book's styles add before and after a block as a block of its own
// (#190): a scene break's "* * *", or a short line across where an <hr>
// stands. The caller decides what of it is drawn and gives it as a Scene
// (Layout.Scenes); the formatter puts it in a row of its own, which holds
// no text of the book and no place (SceneAbove, SceneBelow), or in the
// empty row of an EmptyLine. The text of no line is changed by it.

// Scene is what a row draws that is no text of the book. The zero Scene
// draws nothing.
type Scene struct {
	// Text, where not empty, is drawn in the middle of the scene's width,
	// cut to it. It is to be one row of printable characters.
	Text string
	// Rule, where Text is empty, draws a line of RuleAcross across the
	// scene's width, in the middle of the row.
	Rule bool
	// Cells and Percent are the scene's width: Cells plus Percent percent
	// of the width of the row, within the width; 0 and 0 is the whole
	// width.
	Cells   int16
	Percent uint8
}

// Scenes are what is drawn by a line: Before in a row of its own above
// the line's rows, After in one below them, and Here in the empty row of
// an EmptyLine (a line of any other kind draws no Here).
type Scenes struct {
	Before, Here, After Scene
}

// RuleAcross is the character of the line a Scene's Rule draws, as a
// box's frame draws its top.
const RuleAcross = "─"

// IsZero tells whether the scene draws nothing.
func (s Scene) IsZero() bool {
	return s.Text == "" && !s.Rule
}

// row returns the text of a row width cells wide that draws the scene.
func (s Scene) row(width int) string {
	w := max(int(s.Cells), 0) + int(s.Percent)*width/100
	if w <= 0 || w > width {
		w = width
	}
	if s.Text == "" {
		return center(strings.Repeat(RuleAcross, w), width)
	}

	text := s.Text
	cells := 0
	for i := 0; i < len(text); {
		size, c := TerminalCells(text[i:])
		if cells+c > w {
			text = text[:i]
			break
		}
		cells += c
		i += size
	}
	return center(text, width)
}
