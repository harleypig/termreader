package config

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// What the reader takes from a book's own styles (readerBookStyles, issue
// #190): the stylesheet of an EPUB book, and the looks every book's tags
// have. The setting has two forms:
//
//   - the plain form, on or off as every on/off option is written: on, the
//     default, takes every part that is built; off takes none, so a book
//     shows its text in the looks of its tags alone (readerStyles) and
//     without boxes.
//   - the expressive form, a list of the parts to take, separated by spaces
//     or commas: boxes (an author's note in a frame, as readerBoxes), looks
//     (the looks of stretches of text: slant, weight, lines, fixed-width
//     face, small capitals, changed letters, and another voice: text set
//     apart by a colour or a face in a spare look of readerStyles) and
//     layout (where a
//     paragraph stands: centred or set right, set in from the sides, its
//     first row's indent, rows of space above and below it, a line at one
//     side, page breaks and lines kept as written) and hidden (a block the
//     book leaves out or makes invisible is not shown).
//
// readerBoxes is another name for the boxes part: on or off, it takes or
// leaves the boxes and keeps the rest of readerBookStyles as it is. Of the
// two, the line read last counts, as of an option written twice; where
// the file writes both and they disagree about boxes, the later line is
// reported.

// bookStyleParts are the parts of a book's styles the reader takes, in the
// order the setting writes them; bookStylesUnbuilt those still to be built.
var (
	bookStyleParts    = []string{"boxes", "looks", "layout", "hidden"}
	bookStylesUnbuilt []string
)

// bookStylesChoices are the values the settings screen steps through: on,
// off, each part alone, then every part but one as bookStylesText writes
// them. A list of two parts is not among them, so that the list fits a
// small terminal; it is taken from the file as written.
var bookStylesChoices = append(append([]string{"on", "off"}, bookStyleParts...),
	"looks layout hidden", "boxes layout hidden", "boxes looks hidden", "boxes looks layout")

// BookStyles is the value of readerBookStyles. The zero value is the
// default: on, every part that is built taken.
type BookStyles struct {
	// text is the value as it was written, where it is a list the screen
	// cannot step to; "" otherwise.
	text                                 string
	noBoxes, noLooks, noLayout, noHidden bool
}

// Boxes tells whether an author's note is shown in a frame.
func (b BookStyles) Boxes() bool {
	return !b.noBoxes
}

// Looks tells whether the looks of stretches of text come from the book's
// styles (the normal form) rather than from its tags alone.
func (b BookStyles) Looks() bool {
	return !b.noLooks
}

// Layout tells whether a paragraph stands where the book's styles ask:
// its alignment, its space at the sides, above and below, and its first
// row's indent.
func (b BookStyles) Layout() bool {
	return !b.noLayout
}

// Hidden tells whether a block the book's styles leave out or make
// invisible is left out.
func (b BookStyles) Hidden() bool {
	return !b.noHidden
}

// taken returns the parts b takes, in the order of bookStyleParts.
func (b BookStyles) taken() []string {
	var out []string
	for i, on := range []bool{!b.noBoxes, !b.noLooks, !b.noLayout, !b.noHidden} {
		if on {
			out = append(out, bookStyleParts[i])
		}
	}
	return out
}

// withBoxes returns b with boxes taken or not, written in the form the
// screen steps through.
func (b BookStyles) withBoxes(on bool) BookStyles {
	b.noBoxes, b.text = !on, ""
	return b
}

// bookStylesText returns the value of readerBookStyles for the list of
// settings: on, off, or the one part taken; else the list as written, or
// for a list not written (one the screen stepped to with readerBoxes) the
// parts taken, separated by a space.
func bookStylesText(b BookStyles) string {
	taken := b.taken()
	switch {
	case b.text != "":
		return b.text
	case len(taken) == len(bookStyleParts):
		return "on"
	case len(taken) == 0:
		return "off"
	}
	return strings.Join(taken, " ")
}

