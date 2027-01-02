package fb2text

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// What FormatLayout draws for what a line or a mark of it says (#190): a
// list's marker before the first text of an item (Line.Begins), a bar
// before the text of a table cell where two cells of a row meet (Cell),
// and straight quotation marks around a quotation (Quoted). The text of a
// line is the book's (#195), so none of them is in it; they are put into
// the text as a link's address is (links.go), before the text is broken
// into rows, so that a row holds them as it holds a word, and each carries
// a RowMark of the kind Drawn. A row's Offset stays a place in the book's
// own text.
//
// A mark of the book on the text a quotation mark stands by does not cover
// the quotation mark: it begins after what is put in where it begins and
// ends before what is put in where it ends (marksWithAdditions).

// The ranks of additions at one byte (addition): a cell's bar first, then
// a list's marker (a list in a cell is "| - "), then a link's bracket, then
// a quotation mark; of two that close, the other way round.
const (
	rankCell = iota
	rankMarker
	rankLink
	rankQuote
)

// ItemMarker returns what FormatLayout draws before the first text of an
// item of a list of the given kind, numbered number, whose list style (CSS
// list-style-type) is style, as far as a terminal can show it:
//
//   - "none": nothing;
//   - "disc", "circle", "square": "• ", "◦ ", "▪ ";
//   - "decimal" and "decimal-leading-zero": "3. ", "03. ";
//   - "lower-roman", "upper-roman": "iii. ", "III. ", for 1 to 3999;
//   - "lower-alpha" or "lower-latin", "upper-alpha" or "upper-latin":
//     "c. ", "C. ", after "z" "aa", for 1 and more;
//   - "lower-greek": "γ. ", for 1 and more;
//   - anything else, "" included: the reader's own, "- " for an unordered
//     list and "3. " for an ordered one.
//
// A number a style cannot write is written as decimal. NotItem gives "".
func ItemMarker(kind ListKind, number int32, style string) string {
	if kind == NotItem {
		return ""
	}
	n := int(number)
	switch style {
	case "none":
		return ""
	case "disc":
		return "• "
	case "circle":
		return "◦ "
	case "square":
		return "▪ "
	case "decimal":
		return strconv.Itoa(n) + ". "
	case "decimal-leading-zero":
		if n < 0 {
			return "-" + leadingZero(-n) + ". "
		}
		return leadingZero(n) + ". "
	case "lower-roman", "upper-roman":
		if n >= 1 && n <= 3999 {
			r := roman(n)
			if style == "lower-roman" {
				r = strings.ToLower(r)
			}
			return r + ". "
		}
		return strconv.Itoa(n) + ". "
	case "lower-alpha", "lower-latin", "upper-alpha", "upper-latin":
		letters := latinLetters
		if style == "upper-alpha" || style == "upper-latin" {
			letters = strings.ToUpper(latinLetters)
		}
		return alphabetic(n, []rune(letters)) + ". "
	case "lower-greek":
		return alphabetic(n, []rune(greekLetters)) + ". "
	}
	if kind == Ordered {
		return strconv.Itoa(n) + ". "
	}
	return "- "
}

// The letters of the alphabetic list styles, in order.
const (
	latinLetters = "abcdefghijklmnopqrstuvwxyz"
	greekLetters = "αβγδεζηθικλμνξοπρστυφχψω"
)

