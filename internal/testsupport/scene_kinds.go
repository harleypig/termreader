package testsupport

import "testing"

// The kind of book of #190's scenes: what a stylesheet adds before and
// after a block (::before, ::after), drawn in rows that hold no text of the
// book. Written for the tests; no book's text or stylesheet is copied. Kept
// in a file of its own, as following_kinds.go is, so that a change to the
// lists beside it merges without a conflict.

func init() {
	Kinds = append(Kinds, sceneKinds...)
	for name, build := range sceneBuilders {
		builders[name] = build
	}
}

var sceneKinds = []Kind{
	{"epub-scenes", EPUBFormat, Works, Reads, "A stylesheet that draws scene breaks: an <hr> as a short line, an empty block whose ::before is \"* * *\", a paragraph whose ::before is a short line, one whose ::after is a line under it, text added in the line (not drawn), q::before with empty content, and an ::after on the last paragraph of the book", "#190: ::before and ::after"},
}

// The text of epub-scenes, by what its stylesheet adds by it.
const (
	ScenesFirst     = "The first scene ends here."
	ScenesAfterRule = "A new scene, after a short line."
	ScenesAfterMark = "Another, after three stars."
	ScenesLined     = "A paragraph with a short line above it."
	// ScenesUnder and ScenesInline are read without the quotation marks
	// the reader draws around a <q> (#190), "line" and "Said"
	ScenesUnder  = "A paragraph with a line under it."
	ScenesInline = "Said this, with a label before it."
	ScenesLast   = "The last paragraph, whose line after it is not drawn."
)

// ScenesMark is what the stylesheet of epub-scenes draws for its empty
// block, written there with the second star an escape, which takes the
// one space after it as its end.
const ScenesMark = "* * *"

// ScenesCSS is the stylesheet of epub-scenes.
const ScenesCSS = `p { margin: 0; text-indent: 1em; }
hr { border: none; border-top: 1px solid; height: 0; margin: 1.5em auto; width: 25%; }
div.mark::before { content: "* \2a  *"; display: block; }
p.lined::before { border-top: 1px solid; content: ""; display: block; width: 10em; }
p.under::after { border-bottom: 1px solid; content: ''; display: block; }
span.label::before { content: "Label: "; }
q::before, q::after { content: ""; }
p.last::after { content: "The end"; display: block; }
`

const scenesHTML = `<p>` + ScenesFirst + `</p>
<hr/>
<p>` + ScenesAfterRule + `</p>
<div class="mark"></div>
<p>` + ScenesAfterMark + `</p>
<p class="lined">` + ScenesLined + `</p>
<p class="under">A paragraph with a <q>line</q> under it.</p>
<p><q>Said</q> this, with <span class="label">a label</span> before it.</p>
<p class="last">` + ScenesLast + `</p>
`

var sceneBuilders = map[string]func(testing.TB) Built{
	"epub-scenes": func(tb testing.TB) Built {
		lines := []Line{{Kind: ParagraphLine, Text: ScenesFirst}, {Kind: EmptyLine}}
		lines = append(lines, paragraphs(ScenesAfterRule, ScenesAfterMark, ScenesLined, ScenesUnder, ScenesInline, ScenesLast)...)
		return styleFormKind(tb, [][2]string{{"scenes.css", ScenesCSS}}, "", scenesHTML, lines)
	},
}
