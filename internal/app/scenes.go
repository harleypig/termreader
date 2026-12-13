package app

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// What a book's styles add before and after a block (#190): the form
// carries what ::before and ::after add as the book writes it
// (fbutils.Generated), and the layout part of readerBookStyles draws what
// a terminal can of it, in rows that hold no text of the book
// (fbutils.Layout.Scenes):
//
//   - a block of its own (display block, flow-root, list-item, flex, grid
//     or table) whose content is text in quotes: the text, in the middle
//     of a row of its own, as a scene break's "* * *";
//   - one whose content is "" with a border above or below: a line across
//     (fbutils.RuleAcross), as wide as its width says, in the middle of
//     the row; without a width, across the whole row;
//   - a block that holds no text and draws a border above or below, which
//     the form gives the next line (an empty <div> drawn as a line): the
//     same line;
//   - an <hr> whose look draws a border above or below: the line in the
//     <hr>'s own empty row, which keeps its place.
//
// Text added in the line (any other display), and content the reader
// cannot read as text (counter(), attr(), open-quote, url()), is not
// drawn: the text of a line is the book's (#195), and -styles and
// -show-passed-over say how many lines have it. Content "" with no border
// draws nothing, as q::before { content: "" } asks.

// blockShown is the display words of a generated block that stands in a
// row of its own.
var blockShown = map[string]bool{
	"block": true, "flow-root": true, "list-item": true, "flex": true, "grid": true, "table": true,
}

// sceneOf returns what a terminal draws of what a book's styles add before
// or after a block, and whether it adds text that is not drawn.
func sceneOf(g fbutils.Generated) (fbutils.Scene, bool) {
	if g.IsZero() {
		return fbutils.Scene{}, false
	}
	text, readable := "", true
	if g.Content != "" {
		text, readable = contentText(g.Content)
	}
	display, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(g.Display)), " ")
	if !blockShown[display] {
		return fbutils.Scene{}, text != "" || !readable
	}
	if !readable {
		return fbutils.Scene{}, true
	}
	sc := sceneWidth(g.Width)
	if text != "" {
		sc.Text = text
		return sc, false
	}
	sc.Rule = drawn(g.Border[0]) || drawn(g.Border[2])
	if !sc.Rule {
		return fbutils.Scene{}, false
	}
	return sc, false
}

// sceneWidth returns a scene as wide as a width a book writes: in cells and
// percent of the row, none for the whole row.
func sceneWidth(l fbutils.Length) fbutils.Scene {
	cells, percent := across(l)
	return fbutils.Scene{Cells: int16(min(max(cells, 0), math.MaxInt16)), Percent: uint8(min(max(percent, 0), 100))}
}

// ruleOf returns the line drawn in the empty row of an <hr> whose look is
// s: a line across where it draws a border above or below, as wide as its
// width.
func ruleOf(s *fbutils.Style) fbutils.Scene {
	if !drawn(s.Border[0]) && !drawn(s.Border[2]) {
		return fbutils.Scene{}
	}
	sc := sceneWidth(writtenLength(fbutils.OtherValue(s.Other, "width")))
	sc.Rule = true
	return sc
}

// writtenLength returns a length as a book writes it ("25%", "10em"); not
// said for anything else.
func writtenLength(v string) fbutils.Length {
	v = strings.TrimSpace(v)
	end := 0
	for end < len(v) && (v[end] >= '0' && v[end] <= '9' || v[end] == '.') {
		end++
	}
	n, err := strconv.ParseFloat(v[:end], 64)
	if err != nil {
		return fbutils.Length{}
	}
	return fbutils.Length{Num: n, Unit: strings.ToLower(v[end:]), Said: true}
}

// contentText returns the text a content value as a book writes it draws:
// its strings in quotes, one after another, their escapes read, each run
// of spaces and characters that draw nothing one space. ok is false for a
// value that holds anything but strings.
func contentText(content string) (text string, ok bool) {
	var out strings.Builder
	s := strings.TrimSpace(content)
	for s != "" {
		q := s[0]
		if q != '"' && q != '\'' {
			return "", false
		}
		i, closed := 1, false
		for i < len(s) && !closed {
			switch c := s[i]; {
			case c == q:
				closed = true
				i++
			case c == '\\' && i+1 < len(s):
				r, n := cssEscape(s[i+1:])
				if r >= 0 {
					out.WriteRune(r)
				}
				i += 1 + n
			default:
				r, n := utf8.DecodeRuneInString(s[i:])
				out.WriteRune(r)
				i += n
			}
		}
		if !closed {
			return "", false
		}
		s = strings.TrimLeft(s[i:], " \t\n\r\f")
	}

	drawn := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || fbutils.Invisible(r) || unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, out.String())
	return strings.Join(strings.Fields(drawn), " "), true
}

