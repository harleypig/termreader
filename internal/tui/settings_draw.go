package tui

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"github.com/harleypig/termreader/internal/app"
	cf "github.com/harleypig/termreader/internal/config"
)

// How the settings screen is drawn (settings.go). It takes the whole
// screen (#231); in a terminal of 80x24:
//
//	╔Settings══════════════════════════════════════════════════════════════╗
//	║ Library ──────────────────────────────────────────────────────────── ║
//	║ useDb                on            from the file                     ║
//	║ Colours and styles ───────────────────────────────────────────────── ║
//	║ textColor            yellow        changed here                      ║
//	║  ...                                                                 ║
//	║ the colour of the text of a book: default, black, red, ...           ║
//	╚F1 help  Esc back   (P)review your changes ═════════════════════════════╝
//
// The rows of the list in groups, each under a heading (headingRow), the
// explanation of the selected setting below them, and what went wrong, if
// anything, before the explanation. The label in the bottom line is drawn
// as a chosen button is, in reverse video.
//
// Where the terminal is wide enough for the list and settingsExplainMin
// columns beside it (settingsBeside), the explanation stands to the right
// of the list instead, after a line, and has every row of the window. It is
// the same text in both places, settingsHelp, only wrapped to another
// width; the rest of a setting's entry is written for the settings file and
// stays there. Where the text does not fit its rows, the last row shown
// ends in three dots.
//
//	║ useDb                on            from the file    │ Save information ║
//	║ Colours and styles ──────────────────────────────── │ about all books  ║
//
// The preview shows the reader instead, as it is with the changes, and in
// its bottom line, in the same look, how to come back:
//
//	╔[35%] [56/160] J.Doe - The Golden Sample══════════════════════════════╗
//	║ the reader, with the changes                                         ║
//	║ ...                                                                  ║
//	╚preview - any key returns to the settings═════════════════════════════╝

const (
	// previewLabel and previewLabelShort are the label of the preview in
	// the bottom line of the settings screen, where there is room for it
	// and where there is not.
	previewLabel      = "(P)review your changes"
	previewLabelShort = "(P)review"
	// previewLine and previewLineShort are the bottom line of the preview,
	// the short one for a terminal narrower than the long one: at the
	// smallest it fits exactly.
	previewLine      = "preview - any key returns to the settings"
	previewLineShort = "preview - any key returns"
	// settingsLabelWidth and settingsValueWidth are the widths of the
	// columns of the names and of the values. The names' column holds the
	// longest name, readerParagraphSpace, and a column after it.
	settingsLabelWidth = 21
	settingsValueWidth = 14
	// settingsListMin is the fewest rows the list keeps when the help is
	// long, where half the rows inside the frame are fewer.
	settingsListMin = 3
	// settingsExplainMin is the fewest columns of explanation that are worth
	// putting beside the list rather than under it (#231).
	settingsExplainMin = 30
	// settingsSeparator is what stands between the list and the explanation
	// beside it: a line, with an empty column at each side.
	settingsSeparator = " │ "
	// leaveWidth is the width of the window of the question on leaving.
	leaveWidth = 48
)

// pathNotice is a notice of the settings screen: the words before a path,
// the path, and what follows it; a notice without a path has only before.
// Where a path does not fit, it gives way at its start, with the dots
// there, so that its end - the name of the file, the one part the reader
// needs - stays, and the words around it stay whole.
type pathNotice struct {
	before, path, after string
}

// text returns the whole notice, empty for none.
func (n pathNotice) text() string {
	if n.path == "" {
		return n.before + n.after
	}
	return n.before + " " + n.path + n.after
}

// line returns the notice as a line of room cells shows it: all of it, or
// the path cut at its start; and the beginning and the dots, as a title,
// where not even the words around the path fit.
func (n pathNotice) line(room int, cells ansi.Method) string {
	whole := plain(n.text())
	if _, used := cut(whole, math.MaxInt, cells); used <= room || n.path == "" {
		return shownTitle(whole, room, cells)
	}

	before, after := plain(n.before)+" ", plain(n.after)
	_, around := cut(before+titleEllipsis+after, math.MaxInt, cells)
	if around >= room {
		return shownTitle(whole, room, cells)
	}
	tail, _ := cutEnd(plain(n.path), room-around, cells)
	return before + titleEllipsis + tail + after
}

