package app

import (
	cf "github.com/harleypig/termreader/internal/config"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// Links shown with their address (#193): the parsers hand on every link of
// a book with its address (fbutils.Link), those inside the book as well,
// and the reader decides here which of them show their address. With
// readerLinks on, FormatLayout is given them (fbutils.Layout.Links) and
// shows each as [text](address); its rows keep the places of the book's
// own text, so a saved place, a search and the table of contents are the
// same with the setting on and off. The copy key copies the addresses on
// the screen with the text (ScreenText).

// linksShown returns the links of the line ind of the book whose address
// the reader shows, for fbutils.Layout.Links: those that lead out of the
// book (outward), but a link without text and one whose text is its
// address, which is shown once, as it is in the book. Each address is
// given without the characters the parser leaves out of the text of a book
// (visible), the escape character among them, so that none reaches the
// terminal; an address left empty so is not shown.
func (b *Book) linksShown(ind int) []fbutils.Link {
	if ind < 0 || ind >= len(b.parsed) {
		return nil
	}
	line := &b.parsed[ind]
	var shown []fbutils.Link
	for _, l := range line.Links {
		if l.Start < 0 || l.Start >= l.End || l.End > len(line.Text) || !outward(l.Href) {
			continue
		}
		if line.Text[l.Start:l.End] == l.Href {
			continue
		}
		if l.Href = visible(l.Href); l.Href == "" {
			continue
		}
		shown = append(shown, l)
	}
	return shown
}

// outward tells whether an address leads out of the book: it begins with
// a scheme, a letter and then letters, digits, "+", "-" or "." up to a
// colon, as https:, mailto: and every other kind of address. An address
// inside the book ("#n1", "notes.xhtml#n1") has none. The rest of the
// address is not looked at: javascript: or any other scheme is shown as it
// is written, as text.
func outward(href string) bool {
	for i, r := range href {
		switch {
		case r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z':
		case i > 0 && (r >= '0' && r <= '9' || r == '+' || r == '-' || r == '.'):
		case i > 0 && r == ':':
			return true
		default:
			return false
		}
	}
	return false
}

// ToggleLinks turns readerLinks on where it is off and off where it is on,
// for this run only, as the key l in the reader does, in a reader whose
// text is width characters wide in all, and returns the book as it is
// shown then. Nothing is written: the settings screen lists the new value
// as kept for this run, where it can be saved. The book is formatted
// again and the line at the top is the one that holds the place, as
// Configure does.
func (s *Session) ToggleLinks(width int) BookView {
	value := "on"
	if s.conf.Links {
		value = "off"
	}
	conf, err := s.conf.WithChanges([]cf.Change{{Name: "readerLinks", Value: value}}, false)
	if err != nil {
		return s.view()
	}
	return s.Configure(conf, width).Book
}
