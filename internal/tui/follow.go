package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/harleypig/termreader/internal/app"
)

// Following a link of the book (issue #289): Tab chooses the next link on
// the screen and Shift+Tab the one before, going round at the ends; the
// chosen link is drawn in reverse video and underlined (lookLink). Enter
// follows it, and Backspace goes back to the place before the last jump.
// Which links are on the screen, where a link leads and the places to go
// back to are the session's (app.Session.ScreenLinks, FollowLink, GoBack).

// linkState is the chosen link of the reader and the notice about links.
type linkState struct {
	// chosen is set while link is the chosen link: from Tab or Shift+Tab
	// until it leaves the screen, it is followed, the reader goes back or
	// Escape is pressed.
	chosen bool
	link   app.LinkRef
	// notice is what the bottom line says about the last key of links,
	// until the next key, move of the mouse or change of the terminal;
	// empty for nothing.
	notice string
}

// linkPressed returns the display after a key of links in the reader, and
// whether the key was one.
func (d display) linkPressed(key tea.Key) (display, bool) {
	switch readerLinkOf(key) {
	case linkNext:
		return d.linkChosen(1), true
	case linkPrevious:
		return d.linkChosen(-1), true
	case linkFollow:
		return d.linkFollowed(), true
	case linkBack:
		return d.wentBack(), true
	}
	return d, false
}

// screenLinks returns the links on the screen, in the order they are read.
func (d display) screenLinks() []app.LinkRef {
	return d.session.ScreenLinks(d.book.top, d.shownRows())
}

// linkChosen returns the display with the link step links after the chosen
// one chosen, going round at the ends: with none chosen, the first for a
// step forward and the last for one back. With no link on the screen the
// bottom line says so.
func (d display) linkChosen(step int) display {
	links := d.screenLinks()
	if len(links) == 0 {
		d.link.chosen = false
		d.link.notice = app.NoticeNoLink
		return d
	}

	at := -1
	if d.link.chosen {
		at = slices.Index(links, d.link.link)
	}
	switch {
	case at >= 0:
		at = (at + step + len(links)) % len(links)
	case step > 0:
		at = 0
	default:
		at = len(links) - 1
	}
	d.link.chosen, d.link.link = true, links[at]
	return d
}

// linkFollowed returns the display after Enter: at the target of the
// chosen link, as after any other move, or where it was with the notice
// of the session saying why not. Without a chosen link the bottom line
// says so.
func (d display) linkFollowed() display {
	if !d.link.chosen {
		d.link.notice = app.NoticeNoneChosen
		if len(d.screenLinks()) == 0 {
			d.link.notice = app.NoticeNoLink
		}
		return d
	}

	result := d.session.FollowLink(d.link.link)
	if result.Moved {
		d = d.held(result.View)
		d.link.chosen = false
	}
	d.link.notice = result.Notice
	return d
}

// wentBack returns the display after Backspace: at the place before the
// last jump, as after any other move, or with a notice where there is
// none.
func (d display) wentBack() display {
	view, ok := d.session.GoBack()
	if !ok {
		d.link.notice = app.NoticeNothingBack
		return d
	}
	d = d.held(view)
	d.link.chosen = false
	return d
}

// linkKept returns the display with the chosen link given up if it is not
// on the screen any more, after the text moved.
func (d display) linkKept() display {
	if d.link.chosen && !slices.Contains(d.screenLinks(), d.link.link) {
		d.link.chosen = false
	}
	return d
}

// linkMarks returns the marks of the chosen link on the rows the reader
// shows, as app.Session.LinkMarks has them; nil while none is chosen.
func (d display) linkMarks() [][]bool {
	if !d.link.chosen {
		return nil
	}
	return d.session.LinkMarks(d.link.link, d.book.top, d.shownRows())
}
