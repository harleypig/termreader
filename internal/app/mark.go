package app

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/harleypig/termreader/internal/common"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// The mark of a place is what keeps it on its text when the file of the
// book is made again with more or other text (issue #173): the paragraph at
// the saved number is checked against it, and if it is another text the
// book is searched for the marked one.
//
// The mark is three fingerprints joined by dots: of the line of the book
// the place is in, of the nearest line before it that has text, and of the
// nearest line after it that has text. A fingerprint that does not exist
// (no such line, or a line without text) is empty, so a mark always has
// two dots. Its definition is saved in the library and in the last file and
// must never change: TestTextMarkKnownValues pins it.

// textMark returns the fingerprint of the text of a line of a book: the
// first 8 bytes of the SHA-256 of the text, as 16 lowercase hexadecimal
// digits. The text is taken as the parser gives it (fb2text.Line.Text,
// without its emphasis or kind), and white space is normalised first: every
// run of Unicode white space becomes one space, and there is none at the
// start or the end. Nothing else is changed: not the case, not the Unicode
// normalisation form. A text that is only white space has the empty
// fingerprint.
func textMark(text string) string {
	normal := strings.Join(strings.Fields(text), " ")
	if normal == "" {
		return ""
	}

	sum := sha256.Sum256([]byte(normal))
	return hex.EncodeToString(sum[:8])
}

// placeMark returns the mark of the place at a line of the book (see
// above); the empty string for a line outside it.
func placeMark(lines []fbutils.Line, line int) string {
	if line < 0 || line >= len(lines) {
		return ""
	}

	var before, after string
	for i := line - 1; i >= 0 && before == ""; i-- {
		before = textMark(lines[i].Text)
	}
	for i := line + 1; i < len(lines) && after == ""; i++ {
		after = textMark(lines[i].Text)
	}
	return textMark(lines[line].Text) + "." + before + "." + after
}

// followMark returns where a saved place is in the book as it is now, and
// whether its mark decided that. A place without a mark, or one whose mark
// is that of the line at its number, is where it was: this is what a book
// whose file has not changed gives. Else the book is searched:
//
//  1. A line with the text of the place: the one whose neighbours agree
//     with the mark best, and of those the nearest to the saved number, the
//     earlier of two as near. The character in it stays. A line without
//     text is taken so only if a neighbour agrees. A line has the text of
//     a fingerprint also where its text with what the display draws in it
//     (fbutils.DrawnText: a list's marker, the bar between two cells,
//     quotation marks) has it: the text the EPUB parser wrote into the
//     line before the display drew them (#190). A place found so moves to
//     the character of the text it was on, and one on what is drawn to the
//     character it is drawn before.
//  2. Else, the text of the place has been changed: the line after the
//     nearest line with the text of the neighbour before, or the line
//     before the nearest one with the text of the neighbour after,
//     whichever is nearer to the saved number. The character is kept as
//     far as that line is long; where the line is the text of the place
//     with words put before it (ownShift), it is moved past them.
//  3. Else the saved number decides, as for a place without a mark; where
//     the line at the number is the text of the place with words put
//     before it, the character is moved past them, and the mark decided.
func followMark(lines []fbutils.Line, place common.Place) (common.Place, bool) {
	parts := strings.Split(place.Mark, ".")
	if len(parts) != 3 || placeMark(lines, place.Paragraph) == place.Mark {
		return place, false
	}
	own, before, after := parts[0], parts[1], parts[2]

	// drawn[i] is the fingerprint of the text of line i with what is drawn
	// in it, where something is; "" elsewhere
	marks, drawn := make([]string, len(lines)), make([]string, len(lines))
	for i, l := range lines {
		marks[i] = textMark(l.Text)
		if text, chars := fbutils.DrawnText(l); chars != nil {
			drawn[i] = textMark(text)
		}
	}
	// prev[i] and next[i] are the nearest lines before and after i that
	// have text; -1 and len(lines) where there is none.
	prev, next := make([]int, len(lines)), make([]int, len(lines))
	last := -1
	for i := range lines {
		prev[i] = last
		if marks[i] != "" {
			last = i
		}
	}
	last = len(lines)
	for i := len(lines) - 1; i >= 0; i-- {
		next[i] = last
		if marks[i] != "" {
			last = i
		}
	}
	markAt := func(i int) string {
		if i < 0 || i >= len(lines) {
			return ""
		}
		return marks[i]
	}
	// agrees tells whether line i has the text of the fingerprint mark,
	// as it is or with what is drawn in it; no line (-1) agrees with "".
	agrees := func(i int, mark string) bool {
		return markAt(i) == mark || mark != "" && i >= 0 && i < len(lines) && drawn[i] == mark
	}

	// nearer tells whether line i is nearer to the saved number than line
	// j, or as near and earlier; any line is nearer than none (-1).
	nearer := func(i, j int) bool {
		if j < 0 {
			return true
		}
		di, dj := abs(i-place.Paragraph), abs(j-place.Paragraph)
		return di < dj || di == dj && i < j
	}

	best, bestScore := -1, -1
	for i := range lines {
		if !agrees(i, own) {
			continue
		}
		score := 0
		if agrees(prev[i], before) {
			score++
		}
		if agrees(next[i], after) {
			score++
		}
		if own == "" && score == 0 {
			continue
		}
		if score > bestScore || score == bestScore && nearer(i, best) {
			best, bestScore = i, score
		}
	}
	if best >= 0 && marks[best] != own {
		return common.Place{Paragraph: best, Offset: drawnOffset(lines[best], place.Offset)}, true
	}
	if best >= 0 {
		return common.Place{Paragraph: best, Offset: place.Offset}, true
	}

	best = -1
	for i := range lines {
		if marks[i] == "" {
			continue
		}
		if before != "" && agrees(i, before) && next[i] < len(lines) && nearer(next[i], best) {
			best = next[i]
		}
		if after != "" && agrees(i, after) && prev[i] >= 0 && nearer(prev[i], best) {
			best = prev[i]
		}
	}
	if best >= 0 {
		if shift, ok := ownShift(lines[best].Text, own); ok {
			return common.Place{Paragraph: best, Offset: place.Offset + shift}, true
		}
		length := len([]rune(lines[best].Text))
		return common.Place{Paragraph: best, Offset: min(place.Offset, length)}, true
	}

	if place.Paragraph >= 0 && place.Paragraph < len(lines) {
		if shift, ok := ownShift(lines[place.Paragraph].Text, own); ok && shift > 0 {
			return common.Place{Paragraph: place.Paragraph, Offset: place.Offset + shift}, true
		}
	}
	return place, false
}

