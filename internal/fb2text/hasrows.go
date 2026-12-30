package fb2text

// HasRows tells whether lines format to any row at any width, as
// FormatLayout makes them, without formatting them (TestHasRowsAsFormatted,
// here and in package app, ties the two): every line gives a row but the
// start of a section that nothing comes before, and a line in a box gives
// the box's frame where boxes are shown. boxes is false for lines whose
// boxes are not shown, which saves the copy WithoutBoxes would make. hide
// is the Layout.Hide the lines are formatted with, nil for none: a line it
// leaves out gives no row.
func HasRows(lines []Line, boxes bool, hide func(line int) bool) bool {
	for i, line := range lines {
		if hide != nil && hide(i) {
			continue
		}
		if line.Kind != SectionStart || line.Box != 0 && boxes {
			return true
		}
	}
	return false
}
