package epub

import (
	"testing"

	"github.com/harleypig/termreader/internal/fb2text"
)

// A line says what kind of block it came from, and whether a line break
// ended it rather than the end of its block (#195, for the space between
// paragraphs of #187).
func TestLineSaysItsBlockAndBreak(t *testing.T) {
	type got struct {
		block fb2text.Block
		brk   bool
	}
	lines := textLines(`<p>a<br/>b</p><blockquote><p>Q</p></blockquote><ul><li>L</li></ul>` +
		`<pre>x
y</pre><table><tr><td>c</td><td>d</td></tr></table><figure><figcaption>F</figcaption></figure><div>D</div>`)
	want := map[string]got{
		"a": {fb2text.PlainBlock, true}, "b": {fb2text.PlainBlock, false},
		"Q": {fb2text.QuoteBlock, false}, "L": {fb2text.ListBlock, false},
		"x": {fb2text.PreBlock, true}, "y": {fb2text.PreBlock, false},
		"c d": {fb2text.TableBlock, false}, "F": {fb2text.CaptionBlock, false},
		"D": {fb2text.PlainBlock, false},
	}
	if len(lines) != len(want) {
		t.Fatalf("lines %v", lines)
	}
	for _, l := range lines {
		if w, ok := want[l.Text]; !ok || (got{l.Block, l.Break}) != w {
			t.Errorf("%v: block %d, break %v; want %v", l, l.Block, l.Break, w)
		}
	}
}

// A line says which list and which item it stands in (#160), so that the
// display can tell two items from two paragraphs of one item, and two
// lists from one: a nested list is part of the outermost list, an item
// carries on after a list nested in it, and a line outside a list is in
// none. The line that holds an item's first text says that it begins one,
// of which kind of list and with which number, and holds no marker (#190):
// the display draws it. Goes red if the parser numbers lists or items
// otherwise, stops handing them on, or writes a marker into the text.
func TestLineSaysItsListAndItem(t *testing.T) {
	type got struct {
		list, item int
		begins     fb2text.ListKind
		number     int32
	}
	lines := textLines(`<p>P</p><ul><li>a</li><li>b<ol><li>b1</li><li>b2</li></ol>b tail</li></ul>` +
		`<ol><li><p>c</p><p>c more</p></li><li>d</li></ol><li>stray</li><p>Q</p>` +
		`<ol start="7"><li>e</li><li>f</li></ol><ul start="3"><li>g</li><li>h</li></ul>`)
	un, or := fb2text.Unordered, fb2text.Ordered
	want := []struct {
		text string
		got
	}{
		{"P", got{0, 0, 0, 0}}, {"a", got{1, 1, un, 1}}, {"b", got{1, 2, un, 2}}, {"b1", got{1, 3, or, 1}},
		{"b2", got{1, 4, or, 2}}, {"b tail", got{1, 2, 0, 0}}, {"c", got{2, 5, or, 1}},
		{"c more", got{2, 5, 0, 0}}, {"d", got{2, 6, or, 2}}, {"stray", got{0, 7, un, 1}}, {"Q", got{0, 0, 0, 0}},
		{"e", got{3, 8, or, 7}}, {"f", got{3, 9, or, 8}}, {"g", got{4, 10, un, 3}}, {"h", got{4, 11, un, 4}},
	}
	if len(lines) != len(want) {
		t.Fatalf("lines %v", lines)
	}
	for i, l := range lines {
		if w := want[i]; l.Text != w.text || (got{l.List, l.Item, l.Begins, l.Number}) != w.got {
			t.Errorf("line %d %#v; want %q %+v", i, l, w.text, w.got)
		}
	}
}
