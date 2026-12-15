package app

import (
	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// The markers of a list's items (#190): the text of a line holds none
// (fbutils.Line.Begins), and fbutils.FormatLayout draws one before the
// first text of each item. Where the layout part of readerBookStyles is on,
// it draws the one the book's styles ask for (CSS list-style-type, which
// passes from a list to its items), as far as a terminal can show it
// (fbutils.ItemMarker); elsewhere, and where the book asks for none, the
// reader's own: "- " and "1. ".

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
