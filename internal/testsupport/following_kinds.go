package testsupport

import "testing"

// The kind of book of #190's selectors that need what follows an element:
// :last-child, :only-child, :nth-last-child(), :last-of-type, :empty,
// :has() and "~". Written for the tests; no book's text or stylesheet is
// copied. Kept in a file of its own, as selectors_kinds.go is, so that a
// change to the lists beside it merges without a conflict.

func init() {
	Kinds = append(Kinds, followingKinds...)
	for name, build := range followingBuilders {
		builders[name] = build
	}
}

var followingKinds = []Kind{
	{"epub-following", EPUBFormat, Works, Reads, "Stylesheets whose selectors need what follows an element: the last paragraph set right, an only child in italic, the one before last in capitals, after an empty block not indented, a lead in bold by a :has(), later paragraphs in small capitals by ~, a quotation set in by what comes after it", "#190: :last-child, :has() and ~"},
}

// SEBodyHTML is the body of epub-se-selectors, for a benchmark that repeats
// it into a long book of that shape (#190).
const SEBodyHTML = seHTML

// The text of epub-following, by what its stylesheet does with it.
const (
	FollowingTitle      = "What follows"
	FollowingLede       = "A lead paragraph, bold because its section has a heading right in it."
	FollowingLater      = "A later paragraph, in small capitals because a heading comes before it."
	FollowingBeforeLast = "The one before last in its block, in capitals."
	FollowingLastInDiv  = "The last in its block, as it is."
	FollowingAfterEmpty = "After an empty block, not indented."
	FollowingQuote      = "A quotation, set in because a signature follows it."
	FollowingSignature  = "A signature."
	FollowingOnly       = "An only child, in italic."
	FollowingLast       = "The last paragraph of the section, set right."
)

// FollowingCSS is the stylesheet of epub-following.
const FollowingCSS = `p { margin: 0; text-indent: 1em; }
section > p:last-child { text-align: right; }
.o > p:only-child { font-style: italic; }
div.d > p:nth-last-child(2) { text-transform: uppercase; }
div.e:empty + p { text-indent: 0; }
section:has(> h2) p.lede { font-weight: bold; }
section:has(> h3) p.lede { font-style: italic; }
h2 ~ p.later { font-variant: small-caps; }
blockquote:has(+ p.sig) { margin-left: 2em; }
p.never:last-of-type { text-decoration: underline; }
`

const followingHTML = `<section>
<h2>` + FollowingTitle + `</h2>
<p class="lede">` + FollowingLede + `</p>
<p class="later">` + FollowingLater + `</p>
<div class="d"><p>` + FollowingBeforeLast + `</p><p>` + FollowingLastInDiv + `</p></div>
<div class="e"></div>
<p>` + FollowingAfterEmpty + `</p>
<blockquote><p>` + FollowingQuote + `</p></blockquote>
<p class="sig">` + FollowingSignature + `</p>
<div class="o"><p>` + FollowingOnly + `</p></div>
<p>` + FollowingLast + `</p>
</section>
`

var followingBuilders = map[string]func(testing.TB) Built{
	"epub-following": func(tb testing.TB) Built {
		lines := []Line{{Kind: SectionStart}, {Kind: TitleLine, Text: FollowingTitle}}
		lines = append(lines, paragraphs(FollowingLede, FollowingLater, FollowingBeforeLast, FollowingLastInDiv,
			FollowingAfterEmpty, FollowingQuote, FollowingSignature, FollowingOnly, FollowingLast)...)
		return styleFormKind(tb, [][2]string{{"following.css", FollowingCSS}}, "", followingHTML, lines)
	},
}