// rows returns the notice in rows of width cells: the words wrapped, and
// the path, with what is joined to its end, kept in one row. A path longer
// than a row is cut at its start to the room after the words before it,
// where the name of the file fits there, and to a row of its own where it
// does not.
func (n pathNotice) rows(width int, cells ansi.Method) []string {
	if n.path == "" {
		return wrapUnits(strings.Fields(plain(n.text())), width, cells)
	}

	units := strings.Fields(plain(n.before))
	path, after := plain(n.path), plain(n.after)
	if joined, rest, _ := strings.Cut(after, " "); !strings.HasPrefix(after, " ") {
		// what is joined to the path, such as a colon, stays with it
		path, after = path+joined, rest
	}
	if cellsOf(path, cells) <= width || width <= len(titleEllipsis) {
		return wrapUnits(append(append(units, path), strings.Fields(after)...), width, cells)
	}

	rows := wrapUnits(units, width, cells)
	last, room := "", width
	if len(rows) > 0 {
		last, room = rows[len(rows)-1], width-cellsOf(rows[len(rows)-1], cells)-1
	}
	name := path[strings.LastIndexAny(path, `/\`)+1:]
	if room < len(titleEllipsis)+cellsOf(name, cells) {
		last, room = "", width
	} else if len(rows) > 0 {
		rows = rows[:len(rows)-1]
	}
	tail, _ := cutEnd(path, room-len(titleEllipsis), cells)
	shown := titleEllipsis + tail
	if last != "" {
		shown = last + " " + shown
	}
	rows = append(rows, shown)
	return append(rows, wrapUnits(strings.Fields(after), width, cells)...)
}

// settingsWindow returns the top row of the window of the settings screen
// and its height: the whole terminal (#231).
func (d display) settingsWindow() (y, height int) {
	return 0, d.height
}

// settingsHint returns the bottom line of the settings screen: the keys of
// app.KeyHint that fit beside the label, the label as a button, with a
// space at each side, and the column the button begins in. A cell of the
// frame stays between the button and the corner. The label is
// long where all the keys fit beside it, and short otherwise; where even
// the short one does not fit beside all the keys, the keys go from the end
// - Esc back first, since the help, F1, names every key, Escape among them.
// No key's text is ever cut. At the smallest terminal that leaves
// "F1 help" and the short label.
func (d display) settingsHint() (keys, label string, at int) {
	room := d.width - 2
	parts := app.KeyHints(app.ViewSettings)
	for n := len(parts); n >= 0; n-- {
		keys = strings.Join(parts[:n], "  ")
		gap := 0
		if keys != "" {
			gap = 2
		}
		for _, name := range []string{previewLabel, previewLabelShort} {
			if len(keys)+gap+len(name)+2 < room {
				return keys, " " + name + " ", 1 + len(keys) + gap
			}
		}
	}
	return "", "", 0
}

// drawSettingsHint draws the bottom line of the settings screen
// (settingsHint), or of its preview: how to come back, in the look of the
// label, so that nobody takes the preview for the reader. Over the open
// list and the question on leaving drawKeyHint draws their own keys.
func (d display) drawSettingsHint(screen *canvas) {
	room := d.width - 2
	if d.settings.previewing {
		line := previewLine
		if len(line) > room {
			line = previewLineShort
		}
		screen.text(1, d.height-1, room, shownTitle(line, room, screen.count), lookSelected)
		return
	}
	// the keys and the label are one line: spaces between them, not the
	// frame
	keys, label, at := d.settingsHint()
	// while a number is typed p types nothing and the bottom line takes no
	// click, so there is no label to offer
	if d.settings.typing {
		screen.text(1, d.height-1, room, keys, lookTerminal)
		return
	}
	screen.text(1, d.height-1, room, keys+strings.Repeat(" ", at-1-len(keys)), lookTerminal)
	screen.text(at, d.height-1, len(label), label, lookSelected)
}

// settingsHelp returns the rows below the list: what went wrong, what the
// settings file says now where it says otherwise, and what the selected
// setting does, in rows of width cells. What the file says comes before
// the help so that a narrow terminal, which cuts the help, still shows it.
func (d display) settingsHelp(width int) []string {
	s, _ := d.settings.selected()
	var text []string
	if note := d.settingNote(s); note != "" {
		if _, whole := d.shownNote(note); !whole && noteUntold(s, note) {
			// the row has no room for it: said here, for the selected row
			text = append(text, strings.ToUpper(note[:1])+note[1:]+".")
		}
	}
	if says, ok := d.settings.fileSays[s.Name]; ok && !d.settings.changed(s.Name) {
		text = append(text, "The settings file now says "+says+"; this reader keeps "+s.Value+" until its next start.")
	}
	text = append(text, strings.ReplaceAll(s.Help, "\n", " "))

	switch {
	case !settingEditable(s):
		where := notChangeableWhere(s)
		if s.Follows != "" {
			text = append(text, strings.ToUpper(where[:1])+where[1:]+", the boxes by "+s.Follows+"; change it there.")
			break
		}
		text = append(text, strings.ToUpper(where[:1])+where[1:]+" as "+s.Value+"; change it there.")
	case s.Kind == cf.KindNames:
		text = append(text, "Each value on or off; the line shows them in this order.")
	case s.Kind == cf.KindNumber:
		text = append(text, fmt.Sprintf("Left and Right step by %d; or type a number and Enter.", stepOf(s)))
	}
	if s.NextStart {
		text = append(text, "A change takes effect at the next start.")
	}
	if s.Source == cf.SourceCommandLine {
		text = append(text, "Given with -o for this start: saved only if changed here.")
	}

	rows := d.settings.notice.rows(width, d.cells)
	for _, part := range text {
		if part != "" {
			rows = append(rows, wrapUnits(strings.Fields(plain(part)), width, d.cells)...)
		}
	}
	return rows
}

// settingsHelpShown returns the rows of settingsHelp in width cells that
// room rows show: all of them where they fit, and otherwise the first room
// rows with the last ending in the three dots, so that a cut never looks
// like the end of the explanation. Under the list and beside it alike.
func (d display) settingsHelpShown(width, room int) []string {
	rows := d.settingsHelp(width)
	if len(rows) <= room {
		return rows
	}
	if room <= 0 {
		return nil
	}
	rows = rows[:room]
	if width < len(titleEllipsis) {
		return rows
	}
	last := rows[room-1]
	if cellsOf(last, d.cells)+len(titleEllipsis) > width {
		head, _ := cut(last, max(width-len(titleEllipsis), 0), d.cells)
		// the dots after a whole word, where the row has one to go back to
		if i := strings.LastIndex(head, " "); i > 0 && !strings.HasPrefix(last[len(head):], " ") {
			head = head[:i]
		}
		last = head
	}
	// a full stop at the end gives way to the dots: three, never four
	rows[room-1] = strings.TrimSuffix(strings.TrimRight(last, " "), ".") + titleEllipsis
	return rows
}

// settingsWidest is the widest row of the list: the names, the values, and
// the longest of the notes of where a value comes from (settingNotes).
// Where the file says another value, that note names it, and is cut where
// it is longer; the explanation says it whole.
var settingsWidest = func() int {
	widest := 0
	for _, note := range settingNotes {
		widest = max(widest, len(note))
	}
	return settingsLabelWidth + settingsValueWidth + widest
}()

// settingsBeside tells whether the explanation stands beside the list: the
// room inside the empty columns holds the widest row of the list, the
// separator and settingsExplainMin columns. In a terminal narrower than
// that it stands under the list.
func (d display) settingsBeside() bool {
	_, width := d.buffered()
	return width >= settingsWidest+len([]rune(settingsSeparator))+settingsExplainMin
}

// settingsListWidth returns the width of the rows of the list: its widest
// row where the explanation stands beside it, and all the room inside the
// empty columns where it does not.
func (d display) settingsListWidth() int {
	_, width := d.buffered()
	if d.settingsBeside() {
		return settingsWidest
	}
	return width
}

// settingsListArea returns the first row of the list on the screen and the
// number of its rows: every row inside the frame where the explanation
// stands beside the list, and those the explanation under it leaves. The
// list keeps half the rows at least, so that a page of it is more than a
// row or two at 27x17 (#160); a longer explanation is cut there, and ends
// in the three dots.
func (d display) settingsListArea() (top, rows int) {
	y, height := d.settingsWindow()
	inner := height - 2
	if d.settingsBeside() {
		return y + 1, inner
	}
	_, width := d.buffered()
	keep := min(len(d.settings.lines()), max(settingsListMin, (inner+1)/2))
	help := min(len(d.settingsHelp(width)), max(inner-keep, 0))
	return y + 1, inner - help
}

// headingRow returns the heading of a group in a row of width cells: its
// name, and a line after it to the end of the row. Nothing in it depends
// on colour or a look of the terminal.
func headingRow(name string, width int) string {
	return name + " " + strings.Repeat("─", max(width-len(name)-1, 0))
}

// settingsListRows returns the number of rows of the list on the screen.
func (d display) settingsListRows() int {
	_, rows := d.settingsListArea()
	return rows
}

// settingSource says where the value of a setting comes from: nothing for
// the default. fileValue is what the settings file says now where it says
// otherwise (settingsView.fileSays), empty for nothing.
func settingSource(s cf.Setting, changed bool, fileValue string) string {
	switch {
	case changed && s.NextStart:
		return noteChangedNextStart
	case changed:
		return noteChanged
	// before the form the screen cannot change: a text of one's own the
	// file has changed to another is a change all the same (#160)
	case fileValue != "":
		return noteFileSays + fileValue
	// also of a list the screen cannot step to, whose boxes are another
	// setting's (#292)
	case s.Follows != "":
		return noteFollows + s.Follows
	// A line at the top in another order than the screen's is plain to the
	// reader, but the screen leaves it alone as it does a pattern.
	case !settingEditable(s):
		return notChangeableWhere(s)
	}

	switch s.Source {
	case cf.SourceFile:
		return noteFromFile
	case cf.SourceCommandLine:
		return noteCommandLine
	case cf.SourceThisRun:
		return noteThisRun
	}
	return ""
}

// The notes of where a value comes from (settingSource).
const (
	noteSetWithO         = "set with -o"
	noteSetInFile        = "set in the file"
	noteChangedNextStart = "changed here, for the next start"
	noteChanged          = "changed here"
	noteFileSays         = "the file now says "
	noteFileSaysShort    = "file: "
	noteFromFile         = "from the file"
	noteCommandLine      = "-o for this start"
	noteThisRun          = "for this run"
	noteFollows          = "follows "
)

// settingNotes are the notes of settingSource whole: all but the one that
// names what the file says. A setting follows readerBookStyles at the
// longest.
var settingNotes = []string{
	noteSetWithO, noteSetInFile, noteChangedNextStart, noteChanged, noteFromFile, noteCommandLine, noteThisRun,
	noteFollows + "readerBookStyles",
}

// settingRow returns what a row of the settings screen shows: the name of
// the setting, its value and where the value comes from. Of the rows of the
// values of readerTopLine the first has the name and the source.
func (d display) settingRow(i int, item settingItem) (label, value, note string) {
	s := d.settings.list[item.setting]
	first := item.name == "" || i == 0 || d.settings.items()[i-1].setting != item.setting
	if first {
		label, note = s.Name, settingSource(s, d.settings.changed(s.Name), d.settings.fileSays[s.Name])
	}

	switch {
	case item.name != "":
		mark := "[ ]"
		if strings.Contains(" "+s.Value+" ", " "+item.name+" ") {
			mark = "[x]"
		}
		value = mark + " " + item.name
	case d.settings.typing && i == d.settings.item:
		value = d.settings.typed + "_"
	default:
		value = s.Value
	}
	return label, plain(value), plain(note)
}

// shownName returns the name of a setting in width cells, cut in the
// middle where it is longer (#160): the names begin alike (readerBoxes,
// readerBookStyles), so the end is what tells two rows apart, and it is
// kept. Of the words of a name, which begin with a capital, the first gives
// way first; then the rest of the name loses its middle and keeps its last
// word; and where not even that fits, its end is kept whole.
//
//	readerBoxes in 10      read…Boxes
//	readerClickArea in 10  …ClickArea
//	readerBookStyles in 10 Boo…Styles
func shownName(name string, width int) string {
	// the names are ASCII, so a byte is a cell; the mark is one cell
	switch {
	case len(name) <= width:
		return name
	case width <= 1:
		return name[len(name)-max(width, 0):]
	}

	if i := strings.IndexFunc(name, isCapital); i > 0 {
		rest := name[i:]
		last := rest[strings.LastIndexFunc(rest, isCapital):]
		switch {
		case len(rest)+2 <= width:
			return name[:width-1-len(rest)] + cutMark + rest
		case len(rest)+1 <= width:
			return cutMark + rest
		case len(last)+2 <= width:
			return rest[:width-1-len(last)] + cutMark + last
		}
	}
	return cutMark + name[len(name)-(width-1):]
}

// isCapital tells whether r begins a word of a setting's name.
func isCapital(r rune) bool {
	return r >= 'A' && r <= 'Z'
}

// settingsColumns returns the widths of the columns of the list: the
// names, the values, and the notes of where a value comes from, which have
// what is left.
func (d display) settingsColumns() (label, value, note int) {
	list := d.settingsListWidth()
	label = min(settingsLabelWidth, list/2)
	value = min(settingsValueWidth, max(list-label, 0))
	return label, value, list - label - value
}

// settingNote returns the note of where the value of s comes from, as its
// row says it whole (settingSource).
func (d display) settingNote(s cf.Setting) string {
	return settingSource(s, d.settings.changed(s.Name), d.settings.fileSays[s.Name])
}

// noteUntold tells whether the explanation of s says nothing of its note
// by itself: it does say what the file says now, where a value the screen
// cannot change was set, and what was given with -o (settingsHelp).
func noteUntold(s cf.Setting, note string) bool {
	return !strings.HasPrefix(note, noteFileSays) && settingEditable(s) && note != noteCommandLine
}

// shownNote returns a note as the column of the notes shows it, and whether
// that is the whole note (#160): all of it where it fits, what the file
// says in the short form "file: red" where that fits, and otherwise its
// first words that fit, the cut marked; where not even its first word
// fits, nothing, rather than a stray letter of it. A note not shown whole
// is said in the explanation of its row instead (settingsHelp).
func (d display) shownNote(note string) (string, bool) {
	_, _, width := d.settingsColumns()
	if cellsOf(note, d.cells) <= width {
		return note, true
	}
	if says, ok := strings.CutPrefix(note, noteFileSays); ok {
		if short := noteFileSaysShort + says; cellsOf(short, d.cells) <= width {
			return short, true
		}
	}

	shown := ""
	words := strings.Fields(note)
	for n := 1; n < len(words); n++ {
		head := strings.TrimRight(strings.Join(words[:n], " "), ",;:")
		if cellsOf(head, d.cells)+len([]rune(cutMark)) > width {
			break
		}
		shown = head + cutMark
	}
	return shown, false
}

// changedMark marks the row of a setting changed here where its note is
// not shown (shownNote): in the last column of the list, so that what was
// changed is seen at the narrowest terminal too.
const changedMark = "*"

// settingsTitle is the title of the window: the name of the screen and
// nothing else (#231). No count is in it, neither the book's nor one of
// the rows of the list.
const settingsTitle = "Settings"

// drawSettings draws the settings screen over the whole terminal, and the
// question on leaving over it while it is asked. Its rows keep an
// empty column at each side (buffered).
func (d display) drawSettings(screen *canvas) {
	y, height := d.settingsWindow()
	x, inner := d.buffered()
	frameLines := frameOnTop
	if d.settings.leaving || d.settings.values.open {
		frameLines = frameBehind
	}
	screen.fill(0, y, d.width, height, lookTerminal)
	screen.window(0, y, d.width, height, settingsTitle, frameLines, false)

	list := d.settingsListWidth()
	labelWidth, valueWidth, noteWidth := d.settingsColumns()
	top, rows := d.settingsListArea()
	items, lines := d.settings.layout()
	for row := range rows {
		at := d.settings.top + row
		if at >= len(lines) {
			break
		}
		if name := lines[at].heading; name != "" {
			screen.text(x, top+row, list, headingRow(name, list), lookTerminal)
			continue
		}

		i := lines[at].item
		look := lookTerminal
		if i == d.settings.item {
			look = lookSelected
			screen.fill(x, top+row, list, 1, look)
		}
		label, value, note := d.settingRow(i, items[i])
		shown, _ := d.shownNote(note)
		screen.text(x, top+row, labelWidth-1, shownName(label, labelWidth-1), look)
		screen.text(x+labelWidth, top+row, valueWidth-1, value, look)
		screen.text(x+labelWidth+valueWidth, top+row, noteWidth, shown, look)
		if shown == "" && (note == noteChanged || note == noteChangedNextStart) {
			screen.text(x+list-1, top+row, 1, changedMark, look)
		}
	}

	if d.settingsBeside() {
		// the explanation first, the line after it: nothing of the
		// explanation can stand where the line is
		gap := len([]rune(settingsSeparator))
		width := inner - list - gap
		for row, line := range d.settingsHelpShown(width, rows) {
			screen.text(x+list+gap, top+row, width, line, lookTerminal)
		}
		for row := range rows {
			screen.text(x+list, top+row, gap, settingsSeparator, lookTerminal)
		}
	} else {
		for row, line := range d.settingsHelpShown(inner, height-2-rows) {
			screen.text(x, top+rows+row, inner, line, lookTerminal)
		}
	}

	switch {
	case d.settings.leaving:
		d.drawLeave(screen)
	case d.settings.values.open:
		d.drawValues(screen)
	}
}

// leaveLayout returns the window of the question on leaving: its top left
// corner, its size, and the question in lines.
func (d display) leaveLayout() (x, y, width, height int, lines []string) {
	width = min(d.width-2, leaveWidth)
	lines = wrapUnits(strings.Fields(leaveQuestion), width-4, d.cells)
	// the frame, an empty row, the question, an empty row, the buttons, an
	// empty row
	height = min(len(lines)+6, d.height)
	return (d.width - width) / 2, (d.height - height) / 2, width, height, lines
}

// leaveButtons returns the column each button of the question on leaving
// begins in, its width and the row of the buttons. The buttons are the
// names with a space at each side, side by side in the middle of the
// window.
func (d display) leaveButtons() (xs, widths [leaveAnswers]int, row int) {
	x, y, width, height, _ := d.leaveLayout()
	total, gap := 0, 2
	for i, name := range leaveNames {
		widths[i] = utf8.RuneCountInString(name) + 2
		total += widths[i]
	}
	if total+gap*(leaveAnswers-1) > width-2 {
		gap = 0
	}
	at := x + 1 + max(width-2-total-gap*(leaveAnswers-1), 0)/2
	for i := range leaveNames {
		xs[i] = at
		at += widths[i] + gap
	}
	return xs, widths, y + height - 3
}

// leaveButtonAt returns the answer of the button in column x of row y of
// the terminal, and false where there is none.
func (d display) leaveButtonAt(x, y int) (int, bool) {
	xs, widths, row := d.leaveButtons()
	for i := range leaveNames {
		if y == row && x >= xs[i] && x < xs[i]+widths[i] {
			return i, true
		}
	}
	return 0, false
}

// drawLeave draws the question on leaving the settings screen.
func (d display) drawLeave(screen *canvas) {
	x, y, width, height, lines := d.leaveLayout()
	screen.fill(x, y, width, height, lookTerminal)
	screen.window(x, y, width, height, "Settings changed", frameOnTop, false)
	for i, line := range lines {
		screen.text(x+2, y+2+i, width-4, line, lookTerminal)
	}

	xs, widths, row := d.leaveButtons()
	for i, name := range leaveNames {
		look := lookTerminal
		if i == d.settings.answer {
			look = lookSelected
		}
		screen.text(xs[i], row, widths[i], " "+name+" ", look)
	}
}
