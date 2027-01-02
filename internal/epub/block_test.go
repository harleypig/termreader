package epub

import (
	"slices"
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

// An item's number is what the book says of it (#292): an li's value, from
// which the items after it count on, and in an ol that is reversed a count
// down, from the start attribute, or to 1 from as many items as it has, one
// without text and those after a value included. The numbers of a list are
// not touched by a list inside it.
//
// Goes red if value or reversed is not read, if a reversed list counts from
// 1, or if the count of its items takes in those of a list inside it or
// leaves out one without text.
func TestItemNumbersAsTheBookSays(t *testing.T) {
	for _, c := range []struct {
		name, html string
		want       []int32
	}{
		{"value", `<ol><li>a</li><li value="7">b</li><li>c</li></ol>`, []int32{1, 7, 8}},
		{"no number", `<ol><li>a</li><li value="x">b</li></ol>`, []int32{1, 2}},
		{"value below the list's own", `<ol start="5"><li>a</li><li value=" -2 ">b</li><li>c</li></ol>`, []int32{5, -2, -1}},
		{"reversed", `<ol reversed="reversed"><li>a</li><li>b</li><li>c</li></ol>`, []int32{3, 2, 1}},
		{"reversed, not closed", `<ol reversed><li>a<li>b`, []int32{2, 1}},
		{"reversed from a start", `<ol reversed="" start="10"><li>a</li><li>b</li></ol>`, []int32{10, 9}},
		{"reversed with a value", `<ol reversed=""><li>a</li><li value="9">b</li><li>c</li><li>d</li></ol>`, []int32{4, 9, 8, 7}},
		{"reversed, an item without text", `<ol reversed=""><li>a</li><li></li><li>c</li></ol>`, []int32{3, 1}},
		{"reversed, lists inside", `<ol reversed=""><li>a<ol><li>x</li><li>y</li></ol></li><li>b<ol reversed=""><li>z</li><li>w</li><li>v</li></ol></li></ol>`,
			[]int32{2, 1, 2, 1, 3, 2, 1}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got []int32
			for _, l := range textLines(c.html) {
				if l.Begins != fb2text.NotItem {
					got = append(got, l.Number)
				}
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("numbers %v, want %v", got, c.want)
			}
		})
	}
}
