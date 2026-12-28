package fb2text

import (
	"os"
	"strconv"
	"unicode"
	"unicode/utf8"

	"github.com/clipperhouse/displaywidth"
)

// measure tells how text begins on a terminal: size is the number of bytes
// of its first character as the terminal draws it (a grapheme cluster: a
// letter with its combining marks, an emoji made of several characters), and
// cells is the number of cells that character takes, 0, 1 or 2. For empty
// text it returns 0, 0.
type measure func(text string) (size, cells int)

// TerminalCells tells how text begins on a terminal: the number of bytes of
// its first character as the terminal draws it, and the cells that
// character takes (see measure). It is the measure the formatter uses, and
// the one to count with wherever text has to fit the rows the formatter
// makes. Characters and widths are those of displaywidth, which the display
// counts with as well, except that a control character takes one cell,
// because the display draws a space for it, and so does an emoji selector
// without a character before it (emojiSelector).
func TerminalCells(text string) (size, cells int) {
	return measureWith(cellOptions, text)
}

// cellOptions are the widths TerminalCells counts with. A character of
// ambiguous width (Cyrillic, Greek, many symbols) takes two cells where the
// environment variable RUNEWIDTH_EASTASIAN says so, because the display
// then counts it so.
var cellOptions = displaywidth.Options{EastAsianWidth: ambiguousIsWide(os.Getenv("RUNEWIDTH_EASTASIAN"))}

// ambiguousIsWide reads a value of RUNEWIDTH_EASTASIAN the way the display's
// library (github.com/charmbracelet/x/ansi) reads it: what strconv.ParseBool
// takes as true is on, anything else is off.
func ambiguousIsWide(value string) bool {
	wide, _ := strconv.ParseBool(value)
	return wide
}

// emojiSelector (VARIATION SELECTOR-16) asks for the character before it as
// an emoji, two cells wide. At the beginning of a text it takes no cell of
// its own, but it widens the space a row puts before that text by one (#300).
const emojiSelector = '\ufe0f'

// measureWith is TerminalCells with the widths of options.
func measureWith(options displaywidth.Options, text string) (size, cells int) {
	if text == "" {
		return 0, 0
	}

	// Printable ASCII followed by more ASCII is one cell, and most text of
	// most books is that.
	if c := text[0]; c >= ' ' && c < utf8.RuneSelf && c != 0x7f && (len(text) == 1 || text[1] < utf8.RuneSelf) {
		return 1, 1
	}

	g := options.StringGraphemes(text)
	g.Next()
	cluster := g.Value()
	r, _ := utf8.DecodeRuneInString(cluster)
	if unicode.IsControl(r) {
		// A control character is a cluster of its own, or CR LF.
		return len(cluster), utf8.RuneCountInString(cluster)
	}
	if r == emojiSelector {
		return len(cluster), max(g.Width(), 1)
	}
	return len(cluster), g.Width()
}

// cellsOf returns the number of cells text takes on a terminal.
func cellsOf(text string, m measure) int {
	cells := 0
	for len(text) > 0 {
		size, w := m(text)
		cells += w
		text = text[size:]
	}
	return cells
}

// MaxQuoted is the most columns of a terminal a message quotes of a name or
// a value it was given.
const MaxQuoted = 60

// Shortened returns s cut to the characters, as the terminal draws them
// (TerminalCells), that fit in MaxQuoted columns, with "…" after them where
// it was cut: so a name a message quotes, which may be as long as anything
// a file holds, keeps the message to a line or two, and a letter keeps its
// combining marks.
func Shortened(s string) string {
	cells := 0
	for i := 0; i < len(s); {
		size, w := TerminalCells(s[i:])
		if cells+w > MaxQuoted {
			return s[:i] + "…"
		}
		cells += w
		i += size
	}
	return s
}
