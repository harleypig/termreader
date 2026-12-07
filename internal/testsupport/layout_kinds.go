package testsupport

import (
	"fmt"
	"strings"
	"testing"
)

// The kinds of book of the layout part of a book's styles (#190, step 3):
// one for each property the reader takes, and one made to cost. They are
// kept in a file of their own and added at the end of Kinds, so that a
// change to the list beside them merges without a conflict.

func init() {
	Kinds = append(Kinds, layoutKinds...)
	for name, build := range layoutBuilders {
		builders[name] = build
	}
}

var layoutKinds = []Kind{
	{"epub-layout-align", EPUBFormat, Works, Reads, "text-align from a stylesheet: centred, right, end, centred by the block around, left over that, and justify, which is the reader's", "#190: where a book's paragraphs stand"},
	{"epub-layout-sides", EPUBFormat, Works, Reads, "Space at the sides from a stylesheet: a quotation set in from both sides, one inside it set in further by margin and padding, a right margin in percent, a left margin in points", "#190: where a book's paragraphs stand"},
	{"epub-layout-indent", EPUBFormat, Works, Reads, "text-indent from a stylesheet: one for every paragraph, none, a hanging indent, and one of a billion em", "#190: where a book's paragraphs stand"},
	{"epub-layout-space", EPUBFormat, Works, Reads, "margin-top and margin-bottom from a stylesheet: two rows after a scene break, a row below, and a thousand em above", "#190: where a book's paragraphs stand"},
	{"epub-layout-crafted", EPUBFormat, Works, Reads, "Made to cost: 200 blocks nested, each with its own margins and indent in a style attribute, and sides of a billion em", "#190: a book's layout is bounded"},
}

// The stylesheets and the documents of the layout kinds.
const (
	LayoutAlignCSS = `.c { text-align: center; }
.r { text-align: right; }
.e { text-align: end; }
.l { text-align: left; }
.j { text-align: justify; }
`
	LayoutAlignHTML = `<p class="c">Centred line.</p>
<p class="r">Set right.</p>
<p class="e">Set at the end.</p>
<div class="c"><p>Centred by its block.</p><p class="l">Set left again.</p></div>
<p class="j">Justified by the reader alone.</p>
`
	LayoutSidesCSS = `p { margin: 0; }
blockquote { margin: 0 2em; }
.inner { margin-left: 16px; padding-left: 1em; }
.wide { margin-right: 10%; }
.pt { margin-left: 24pt; }
`
	LayoutSidesHTML = `<blockquote><p>Set in from both sides by a quotation, long enough to wrap.</p>
<blockquote class="inner"><p>Deeper still.</p></blockquote></blockquote>
<p class="wide">Kept from the right by a tenth.</p>
<p class="pt">Set in by points.</p>
`
	LayoutIndentCSS = `p { text-indent: 1.5em; }
.none { text-indent: 0; }
.hang { padding-left: 2em; text-indent: -2em; }
.deep { text-indent: 1000000000em; }
`
	LayoutIndentHTML = `<p>Every paragraph by a cell and a half.</p>
<p class="none">No indent at all.</p>
<p class="hang">A hanging indent, the first row out and the rest in.</p>
<p class="deep">An indent too deep to take.</p>
`
	LayoutSpaceCSS = `p { margin: 0; }
.gap { margin-top: 2em; }
.after { margin-bottom: 1em; }
.huge { margin-top: 1000em; }
`
	LayoutSpaceHTML = `<p>Before the break.</p>
<hr/>
<p class="gap">Two rows down after the break.</p>
<p class="after">A row below this one.</p>
<p>Next.</p>
<p class="huge">Three rows at most.</p>
`
	LayoutCraftedCSS = `p { margin-left: 1000000000em; margin-right: 1000000000em; text-indent: -1000000000em; }
`
)

// layoutCraftedHTML returns the document of epub-layout-crafted: depth
// blocks nested, each with margins and an indent of its own.
func layoutCraftedHTML(depth int) string {
	var html strings.Builder
	for i := range depth {
		fmt.Fprintf(&html, `<div style="margin: %dem %dem; text-indent: %dem">`, i+1, i%7, i%5)
	}
	html.WriteString("<p>At the bottom of every block.</p>")
	html.WriteString(strings.Repeat("</div>", depth))
	return html.String() + "\n<p>After them all.</p>\n"
}

var layoutBuilders = map[string]func(testing.TB) Built{
	"epub-layout-align": func(tb testing.TB) Built {
		return styleFormKind(tb, [][2]string{{"align.css", LayoutAlignCSS}}, "", LayoutAlignHTML, []Line{
			{Kind: ParagraphLine, Text: "Centred line."},
			{Kind: ParagraphLine, Text: "Set right."},
			{Kind: ParagraphLine, Text: "Set at the end."},
			{Kind: ParagraphLine, Text: "Centred by its block."},
			{Kind: ParagraphLine, Text: "Set left again."},
			{Kind: ParagraphLine, Text: "Justified by the reader alone."},
		})
	},
	"epub-layout-sides": func(tb testing.TB) Built {
		return styleFormKind(tb, [][2]string{{"sides.css", LayoutSidesCSS}}, "", LayoutSidesHTML, []Line{
			{Kind: ParagraphLine, Text: "Set in from both sides by a quotation, long enough to wrap."},
			{Kind: ParagraphLine, Text: "Deeper still."},
			{Kind: ParagraphLine, Text: "Kept from the right by a tenth."},
			{Kind: ParagraphLine, Text: "Set in by points."},
		})
	},
	"epub-layout-indent": func(tb testing.TB) Built {
		return styleFormKind(tb, [][2]string{{"indent.css", LayoutIndentCSS}}, "", LayoutIndentHTML, []Line{
			{Kind: ParagraphLine, Text: "Every paragraph by a cell and a half."},
			{Kind: ParagraphLine, Text: "No indent at all."},
			{Kind: ParagraphLine, Text: "A hanging indent, the first row out and the rest in."},
			{Kind: ParagraphLine, Text: "An indent too deep to take."},
		})
	},
	"epub-layout-space": func(tb testing.TB) Built {
		return styleFormKind(tb, [][2]string{{"space.css", LayoutSpaceCSS}}, "", LayoutSpaceHTML, []Line{
			{Kind: ParagraphLine, Text: "Before the break."},
			{Kind: EmptyLine},
			{Kind: ParagraphLine, Text: "Two rows down after the break."},
			{Kind: ParagraphLine, Text: "A row below this one."},
			{Kind: ParagraphLine, Text: "Next."},
			{Kind: ParagraphLine, Text: "Three rows at most."},
		})
	},
	"epub-layout-crafted": func(tb testing.TB) Built {
		return styleFormKind(tb, [][2]string{{"crafted.css", LayoutCraftedCSS}}, "", layoutCraftedHTML(200), []Line{
			{Kind: ParagraphLine, Text: "At the bottom of every block."},
			{Kind: ParagraphLine, Text: "After them all."},
		})
	},
}
