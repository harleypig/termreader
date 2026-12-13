package epub

import "testing"

// A size in em or percent is compounded with the size around it, as CSS
// computes it, and the font shorthand sets the line height to normal
// where it says none (#190, step 3's list).
//
// Falsifiers: the size kept as written on the element that gives it
// ("0.5em" inside 2em); a percentage not taken as a hundredth; a size
// around in a word or not said changing the size; the shorthand without a
// slash leaving an earlier line-height standing.
func TestFormSizeCompounds(t *testing.T) {
	css := `.big { font-size: 2em; } .half { font-size: 0.5em; } .pct { font-size: 150%; }
.px { font-size: 12px; } .word { font-size: larger; }
.tall { line-height: 3; } .short { font: italic 1em serif; }`
	looks := blockLooks(t, css, `<div class="big"><p class="half">Half of double.</p><p class="pct">More of double.</p><p>Double.</p></div>
<div class="px"><p class="half">Half of twelve.</p></div>
<div class="word"><p class="half">Half of a word.</p></div>
<p class="half">Half of nothing.</p>
<p class="tall short">A shorthand after a height.</p>`)
	for text, want := range map[string]string{
		"Half of double.": "1em", "More of double.": "3em", "Double.": "2em",
		"Half of twelve.": "6px", "Half of a word.": "0.5em", "Half of nothing.": "0.5em",
	} {
		if s := lookOf(t, looks, text); s.Size.String() != want {
			t.Errorf("%q: size %q, want %q", text, s.Size.String(), want)
		}
	}
	if s := lookOf(t, looks, "A shorthand after a height."); s.Other != "line-height: normal" {
		t.Errorf("the shorthand after line-height: other %q, want line-height: normal", s.Other)
	}
}
