package app

import "testing"

// pageTarget rounds a row of space to the row of text after it moving on,
// and moving back to the row of text before it where the screen still
// reaches every row of text above the old top, else to the row of text
// after it (#220), and holds every edge ScrollTarget holds.
//
// Goes red if a key rounds the wrong way, rounds back past a row of text it
// would then show on no screen, lands on space at an end of the book, or
// moves where ScrollTarget would not.
func TestPageTarget(t *testing.T) {
	// rows 0..19: text but at 3, 4 (two rows of space), 9 and 19 is the
	// last position, a row of space as End may leave at the top
	spaces := map[int]bool{3: true, 4: true, 9: true, 19: true}
	space := func(i int) bool { return spaces[i] }
	tests := []struct {
		name                string
		top, lines, lastTop int
		// shown is the rows on the screen; 0 is a page of lines, |lines|+1
		shown int
		want  int
	}{
		{"on text", 0, 2, 19, 0, 2},
		{"down onto space goes on", 0, 3, 19, 0, 5},
		{"down onto the second row of space", 0, 4, 19, 0, 5},
		// back to 2 would show rows 2-6 and lose row 7 above the old top:
		// on to 5 instead, a page less one row
		{"up onto the second row of space goes on", 8, -4, 19, 0, 5},
		// back to 2 shows rows 2-7, every row above the old top 8
		{"up onto the first row of space goes back", 8, -5, 19, 0, 2},
		// half a page: the screen of 10 rows from 2 reaches past the old top
		{"half a page up onto the second row goes back", 8, -4, 19, 10, 2},
		{"up to the first line", 2, -5, 19, 0, 0},
		{"down to a last position of space stops before it", 12, 10, 19, 0, 18},
		{"no row of text after the top before it: no move", 18, 5, 19, 0, 18},
		{"held back past the last position", 25, 3, 19, 0, 18},
		{"no move", 9, 0, 19, 0, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shown := tt.shown
			if shown == 0 {
				shown = max(tt.lines, -tt.lines) + 1
			}
			if got := pageTarget(tt.top, tt.lines, tt.lastTop, shown, space); got != tt.want {
				t.Errorf("pageTarget(%d, %d, %d, %d) = %d, want %d", tt.top, tt.lines, tt.lastTop, shown, got, tt.want)
			}
			if got, want := pageTarget(tt.top, tt.lines, tt.lastTop, shown, nil), ScrollTarget(tt.top, tt.lines, tt.lastTop); got != want {
				t.Errorf("without space pageTarget(%d, %d, %d) = %d, want ScrollTarget's %d", tt.top, tt.lines, tt.lastTop, got, want)
			}
		})
	}
}