// leadingZero writes n, 0 or more, in at least two digits.
func leadingZero(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// roman writes n, 1 to 3999, in capital Roman numerals.
func roman(n int) string {
	values := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	numerals := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	var out strings.Builder
	for i, v := range values {
		for ; n >= v; n -= v {
			out.WriteString(numerals[i])
		}
	}
	return out.String()
}

// alphabetic writes n as CSS's alphabetic counters do: a to z, then aa,
// ab and so on; n below 1 in decimal.
func alphabetic(n int, letters []rune) string {
	if n < 1 {
		return strconv.Itoa(n)
	}
	var out []rune
	for n > 0 {
		n--
		out = append(out, letters[n%len(letters)])
		n /= len(letters)
	}
	slices.Reverse(out)
	return string(out)
}

// drawnAdditions returns what is drawn in line, whose item's list style
// is style (ItemMarker), as additions of the kind Drawn: the marker, a bar
// before each Cell mark and quotation marks around each Quoted mark, but
// for those unquoted, where not nil, leaves out by the mark's index
// (Layout.Unquoted). A mark that is empty, outside the text or splits a
// character draws nothing.
func drawnAdditions(line Line, style string, unquoted func(mark int) (open, close bool)) []addition {
	var adds []addition
	if m := ItemMarker(line.Begins, line.Number, style); m != "" {
		adds = append(adds, addition{at: 0, text: m, kind: Drawn, to: math.MaxInt, rank: rankMarker})
	}
	text := line.Text
	for i, m := range line.Marks {
		if m.Kind != Cell && m.Kind != Quoted {
			continue
		}
		if m.Start < 0 || m.Start >= m.End || m.End > len(text) ||
			!utf8.RuneStart(text[m.Start]) || m.End < len(text) && !utf8.RuneStart(text[m.End]) {
			continue
		}
		if m.Kind == Cell {
			adds = append(adds, addition{at: m.Start, text: "| ", kind: Drawn, from: m.Start, to: math.MaxInt, rank: rankCell})
			continue
		}
		noOpen, noClose := false, false
		if unquoted != nil {
			noOpen, noClose = unquoted(i)
		}
		if !noOpen {
			adds = append(adds, addition{at: m.Start, text: `"`, kind: Drawn, from: m.Start, to: m.End, rank: rankQuote})
		}
		if !noClose {
			adds = append(adds, addition{at: m.End, text: `"`, kind: Drawn, close: true, from: m.Start, to: m.End, rank: rankQuote})
		}
	}
	return adds
}

// additions returns what FormatLayout puts into the text of the line ind
// of parsed, in order (addition): what is drawn for it (drawnAdditions),
// in the list style Layout.ListStyle gives and without the quotation marks
// Layout.Unquoted leaves out, and the addresses of its links
// shown with them (Layout.Links), with the glue of those (linkAdditions).
func (layout *Layout) additions(parsed []Line, ind int) ([]addition, rune) {
	line := parsed[ind]
	style := ""
	if layout.ListStyle != nil && line.Begins != NotItem {
		style, _ = layout.ListStyle(ind)
	}
	var unquoted func(mark int) (open, close bool)
	if layout.Unquoted != nil {
		unquoted = func(mark int) (open, close bool) { return layout.Unquoted(ind, mark) }
	}
	adds := drawnAdditions(line, style, unquoted)
	var glue rune
	if layout.Links != nil {
		var links []addition
		links, glue = linkAdditions(line.Text, layout.Links(ind))
		adds = append(adds, links...)
	}
	if len(adds) > 1 {
		slices.SortStableFunc(adds, compareAdditions)
	}
	return adds, glue
}

// DrawnText returns the text of a line as FormatLayout shows it in the
// reader's own markers, with what it draws in the line put in (Quoted,
// Cell, Line.Begins), and for each character (rune) of that text the
// character of the line's Text it shows: for a character that is drawn,
// the one it is drawn before, or the length of Text after the last. chars
// is nil where nothing is drawn, and the text is Text.
//
// It is the text the EPUB parser wrote into a line before the display drew
// these (#190), so a place taken in that text is found in this one.
func DrawnText(l Line) (text string, chars []int) {
	adds := drawnAdditions(l, "", nil)
	if len(adds) == 0 {
		return l.Text, nil
	}
	slices.SortStableFunc(adds, compareAdditions)

	book, at := 0, 0
	for _, a := range adds {
		for range l.Text[at:a.at] {
			chars = append(chars, book)
			book++
		}
		at = a.at
		for range a.text {
			chars = append(chars, book)
		}
	}
	for range l.Text[at:] {
		chars = append(chars, book)
		book++
	}
	return withAdditions(l.Text, adds), chars
}
