package epub

import (
	"testing"

	"github.com/harleypig/termreader/internal/fb2text"
)

// What a stylesheet adds before and after an element (::before, ::after;
// #190), carried on the look of the line it stands by, as written. The
// text of no line is changed by it.
//
// Falsifiers: an <hr>'s empty line given no look (its border lost); a
// block with no text not standing before the next line (the scene break's
// "* * *" lost); "p + p::before" read as a rule of the element (the second
// paragraph given a border of its own) or matching the first paragraph;
// ::after not given to the line a block ends; an inline element's ::before
// passing to its block; content none taken as something added.
func TestFormGenerated(t *testing.T) {
	css := `hr.scene { border-top: 1px solid; width: 25%; }
div.break::before { content: "* * *"; display: block; }
div.rule + p::before { border-top: 1px solid; content: ""; display: block; width: 25%; }
p.end::after { content: "fin"; display: block; }
span::before { content: "-- "; }
p.none::before { content: none; border-top: 1px solid; }`
	looks := blockLooks(t, css, `<p>Before rule.</p><hr class="scene"/><p>After rule.</p>
<div class="break"></div><p>After break.</p>
<div class="rule"><p>In rule.</p></div><p>After rule div.</p>
<p class="end">The end.</p>
<p><span>Sig.</span> Rest.</p>
<p class="none">Nothing added.</p>`)

	rule := lookOf(t, looks, "")
	if rule.Border[0].Style != "solid" || !rule.Before.IsZero() {
		t.Errorf("hr: %s", rule.Describe())
	}

	if b := lookOf(t, looks, "After break.").Before; b.Content != `"* * *"` || b.Display != "block" {
		t.Errorf("after the break: %+v", b)
	}

	after := lookOf(t, looks, "After rule div.")
	if b := after.Before; b.Content != `""` || b.Border[0].Style != "solid" || b.Width.String() != "25%" {
		t.Errorf("p + p::before: %+v", b)
	}
	if after.Border[0].Style != "" {
		t.Errorf("p + p::before given to the paragraph: %s", after.Describe())
	}

	for _, text := range []string{"Before rule.", "After rule.", "In rule.", "Sig. Rest.", "Nothing added."} {
		if s := lookOf(t, looks, text); !s.Before.IsZero() || !s.After.IsZero() {
			t.Errorf("%q: %s, want nothing added", text, s.Describe())
		}
	}

	if a := lookOf(t, looks, "The end.").After; a.Content != `"fin"` {
		t.Errorf("::after: %+v", a)
	}
}

// What a block adds that holds no text, or only borders, before the next
// line, and that it is only once.
//
// Falsifiers: a block with no text and only a border not standing before
// the next line; one hidden standing; the one after it standing too.
func TestFormGeneratedEmptyBlock(t *testing.T) {
	looks := blockLooks(t, `div.line { border-bottom: 1px solid; width: 50%; }
div.gone { border-top: 1px solid; display: none; }`,
		`<div class="line"></div><p>One.</p><p>Two.</p><div class="gone"></div><p>Three.</p>`)
	want := fb2text.Generated{Display: "block", Width: fb2text.Length{Num: 50, Unit: "%", Said: true}}
	want.Border[2] = lookOf(t, looks, "One.").Before.Border[2]
	if got := lookOf(t, looks, "One.").Before; got != want || got.Border[2].Style != "solid" {
		t.Errorf("one: %+v", got)
	}
	for _, text := range []string{"Two.", "Three."} {
		if b := lookOf(t, looks, text).Before; !b.IsZero() {
			t.Errorf("%q: %+v, want nothing", text, b)
		}
	}
}

// What an inline element adds is its own stretch's, not that of the
// elements inside it.
//
// Falsifier: the stretch of an element inside one with a ::before given
// that ::before too (acc in formOpen keeping it).
func TestFormGeneratedInline(t *testing.T) {
	lines, table := styledForm(t, styledBook(t, `em::before { content: "x"; }`,
		`<p><em>Outer <b>inner</b></em> rest.</p>`))
	const text = "Outer inner rest."
	_, look := lineLook(t, lines, table, text)
	got := map[string]bool{}
	for _, s := range look.Styles {
		got[text[s.Start:s.End]] = !table.Table[s.Style].Before.IsZero()
	}
	if !got["Outer "] || got["inner"] {
		t.Errorf("added before, by stretch: %v", got)
	}
}

// Standard Ebooks' per-book stylesheets draw scene lines with ::before on
// selectors core.css does not have: one block after a block of its kind
// (a diary's entries), and a paragraph after another in a section of a
// kind (a colophon). The shapes are written here, no book's copied: an
// attribute on epub:type, "+" between two compounds of one, and a
// descendant before "p + p", each ending in ::before.
//
// Falsifiers: the ::before given to the first block or paragraph of the
// run (the "+" read without its left side), to a paragraph outside the
// section, or passed over.
func TestFormStandardEbooksLocalShape(t *testing.T) {
	css := `blockquote[epub|type~="z3998:journal-entry"] + blockquote[epub|type~="z3998:journal-entry"]::before {
	border-top: 1px solid; content: ""; display: block; height: 0; margin: 1.5em auto; width: 25%;
}
section[epub|type~="afterword"] p + p::before {
	border-top: 1px solid; content: ""; display: block; margin: auto auto 1em auto; width: 25%;
}`
	lines, table := styledForm(t, styledBook(t, css,
		`<blockquote epub:type="z3998:journal-entry"><p>Entry one.</p></blockquote>
<blockquote epub:type="z3998:journal-entry"><p>Entry two.</p></blockquote>
<section epub:type="afterword"><p>Note one.</p><p>Note two.</p></section>
<p>Outside one.</p><p>Outside two.</p>`))
	if len(table.PassedOver) != 0 {
		t.Errorf("passed over %v", table.PassedOver)
	}
	for text, lined := range map[string]bool{
		"Entry one.": false, "Entry two.": true, "Note one.": false, "Note two.": true,
		"Outside one.": false, "Outside two.": false,
	} {
		s, _ := lineLook(t, lines, table, text)
		b := s.Before
		if got := b.Content == `""` && b.Display == "block" && b.Border[0].Style == "solid" && b.Width.String() == "25%"; got != lined {
			t.Errorf("%q: before %+v, want a line %v", text, b, lined)
		}
	}
}
