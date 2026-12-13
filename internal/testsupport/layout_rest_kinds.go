package testsupport

import (
	"fmt"
	"strings"
	"testing"
)

// The kinds of book of the rest of step 3 of #190: a border at one side,
// lines kept as written, page breaks, blocks a book hides, and the space of
// blocks nested in each other in two units. Kept in a file of their own, as
// layout_kinds.go is, so that a change to the lists beside them merges
// without a conflict.

func init() {
	Kinds = append(Kinds, layoutRestKinds...)
	for name, build := range layoutRestBuilders {
		builders[name] = build
	}
}

var layoutRestKinds = []Kind{
	{"epub-layout-rule", EPUBFormat, Works, Reads, "border-left on a quotation, border-right on a note, and a border on all four sides, which is a box's", "#190: a border at one side"},
	{"epub-layout-kept", EPUBFormat, Works, Reads, "white-space: pre-line on a poem and pre-wrap on an address: the book's lines kept, the text unchanged", "#190: lines kept as written"},
	{"epub-layout-break", EPUBFormat, Works, Reads, "page-break-before, break-before and page-break-after between paragraphs: a row of space, never a new screen", "#190: page breaks"},
	{"epub-layout-mixed", EPUBFormat, Works, Reads, "A body margin in percent around a quotation set in by em: both sides of the quotation keep their em", "#190: space in two units"},
	{"epub-hidden", EPUBFormat, Works, Reads, "display: none on a paragraph and on a block around one, visibility: hidden, and visible text inside a hidden block made visible again", "#190: blocks a book hides"},
	{"epub-hidden-unsure", EPUBFormat, Works, Reads, "Text hidden by display: none that an @supports the reader does not read shows again, and one hidden by a rule a :has() selector could undo: both shown", "#190: blocks a book hides"},
	{"epub-hidden-crafted", EPUBFormat, Works, Reads, "Made to cost: 2,000 hidden blocks, 500 rules inside at-rules not read, and @supports nested 1,000 deep", "#190: hiding is bounded"},
}

// The stylesheets and the documents of the kinds above.
const (
	LayoutRuleCSS = `p { margin: 0; }
blockquote { border-left: 3px solid #ccc; margin: 0 1em; padding-left: 1em; }
.side { border-right: 1px dotted; }
.none { border-left: none; }
.boxed { border: 1px solid; }
`
	LayoutRuleHTML = `<blockquote><p>Quoted with a line at its left, long enough to wrap onto a second row.</p></blockquote>
<p class="side">A note with a line at its right.</p>
<p class="none">No line at all.</p>
<div class="boxed"><p>Boxed on four sides.</p></div>
`
	LayoutKeptCSS = `.poem { white-space: pre-line; }
.addr { white-space: pre-wrap; }
`
	LayoutKeptHTML = `<p class="poem">Roses are red,
violets are blue,
the lines stay as written.</p>
<p class="addr">One Road
Some Town</p>
<p>Not kept,
so one line.</p>
`
	LayoutBreakCSS = `p { margin: 0; }
.pb { page-break-before: always; }
.bb { break-before: page; }
.pa { page-break-after: always; }
`
	LayoutBreakHTML = `<p>First.</p>
<p class="pb">After a page break.</p>
<p class="bb">After another.</p>
<p class="pa">A page break after this one.</p>
<p>Last.</p>
`
	LayoutMixedCSS = `body { margin: 0 5%; }
p { margin: 0; }
blockquote { margin: 0 2em; }
`
	LayoutMixedHTML = `<p>Set at the page's margin.</p>
<blockquote><p>Set in by its own em inside the body's percent.</p></blockquote>
`
	HiddenCSS = `.gone { display: none; }
.invis { visibility: hidden; }
.again { visibility: visible; }
`
	HiddenHTML = `<p>Shown first.</p>
<p class="gone">Left out by display.</p>
<div class="gone"><p>Left out with its block.</p></div>
<p class="invis">Invisible.</p>
<div class="invis"><p class="again">Visible again inside.</p></div>
<p>Shown last.</p>
`
	HiddenUnsureCSS = `.sr { display: none; }
@supports (not-a-property: 1) { .sr { display: block; } }
.note { display: none; }
section:has(> h2 + p) .note { display: block; }
`
	HiddenUnsureHTML = `<p>Shown.</p>
<p class="sr">Hidden, unless an @supports shows it.</p>
<p class="note">Hidden, unless a :has() selector shows it.</p>
`
)

