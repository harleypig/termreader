package app

import (
	"strings"

	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// The markers of a list's items (#190): the text of a line holds none
// (fbutils.Line.Begins), and fbutils.FormatLayout draws one before the
// first text of each item. Where the layout part of readerBookStyles is on,
// it draws the one the book's styles ask for (CSS list-style-type, which
// passes from a list to its items), as far as a terminal can show it
// (fbutils.ItemMarker); elsewhere, and where the book asks for none, the
// reader's own: "- " and "1. ".
//
// The quotation marks around a quotation (fbutils.Quoted) are left out in
// the same way where the book's styles say that nothing stands there:
// q::before { content: "" }, or none. Text a book puts there instead is
// drawn no more than any other added in the line (scenes.go), and the
// reader's own marks stay.

// formListStyles returns the list style the form gives each line that
// begins an item of a list, by its index; nil where it gives none. A line
// past the form's lines, or one with the looks of its tags, has none.
func formListStyles(parsed []fbutils.Line, form *fbutils.Styles) map[int]string {
	var out map[int]string
	for i := range parsed {
		if parsed[i].Begins == fbutils.NotItem || i >= len(form.Lines) || form.Lines[i].Tags {
			continue
		}
		n := form.Lines[i].Style
		if n <= 0 || n >= len(form.Table) || form.Table[n].ListStyle == "" {
			continue
		}
		if out == nil {
			out = map[int]string{}
		}
		out[i] = form.Table[n].ListStyle
	}
	return out
}

// listStyleOf gives the list style of a line that begins an item of a
// list, for fbutils.Layout.ListStyle.
func (b *Book) listStyleOf(line int) (string, bool) {
	style, ok := b.listStyles[line]
	return style, ok
}

// unquoted is which quotation marks of a quotation are not drawn.
type unquoted struct {
	open, close bool
}

// formUnquoted returns the quotations that the form draws without one of
// their quotation marks, or without both, by the line and the index of the
// mark; nil where there are none.
func formUnquoted(parsed []fbutils.Line, form *fbutils.Styles) map[[2]int]unquoted {
	var out map[[2]int]unquoted
	for i := range parsed {
		if i >= len(form.Lines) || form.Lines[i].Tags {
			continue
		}
		for _, q := range form.Lines[i].Quotes {
			u := unquoted{open: addsNothing(q.Before), close: addsNothing(q.After)}
			if u == (unquoted{}) {
				continue
			}
			if out == nil {
				out = map[[2]int]unquoted{}
			}
			out[[2]int{i, q.Mark}] = u
		}
	}
	return out
}

// addsNothing tells that a content value a book writes for ::before or
// ::after puts nothing there: an empty string, or a word that is none for
// them. "" is not said, and revert gives the browser's own back.
func addsNothing(content string) bool {
	switch strings.ToLower(content) {
	case "", "revert":
		return false
	case "none", "normal", "initial", "unset", "inherit":
		return true
	}
	text, readable := contentText(content)
	return readable && text == ""
}

// unquotedOf tells which quotation marks of a quotation are not drawn, for
// fbutils.Layout.Unquoted.
func (b *Book) unquotedOf(line, mark int) (open, close bool) {
	u := b.unquoted[[2]int{line, mark}]
	return u.open, u.close
}
