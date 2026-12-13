package epub

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// Standard Ebooks' selectors (#190, step 5), on the book in their shape:
// what each rule chooses, by the line it lands on.
//
// Falsifiers, by line: the attribute selector in a namespace not read
// (no letter: the dateline neither italic nor set right); :first-child or
// "+" not read, or "+" not counting the <hr> that holds no text (the
// first paragraph or the one after the break indented); the id with
// :nth-of-type() not read, or counting every element rather than those of
// its name (the third paragraph neither centred nor in capitals); :not()
// not read (the body indented); the off-page position not taken as
// hidden, or marked unsure by the ::before rule, which styles no element.
func TestFormStandardEbooksShape(t *testing.T) {
	lines, table := kindForm(t, "epub-se-selectors")
	for _, tt := range []struct {
		text string
		want func(fb2text.Style) bool
	}{
		{testsupport.SETitlePage, func(s fb2text.Style) bool { return s.OffPage() && s.Hidden() && !s.Unsure }},
		{testsupport.SEFirst, func(s fb2text.Style) bool { return s.Indent.String() == "0" }},
		{testsupport.SESecond, func(s fb2text.Style) bool { return s.Indent.String() == "1em" }},
		{testsupport.SEThird, func(s fb2text.Style) bool { return s.Align == "center" && s.Transform == "uppercase" }},
		{testsupport.SEAfterBreak, func(s fb2text.Style) bool { return s.Indent.String() == "0" }},
		{testsupport.SEDateline, func(s fb2text.Style) bool { return s.Align == "right" && s.Slant == "italic" }},
		{testsupport.SESalutation, func(s fb2text.Style) bool { return s.SmallCaps == "small-caps" }},
		{testsupport.SEBody, func(s fb2text.Style) bool { return s.Indent.String() == "0" && s.Margin[3].String() == "2.5em" }},
		{testsupport.SESignature, func(s fb2text.Style) bool { return s.SmallCaps == "small-caps" && s.Align == "right" }},
		{testsupport.SETelegram, func(s fb2text.Style) bool { return s.SmallCaps == "small-caps" && s.Align == "" }},
	} {
		if s, _ := lineLook(t, lines, table, tt.text); !tt.want(s) {
			t.Errorf("%q: %s", tt.text, s.Describe())
		}
	}
	passed := fmt.Sprint(table.PassedOver)
	if !strings.Contains(passed, "core.css 1 selector") || strings.Contains(passed, "could show it") {
		t.Errorf("passed over %s, want core.css's one selector and no unsure block", passed)
	}
}

// What each selector kind reads, and what it is passed over for.
//
// Falsifier: a kind read that should be passed over (:has() of two
// compounds, :has() in :has()), or one passed over that is read (a
// pseudo-class that needs what follows, "~"); a
// pseudo-element counted as able to show a block; specificity counting an
// id as a class.
func TestParseSelector(t *testing.T) {
	for _, tt := range []struct {
		sel          string
		ok, styles   bool
		spec, nParts int
	}{
		{`p`, true, true, 1, 1},
		{`div.a > p + p`, true, true, 256 + 3, 3},
		{`#c2 > p:nth-of-type(2n+1)`, true, true, 1<<16 + 256 + 1, 2},
		{`[epub|type~="z3998:letter"] i`, true, true, 256 + 1, 2},
		{`*|*[ *|type = x i ]`, true, true, 256, 1},
		{`p:not(.a, #b, [lang|=en])`, true, true, 1<<16 + 1, 1},
		{`:root`, true, true, 256, 1},
		{`h2 ~ p`, true, true, 2, 2},
		{`p:last-child`, true, true, 257, 1},
		{`section:has(> p)`, true, true, 2, 1},
		{`li:only-of-type:empty:nth-last-child(2n+1)`, true, true, 3*256 + 1, 1},
		{`div:has(.a, #b)`, true, true, 1<<16 + 1, 1},
		{`section:has(> h2 + p)`, false, true, 0, 0},
		{`a:has(b:has(c))`, false, true, 0, 0},
		{`p:nth-last-child(2n of .a)`, false, true, 0, 0},
		{`a:hover`, false, true, 0, 0},
		{`p::before`, false, false, 0, 0},
		{`p + p:after`, false, false, 0, 0},
		{`p..x`, false, true, 0, 0},
		{`p >`, false, true, 0, 0},
		{`p:nth-child(2n of .a)`, false, true, 0, 0},
		{`p` + strings.Repeat(":not(", maxNotDepth+1) + "a" + strings.Repeat(")", maxNotDepth+1), false, true, 0, 0},
	} {
		sel, ok, styles := parseSelector(tt.sel)
		if ok != tt.ok || styles != tt.styles || ok && (sel.spec != tt.spec || len(sel.parts) != tt.nParts) {
			t.Errorf("%q: ok %v styles %v spec %d parts %d, want %v %v %d %d", tt.sel, ok, styles, sel.spec, len(sel.parts), tt.ok, tt.styles, tt.spec, tt.nParts)
		}
	}
}

