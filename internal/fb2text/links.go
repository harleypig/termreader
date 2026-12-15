package fb2text

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"
)

// A link shown with its address (#193): FormatLayout shows the links its
// caller names (Layout.Links) as [text](address), and so puts characters
// into the rows that the book does not have. They are put in before the
// text is broken into rows, so that a row holds them as it holds a word,
// and are told apart from the book's own text by a RowMark of the kind
// Added on each, so that a caller that reads the rows for the book's text
// (a search, copying) can leave them out. A row's Offset stays a place in
// the book's own text: a row that begins inside what was added has the
// place of the character it was put in before.

// addition is text FormatLayout puts into the text of a line: before the
// byte at of the line's text, or after its last byte where at is its
// length. kind is the RowMark kind it carries, Added for a link's address
// and Drawn for what drawn.go draws. Of two additions at one byte, the one
// that closes a part of the text (close) comes first, and of two that
// close, the one whose part began later (from), and then the higher rank;
// of two that open, the one whose part ends later (to), and then the lower
// rank. So parts nest: what opens first closes last.
type addition struct {
	at       int
	text     string
	kind     MarkKind
	close    bool
	from, to int
	rank     int
}

// compareAdditions orders additions as addition says.
func compareAdditions(a, b addition) int {
	if c := cmp.Compare(a.at, b.at); c != 0 {
		return c
	}
	if a.close != b.close {
		return -cmp.Compare(boolInt(a.close), boolInt(b.close))
	}
	if a.close {
		if c := cmp.Compare(b.from, a.from); c != 0 {
			return c
		}
		return cmp.Compare(b.rank, a.rank)
	}
	if c := cmp.Compare(b.to, a.to); c != 0 {
		return c
	}
	return cmp.Compare(a.rank, b.rank)
}

// glues are characters a cell wide that wrap and Justify do not take for a
// space. An address is shown character for character, so its spaces are
// neither a place to break a row nor one to stretch: linkAdditions writes
// each of them as the first of these that no address of the line holds,
// and unglue turns them back into spaces once the rows are made.
var glues = []rune{' ', ' ', ' '}

// linkAdditions returns what shows links, links of a line whose text is
// text, as [text](address): "[" before the text of each and "](address)"
// after it, in the order of the text, and the glue its spaces are written
// as (glues); 0 where no address has a space, or every glue is in one,
// which keeps the spaces. A link without text gets none, nor does one that
// is not inside text or splits a character, nor one that begins before
// the one before it ends: one part of the text can only be shown as the
// text of one link.
func linkAdditions(text string, links []Link) ([]addition, rune) {
	byStart := func(a, b Link) int { return cmp.Compare(a.Start, b.Start) }
	if !slices.IsSortedFunc(links, byStart) {
		links = slices.Clone(links)
		slices.SortStableFunc(links, byStart)
	}

	var adds []addition
	end := 0
	spaced := false
	for _, l := range links {
		if l.Start < end || l.Start >= l.End || l.End > len(text) ||
			!utf8.RuneStart(text[l.Start]) || l.End < len(text) && !utf8.RuneStart(text[l.End]) {
			continue
		}
		adds = append(adds,
			addition{at: l.Start, text: "[", kind: Added, from: l.Start, to: l.End, rank: rankLink},
			addition{at: l.End, text: "](" + l.Href + ")", kind: Added, close: true, from: l.Start, to: l.End, rank: rankLink})
		end = l.End
		spaced = spaced || strings.ContainsRune(l.Href, ' ')
	}
	if !spaced {
		return adds, 0
	}

	for _, g := range glues {
		if slices.ContainsFunc(adds, func(a addition) bool { return strings.ContainsRune(a.text, g) }) {
			continue
		}
		for i := range adds {
			adds[i].text = strings.ReplaceAll(adds[i].text, " ", string(g))
		}
		return adds, g
	}
	return adds, 0
}

