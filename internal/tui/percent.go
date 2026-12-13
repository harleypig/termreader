package tui

// Going to a percentage of the book (issue #283): % opens the entry line of
// the search asking for a number from 0 to 100, and a digit opens it with
// itself typed, as a number before % does in less. Enter, or % after the
// number, goes there; Escape leaves without moving. The session says which
// line that is (app.Session.PercentTarget), and the reader moves to it as
// after any other key, so the place is saved as usual.

const (
	// percentPrompt stands before what is typed in the entry line, and
	// percentHint after the block where the next character goes.
	percentPrompt = "go to "
	percentHint   = "% of the book"
)

// percentOpened returns the display with the entry line of a percentage
// open, typed typed into it.
func (d display) percentOpened(typed string) display {
	d.search.entering, d.search.percent, d.search.backward = true, true, false
	d.search.typed = typed
	return d
}

// jumped returns the display after the entry line of a percentage was
// closed with Enter or %: at the line of that percentage, as after any
// other move, or where it was with a notice saying why the number was
// refused. The marks of a search stay, as after any move.
func (d display) jumped() display {
	line, err := d.session.PercentTarget(d.search.typed)
	if err != nil {
		d.search.notice = err.Error()
		return d
	}
	// a jump: Backspace comes back (#289)
	from := d.session.JumpFrom()
	d = d.scrolled(line - d.book.top)
	d.session.Jumped(from)
	return d
}