// Matching: a descendant tried past the nearest element its compound
// names, "+" over an element hidden by its style attribute, the attribute
// operators and the i flag, and looks remembered per element before.
//
// Falsifiers: the descendant matched at the nearest element alone ("a >
// b c" missing the outer b); "+" skipping an element that holds no text
// or is left out; an operator taken as another; the memo keying a
// paragraph without the element before it, so the second "after the
// note" paragraph takes the first one's look or the other way round.
func TestFormSelectorsMatch(t *testing.T) {
	css := `.a > .b .c { color: red; }
.n + p { font-style: italic; }
[lang|=en] { font-weight: bold; }
[data-x^=ab][data-x$=yz][data-x*=mm] { text-align: right; }
[title=Loud i] { text-transform: uppercase; }`
	looks := blockLooks(t, css, `<div class="a"><div class="b"><div class="b"><p class="c">Backtracked.</p></div></div></div>
<div><p class="n">A note.</p><p>After the note.</p><p>After a paragraph.</p></div>
<div><p class="n">A second note.</p><span style="display:none">x</span><p>After a left-out span.</p></div>
<p lang="en-GB">English.</p><p lang="english">Not English.</p>
<p data-x="abmmyz">All three.</p><p data-x="abyz">Two of three.</p>
<p title="LOUD">Loud.</p>`)
	for text, want := range map[string]string{
		"Backtracked.":           "colour #ff0000",
		"After the note.":        "italic",
		"After a paragraph.":     "",
		"After a left-out span.": "",
		"English.":               "bold",
		"Not English.":           "",
		"All three.":             "right",
		"Two of three.":          "",
		"Loud.":                  "capitals",
	} {
		if got := lookOf(t, looks, text).Describe(); !strings.Contains(got, want) || want == "" && got != "" {
			t.Errorf("%q: %q, want %q in it", text, got, want)
		}
	}

	// :nth-child() counts every element, the one left out too, and keeps
	// no look in the memo
	looks = blockLooks(t, `p:nth-child(odd) { text-decoration: underline; }`,
		`<div><p>One.</p><span style="display:none">x</span><p>Three.</p><p>Four.</p></div>`)
	for text, want := range map[string]string{"One.": "underline", "Three.": "underline", "Four.": ""} {
		if got := lookOf(t, looks, text).Describe(); !strings.Contains(got, want) || want == "" && got != "" {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

// A book whose selectors are made to cost - descendants nested as deep as
// the form follows, each rule able to be tried every way through - stops
// at the bound of the work and says so. The bound is lowered here so that
// the race detector does not make the test slow, and the counter is what
// the test pins; at the real bound, 200 such rules over 200 paragraphs 60
// deep read in 0.37 s against 8 ms with one plain rule (2026-12-12).
//
// Falsifier: matching descendants without counting each compound tried,
// so a selector of many parts over deep nesting tries every way through
// (the test then runs for minutes).
func TestFormSelectorsCraftedCost(t *testing.T) {
	old := maxFormWork
	maxFormWork = 1 << 20
	defer func() { maxFormWork = old }()

	var css, body strings.Builder
	for i := range 200 {
		fmt.Fprintf(&css, "section %s p.x%d { color: red; }\n", strings.Repeat("div ", 12), i)
	}
	for range 200 {
		body.WriteString(strings.Repeat("<div>", 60) + `<p class="x7">Deep.</p>` + strings.Repeat("</div>", 60) + "\n")
	}
	crafted := styledBook(t, css.String(), body.String())
	start := time.Now()
	_, table := styledForm(t, crafted)
	t.Logf("crafted %v at a bound of %d", time.Since(start), maxFormWork)
	if !strings.Contains(fmt.Sprint(table.PassedOver), "reached its bound") {
		t.Errorf("the bound of the work is not said: %v", table.PassedOver)
	}
}