// hiddenCraftedCSS and hiddenCraftedHTML make epub-hidden-crafted.
func hiddenCraftedCSS() string {
	var css strings.Builder
	css.WriteString(".h { display: none; }\n")
	for i := range 500 {
		fmt.Fprintf(&css, "@container (min-width: %dpx) { .x%d { display: block; } }\n", i, i)
	}
	css.WriteString(strings.Repeat("@supports (q: 1) { ", 1000))
	css.WriteString(".h { display: block; }")
	css.WriteString(strings.Repeat(" }", 1000))
	return css.String()
}

func hiddenCraftedHTML(n int) string {
	var html strings.Builder
	for i := range n {
		fmt.Fprintf(&html, "<p class=\"h x%d\">Hidden %d.</p>\n", i%500, i)
	}
	return html.String() + "<p>Shown at the end.</p>\n"
}

// HiddenCraftedCount is how many hidden blocks epub-hidden-crafted has.
const HiddenCraftedCount = 2000

var layoutRestBuilders = map[string]func(testing.TB) Built{
	"epub-layout-rule": func(tb testing.TB) Built {
		return styleFormKind(tb, [][2]string{{"rule.css", LayoutRuleCSS}}, "", LayoutRuleHTML, []Line{
			{Kind: ParagraphLine, Text: "Quoted with a line at its left, long enough to wrap onto a second row."},
			{Kind: ParagraphLine, Text: "A note with a line at its right."},
			{Kind: ParagraphLine, Text: "No line at all."},
			{Kind: ParagraphLine, Text: "Boxed on four sides."},
		})
	},
	"epub-layout-kept": func(tb testing.TB) Built {
		return styleFormKind(tb, [][2]string{{"kept.css", LayoutKeptCSS}}, "", LayoutKeptHTML, []Line{
			{Kind: ParagraphLine, Text: "Roses are red, violets are blue, the lines stay as written."},
			{Kind: ParagraphLine, Text: "One Road Some Town"},
			{Kind: ParagraphLine, Text: "Not kept, so one line."},
		})
	},
	"epub-layout-break": func(tb testing.TB) Built {
		return styleFormKind(tb, [][2]string{{"break.css", LayoutBreakCSS}}, "", LayoutBreakHTML, []Line{
			{Kind: ParagraphLine, Text: "First."},
			{Kind: ParagraphLine, Text: "After a page break."},
			{Kind: ParagraphLine, Text: "After another."},
			{Kind: ParagraphLine, Text: "A page break after this one."},
			{Kind: ParagraphLine, Text: "Last."},
		})
	},
	"epub-layout-mixed": func(tb testing.TB) Built {
		return styleFormKind(tb, [][2]string{{"mixed.css", LayoutMixedCSS}}, "", LayoutMixedHTML, []Line{
			{Kind: ParagraphLine, Text: "Set at the page's margin."},
			{Kind: ParagraphLine, Text: "Set in by its own em inside the body's percent."},
		})
	},
	"epub-hidden": func(tb testing.TB) Built {
		return styleFormKind(tb, [][2]string{{"hidden.css", HiddenCSS}}, "", HiddenHTML, []Line{
			{Kind: ParagraphLine, Text: "Shown first."},
			{Kind: ParagraphLine, Text: "Left out by display."},
			{Kind: ParagraphLine, Text: "Left out with its block."},
			{Kind: ParagraphLine, Text: "Invisible."},
			{Kind: ParagraphLine, Text: "Visible again inside."},
			{Kind: ParagraphLine, Text: "Shown last."},
		})
	},
	"epub-hidden-unsure": func(tb testing.TB) Built {
		return styleFormKind(tb, [][2]string{{"unsure.css", HiddenUnsureCSS}}, "", HiddenUnsureHTML, []Line{
			{Kind: ParagraphLine, Text: "Shown."},
			{Kind: ParagraphLine, Text: "Hidden, unless an @supports shows it."},
			{Kind: ParagraphLine, Text: "Hidden, unless a :has() selector shows it."},
		})
	},
	"epub-hidden-crafted": func(tb testing.TB) Built {
		lines := make([]Line, 0, HiddenCraftedCount+1)
		for i := range HiddenCraftedCount {
			lines = append(lines, Line{Kind: ParagraphLine, Text: fmt.Sprintf("Hidden %d.", i)})
		}
		lines = append(lines, Line{Kind: ParagraphLine, Text: "Shown at the end."})
		return styleFormKind(tb, [][2]string{{"crafted.css", hiddenCraftedCSS()}}, "", hiddenCraftedHTML(HiddenCraftedCount), lines)
	},
}
