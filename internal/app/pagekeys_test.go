package app

import "testing"

// pageTarget rounds a row of space to the row of text after it moving on and
// before it moving back (#220), and holds every edge ScrollTarget holds.
//
// Goes red if a key rounds the wrong way, lands on space at an end of the
// book, or moves where ScrollTarget would not.
func TestPageTarget(t *testing.T) {
	// rows 0..19: text but at 3, 4 (two rows of space), 9 and 19 is the
	// last position, a row of space as End may leave at the top
	spaces := map[int]bool{3: true, 4: true, 9: true, 19: true}
	space := func(i int) bool { return spaces[i] }
	tests := []struct {
		name                string
		top, lines, lastTop int
		want                int
	}{
		{"on text", 0, 2, 19, 2},
		{"down onto space goes on", 0, 3, 19, 5},
		{"down onto the second row of space", 0, 4, 19, 5},
		{"up onto space goes back", 8, -4, 19, 2},
		{"up onto the first row of space", 8, -5, 19, 2},
		{"up to the first line", 2, -5, 19, 0},
		{"down to a last position of space stops before it", 12, 10, 19, 18},
		{"no row of text after the top before it: no move", 18, 5, 19, 18},
		{"held back past the last position", 25, 3, 19, 18},
		{"no move", 9, 0, 19, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pageTarget(tt.top, tt.lines, tt.lastTop, space); got != tt.want {
				t.Errorf("pageTarget(%d, %d, %d) = %d, want %d", tt.top, tt.lines, tt.lastTop, got, tt.want)
			}
			if got, want := pageTarget(tt.top, tt.lines, tt.lastTop, nil), ScrollTarget(tt.top, tt.lines, tt.lastTop); got != want {
				t.Errorf("without space pageTarget(%d, %d, %d) = %d, want ScrollTarget's %d", tt.top, tt.lines, tt.lastTop, got, want)
			}
		})
	}
}
