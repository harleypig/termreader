package fb2text

import "testing"

// A block is off the page where it is positioned absolute or fixed at
// least 50em, 800px, 600pt or the whole width to the left (#190, step 5),
// and hidden with display none and visibility hidden or collapse.
//
// Falsifier: a block set a little to the left taken as hidden, a static
// block at -999em taken as hidden, or a unit not compared in its own
// measure.
func TestOffPage(t *testing.T) {
	for _, tt := range []struct {
		pos  string
		left Length
		off  bool
	}{
		{"absolute", Length{Num: -999, Unit: "em", Said: true}, true},
		{"fixed", Length{Num: -9999, Unit: "px", Said: true}, true},
		{"absolute", Length{Num: -100, Unit: "%", Said: true}, true},
		{"absolute", Length{Num: -600, Unit: "pt", Said: true}, true},
		{"absolute", Length{Num: -2, Unit: "em", Said: true}, false},
		{"absolute", Length{Num: -700, Unit: "px", Said: true}, false},
		{"relative", Length{Num: -999, Unit: "em", Said: true}, false},
		{"", Length{Num: -999, Unit: "em", Said: true}, false},
		{"absolute", Length{Unit: "auto", Said: true}, false},
	} {
		s := Style{Position: tt.pos, Left: tt.left}
		if s.OffPage() != tt.off || s.Hidden() != tt.off {
			t.Errorf("%s at %s: off %v hidden %v, want %v", tt.pos, tt.left.String(), s.OffPage(), s.Hidden(), tt.off)
		}
	}
	for _, s := range []Style{{Display: "none"}, {Visibility: "hidden"}, {Visibility: "collapse"}} {
		if !s.Hidden() {
			t.Errorf("%s: not hidden", s.Describe())
		}
	}
}