// unglue turns glue in what was added to each of made back into spaces
// (glues).
func unglue(made []Row, glue rune) {
	for i := range made {
		var chars []rune
		for _, m := range made[i].Marks {
			if m.Kind != Added {
				continue
			}
			if chars == nil {
				chars = []rune(made[i].Text)
			}
			for k := max(m.Start, 0); k < min(m.End, len(chars)); k++ {
				if chars[k] == glue {
					chars[k] = ' '
				}
			}
		}
		if chars != nil {
			made[i].Text = string(chars)
		}
	}
}

// withAdditions returns text with adds put into it.
func withAdditions(text string, adds []addition) string {
	size := len(text)
	for _, a := range adds {
		size += len(a.text)
	}
	out := make([]byte, 0, size)
	at := 0
	for _, a := range adds {
		out = append(out, text[at:a.at]...)
		out = append(out, a.text...)
		at = a.at
	}
	out = append(out, text[at:]...)
	return string(out)
}

// marksWithAdditions returns marks, the marks of a line whose text adds are
// put into, as marks of the text with them. What is put in is no text of
// the book and is in no mark of it: a mark begins after what is put in
// where it begins and ends before what is put in where it ends, and a mark
// with something put in inside it is cut in two around it. After them comes
// a mark of each of adds, of its kind.
func marksWithAdditions(marks []Mark, adds []addition) []Mark {
	shift := func(b int, after bool) int { return shiftedByte(b, adds, after) }

	out := make([]Mark, 0, len(marks)+len(adds))
	for _, m := range marks {
		start, end := m.Start, m.End
		for _, a := range adds {
			if a.at <= start || a.at >= end {
				continue
			}
			piece := m
			piece.Start, piece.End = shift(start, true), shift(a.at, false)
			out = append(out, piece)
			start = a.at
		}
		m.Start, m.End = shift(start, true), shift(end, false)
		out = append(out, m)
	}
	moved := 0
	for _, a := range adds {
		start := a.at + moved
		moved += len(a.text)
		out = append(out, Mark{Span: Span{start, start + len(a.text)}, Kind: a.kind})
	}
	return out
}

// shiftedByte returns where byte b of a line's text is in the text with
// adds put into it: after what is put in at b where after is set, else
// before it.
func shiftedByte(b int, adds []addition, after bool) int {
	moved := b
	for _, a := range adds {
		if a.at > b || a.at == b && !after {
			break
		}
		moved += len(a.text)
	}
	return moved
}

// bookOffsets makes the Offset of each of made, rows of text, the text of a
// line with adds put into it, a character of the line's own text: the one
// a row shows first, or for a row that begins inside what was put in, the
// character it was put in before. made are in the order of text.
func bookOffsets(made []Row, text string, adds []addition) {
	// the characters of the line's text before each addition, and those of
	// the text with adds before it
	type added struct{ book, shown, size int }
	at := make([]added, len(adds))
	runes, put, last := 0, 0, 0
	for i, a := range adds {
		runes += utf8.RuneCountInString(text[last:a.at])
		last = a.at
		size := utf8.RuneCountInString(a.text)
		at[i] = added{runes, runes + put, size}
		put += size
	}

	k, before := 0, 0
	for i := range made {
		o := made[i].Offset
		for k < len(at) && at[k].shown+at[k].size <= o {
			before += at[k].size
			k++
		}
		if k < len(at) && at[k].shown <= o {
			made[i].Offset = at[k].book
			continue
		}
		made[i].Offset = o - before
	}
}

// addedLast puts the marks of the kinds Added and Drawn of each of made
// after its other marks, which keep their order: a caller that looks at a
// row's first mark finds one of the book where it has any.
func addedLast(made []Row) {
	for i := range made {
		marks := made[i].Marks
		if len(marks) == 0 {
			continue
		}
		slices.SortStableFunc(marks, func(a, b RowMark) int {
			return cmp.Compare(boolInt(a.Kind == Added || a.Kind == Drawn), boolInt(b.Kind == Added || b.Kind == Drawn))
		})
	}
}

// boolInt is 1 for true and 0 for false.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