// drawnOffset returns the character of a line's text that the character
// offset of its text with what is drawn in it shows (fbutils.DrawnText):
// for a drawn one, the character it is drawn before. An offset past that
// text keeps its distance from the end.
func drawnOffset(l fbutils.Line, offset int) int {
	_, chars := fbutils.DrawnText(l)
	switch {
	case chars == nil || offset < 0:
		return offset
	case offset < len(chars):
		return chars[offset]
	}
	return offset - len(chars) + utf8.RuneCountInString(l.Text)
}

// heldText tells whether a line has the text own is the fingerprint of
// (textMark), as it is or with what the display draws in it
// (fbutils.DrawnText, #190).
func heldText(l fbutils.Line, own string) bool {
	if textMark(l.Text) == own {
		return true
	}
	text, chars := fbutils.DrawnText(l)
	return own != "" && chars != nil && textMark(text) == own
}

// maxAddedWords is the most words a later version may have put before the
// text of a place for ownShift to find that text after them: a list's
// marker, a note's number, a label, are one or two.
const maxAddedWords = 8

// ownShift tells whether a line's text is the text own is the fingerprint
// of (textMark), or ends with it after at most maxAddedWords words that a
// later version put before it (#160), and returns how many characters
// (runes) come before it then: what a character of the old text is moved
// by. A text own is no fingerprint of gives 0 and false.
func ownShift(text, own string) (int, bool) {
	if textMark(text) == own {
		return 0, true
	}
	if own == "" {
		return 0, false
	}

	runes, words, space := 0, 0, true
	for i, r := range text {
		if unicode.IsSpace(r) {
			space = true
		} else if space {
			space = false
			// the first word begins the whole text, which is not own
			if words > 0 && textMark(text[i:]) == own {
				return runes, true
			}
			words++
			if words > maxAddedWords {
				break
			}
		}
		runes++
	}
	return 0, false
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