// parseBookStyles reads a value of readerBookStyles, and returns what is
// wrong with it, or "".
func parseBookStyles(value string) (BookStyles, string) {
	if on, ok := parseBool(value); ok {
		return BookStyles{noBoxes: !on, noLooks: !on, noLayout: !on, noHidden: !on}, ""
	}

	parts := strings.FieldsFunc(strings.ToLower(value), func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
	if len(parts) == 0 {
		return BookStyles{}, "is empty; use on, off, or the parts to take: " + nameList(bookStyleParts)
	}
	taken := map[string]bool{}
	for _, p := range parts {
		switch {
		case slices.Contains(bookStylesUnbuilt, p):
			return BookStyles{}, fmt.Sprintf("%s is not built yet; the parts that are built are %s", p, nameList(bookStyleParts))
		case !slices.Contains(bookStyleParts, p):
			return BookStyles{}, fmt.Sprintf("%q is not on or off nor one of %s", shortened(p), nameList(bookStyleParts))
		}
		taken[p] = true
	}
	b := BookStyles{noBoxes: !taken["boxes"], noLooks: !taken["looks"], noLayout: !taken["layout"], noHidden: !taken["hidden"]}
	if text := bookStylesText(b); !strings.EqualFold(strings.TrimSpace(value), text) {
		b.text = strings.TrimSpace(value)
	}
	return b, ""
}

// readBookStyles reads the value of readerBookStyles and reports what is
// wrong with it. A wrong value changes nothing: old, what the option was,
// is returned. See setOption for fromFile.
func readBookStyles(report func(string, ...any), value string, old BookStyles, fromFile bool) (BookStyles, bool) {
	b, problem := parseBookStyles(value)
	if problem == "" {
		return b, true
	}
	stays := ""
	if fromFile {
		stays = fmt.Sprintf(". It stays %q", shortened(bookStylesText(old)))
	}
	report("readerBookStyles = %q: %s%s", shortened(value), problem, stays)
	return old, false
}

// setBookStyles sets readerBookStyles, and reports a line of the file that
// disagrees about boxes with a readerBoxes line above it.
func (c *Config) setBookStyles(report func(string, ...any), value string, fromFile bool) {
	b, ok := readBookStyles(report, value, c.BookStyles, fromFile)
	if !ok {
		return
	}
	if fromFile && c.boxesInFile && b.Boxes() != c.BookStyles.Boxes() {
		report("readerBookStyles = %q disagrees with readerBoxes above about boxes: the later line counts, so boxes are %s",
			shortened(value), onOff(b.Boxes()))
	}
	c.BookStyles, c.NoBoxes = b, b.noBoxes
	if fromFile {
		c.bookStylesInFile, c.fileBoxes["readerBookStyles"] = true, b.Boxes()
	}
}

// linkedTo returns the other of readerBookStyles and readerBoxes, whose
// boxes part is the same, for one of them; "" for any other name.
func linkedTo(name string) string {
	switch {
	case strings.EqualFold(name, "readerBookStyles"):
		return "readerBoxes"
	case strings.EqualFold(name, "readerBoxes"):
		return "readerBookStyles"
	}
	return ""
}

// linkedValue returns the setting linked to name (linkedTo) and its value
// as c runs with it; "" for both where there is none.
func (c *Config) linkedValue(name string) (other, value string) {
	other = linkedTo(name)
	if row, ok := findRow(other); ok {
		value = row.value(c)
	}
	return other, value
}

// agreeAboutBoxes brings every line of the file that sets readerBookStyles
// or readerBoxes into agreement about boxes with value, just saved for row,
// so that the next start runs with what was saved and reports no line that
// disagrees. Only the value of such a line changes, and only its boxes
// part: readerBoxes is set on or off in its own spelling, readerBookStyles
// takes or leaves boxes in the form it is written in. No line is added; a
// commented-out line, a line too long for the reader and a value the reader
// refuses are left as they are. Any other row changes nothing.
func (t *settingsText) agreeAboutBoxes(row settingRow, value string) {
	var boxes bool
	switch {
	case strings.EqualFold(row.name, "readerBookStyles"):
		b, _ := parseBookStyles(value)
		boxes = b.Boxes()
	case strings.EqualFold(row.name, "readerBoxes"):
		boxes, _ = parseBool(value)
	default:
		return
	}

	stylesRow, _ := findRow("readerBookStyles")
	boxesRow, _ := findRow("readerBoxes")
	for i := range t.lines {
		body, mark := t.body(i)
		name, ok := optionName(body)
		if !ok || t.lines[i].long {
			continue
		}

		old := t.value(i)
		switch {
		case strings.EqualFold(name, boxesRow.name):
			if on, ok := parseBool(old); ok && on != boxes {
				t.lines[i].text = mark + withValue(boxesRow, body, onOff(boxes))
			}
		case strings.EqualFold(name, stylesRow.name):
			if b, problem := parseBookStyles(old); problem == "" && b.Boxes() != boxes {
				t.lines[i].text = mark + withValue(stylesRow, body, bookStylesWithBoxes(old, b, boxes))
			}
		}
	}
}

// bookStylesWithBoxes returns value, of which b is what it says, with
// boxes taken or left: a form the screen steps through as the one it steps
// to, on or off in the spelling of value; a list written by hand with the
// word boxes added at its end or taken out, its other words and separators
// kept.
func bookStylesWithBoxes(value string, b BookStyles, boxes bool) string {
	if b.text == "" {
		text := bookStylesText(b.withBoxes(boxes))
		if _, spelled := parseBool(value); spelled && (text == "on" || text == "off") {
			return spelledLike(value, text == "on")
		}
		return text
	}

	// words and separators alternate: words[i] follows seps[i], seps[0]
	// being empty as the value has no spaces around it
	var words, seps []string
	isSep := func(r rune) bool { return r == ',' || unicode.IsSpace(r) }
	for rest := value; rest != ""; {
		word := strings.IndexFunc(rest, func(r rune) bool { return !isSep(r) })
		if word < 0 {
			break
		}
		end := strings.IndexFunc(rest[word:], isSep)
		if end < 0 {
			end = len(rest) - word
		}
		seps, words = append(seps, rest[:word]), append(words, rest[word:word+end])
		rest = rest[word+end:]
	}

	if boxes {
		switch {
		case isSep(rune(value[len(value)-1])):
			return value + bookStyleParts[0]
		case len(seps) > 1:
			return value + seps[1] + bookStyleParts[0]
		}
		return value + " " + bookStyleParts[0]
	}

	var kept strings.Builder
	for i, word := range words {
		if strings.EqualFold(word, bookStyleParts[0]) {
			continue
		}
		if kept.Len() > 0 {
			kept.WriteString(seps[i])
		}
		kept.WriteString(word)
	}
	if kept.Len() == 0 {
		return bookStylesText(BookStyles{noBoxes: true, noLooks: true, noLayout: true, noHidden: true})
	}
	return kept.String()
}

// setBoxes sets readerBoxes, the boxes part of readerBookStyles, and
// reports a line of the file that disagrees with a readerBookStyles line
// above it.
func (c *Config) setBoxes(report func(string, ...any), name, value string, fromFile bool) {
	on, ok := parseBool(value)
	if !ok {
		readBool(report, name, value, c.BookStyles.Boxes(), fromFile)
		return
	}
	if fromFile && c.bookStylesInFile && on != c.BookStyles.Boxes() {
		report("%s = %q disagrees with readerBookStyles above about boxes: the later line counts, so boxes are %s",
			name, shortened(value), onOff(on))
	}
	if on != c.BookStyles.Boxes() {
		c.BookStyles = c.BookStyles.withBoxes(on)
	}
	c.NoBoxes = !on
	if fromFile {
		c.boxesInFile, c.fileBoxes["readerBoxes"] = true, on
	}
}