// cssEscape reads the escape after a backslash in a CSS string: up to six
// hex digits and one white space after them, a character, or a line break
// that goes on to the next line (-1, nothing written). It returns the
// character and the bytes read.
func cssEscape(s string) (rune, int) {
	n := 0
	for n < len(s) && n < 6 && strings.IndexByte("0123456789abcdefABCDEF", s[n]) >= 0 {
		n++
	}
	if n == 0 {
		if s[0] == '\n' {
			return -1, 1
		}
		r, size := utf8.DecodeRuneInString(s)
		return r, size
	}
	v, _ := strconv.ParseUint(s[:n], 16, 32)
	r := rune(v)
	if r == 0 || r > unicode.MaxRune || r >= 0xD800 && r <= 0xDFFF {
		r = utf8.RuneError
	}
	if n < len(s) && strings.IndexByte(" \t\n\r\f", s[n]) >= 0 {
		n++
	}
	return r, n
}

// bookScenes is what is drawn by the lines of a book that is no text of
// it, by the index of each line, and how many lines have text added that
// is not drawn.
type bookScenes struct {
	lines   map[int]fbutils.Scenes
	undrawn int
}

// note says how many lines have text added that is not drawn; "" for none.
func (b bookScenes) note() string {
	if b.undrawn == 0 {
		return ""
	}
	return fmt.Sprintf("%s with text added by ::before or ::after in the line, which is not drawn", plural(b.undrawn, "line"))
}

// formScenes returns what is drawn by each line of a book that is no text
// of it, as the form of its styles says (the package notes above). A line
// past the form's lines, or one with the looks of its tags, draws nothing.
func formScenes(parsed []fbutils.Line, form *fbutils.Styles) bookScenes {
	// a scene depends on the look alone, so each look of the table is
	// worked out once, when a line first has it
	type look struct {
		before, after, rule     fbutils.Scene
		undrawn, done, ruleDone bool
	}
	looks := make([]look, len(form.Table))
	lookOf := func(n int) *look {
		lk := &looks[n]
		if !lk.done {
			s := form.Table[n]
			var u1, u2 bool
			lk.before, u1 = sceneOf(s.Before)
			lk.after, u2 = sceneOf(s.After)
			lk.undrawn, lk.done = u1 || u2, true
		}
		return lk
	}

	var out bookScenes
	for i := range parsed {
		if i >= len(form.Lines) || form.Lines[i].Tags {
			continue
		}
		ll := form.Lines[i]
		var sc fbutils.Scenes
		undrawn := false
		if n := ll.Style; n > 0 && n < len(looks) {
			lk := lookOf(n)
			sc.Before, sc.After, undrawn = lk.before, lk.after, lk.undrawn
			if parsed[i].Kind == fbutils.EmptyLine {
				if !lk.ruleDone {
					lk.rule, lk.ruleDone = ruleOf(&form.Table[n]), true
				}
				sc.Here = lk.rule
			}
		}
		// what a stretch's element adds stands in the line: never drawn
		for _, st := range ll.Styles {
			if n := st.Style; n > 0 && n < len(looks) {
				lk := lookOf(n)
				undrawn = undrawn || lk.undrawn || !lk.before.IsZero() || !lk.after.IsZero()
			}
		}
		if undrawn {
			out.undrawn++
		}
		if sc == (fbutils.Scenes{}) {
			continue
		}
		if out.lines == nil {
			out.lines = map[int]fbutils.Scenes{}
		}
		out.lines[i] = sc
	}
	return out
}

// writeScenes writes for -styles how many lines of a book draw a scene
// with the layout part on, and how many have text added that is not drawn.
func writeScenes(w io.Writer, b bookScenes) {
	if len(b.lines) == 0 && b.undrawn == 0 {
		fmt.Fprint(w, "\nAdded before and after: none\n")
		return
	}
	fmt.Fprintf(w, "\nAdded before and after: drawn by %s\n", plural(len(b.lines), "line"))
	if note := b.note(); note != "" {
		fmt.Fprintf(w, "  %s\n", note)
	}
}

// scenesOf gives what is drawn by a line that is no text of the book, for
// fbutils.Layout.Scenes.
func (b *Book) scenesOf(line int) (fbutils.Scenes, bool) {
	sc, ok := b.scenes[line]
	return sc, ok
}
