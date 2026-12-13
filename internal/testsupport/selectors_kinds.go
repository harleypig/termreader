package testsupport

import "testing"

// The kind of book of step 5 of #190, Standard Ebooks' selectors: a book
// whose stylesheets choose what they style the way Standard Ebooks' do.
// Written for the tests in that shape; no book's text or stylesheet is
// copied. Kept in a file of its own, as voices_kinds.go is, so that a
// change to the lists beside it merges without a conflict.

func init() {
	Kinds = append(Kinds, selectorsKinds...)
	for name, build := range selectorsBuilders {
		builders[name] = build
	}
}

var selectorsKinds = []Kind{
	{"epub-se-selectors", EPUBFormat, Works, Reads, "Stylesheets in Standard Ebooks' shape: a letter laid out by epub:type, paragraphs after a break or first in their section not indented, one picked by its id and place, bold in small capitals, a title page put off the page, and rules the reader does not read that cannot show it", "#190, step 5: Standard Ebooks' selectors"},
}

// The text of epub-se-selectors, by what its stylesheets do with it.
const (
	SETitlePage   = "A title page, for a screen reader only."
	SEFirst       = "The first paragraph of the chapter, not indented."
	SESecond      = "A second paragraph, indented, with a few words in small capitals."
	SESecondBold  = "a few words"
	SEThird       = "A third, picked by its place, centred in capitals."
	SEAfterBreak  = "After the break, not indented."
	SEDateline    = "Tuesday evening."
	SESalutation  = "My dear friend,"
	SEBody        = "The body of the letter, in italic, with a title upright."
	SEBodyTitle   = "a title"
	SEValediction = "Yours ever,"
	SESignature   = "A. N."
	SETelegram    = "Arrive Tuesday stop."
)

// SECoreCSS and SECompatCSS are the stylesheets of epub-se-selectors: the
// book's own, and one that hides the title page for an old reader and
// shows it again for those that read @supports.
const (
	SECoreCSS = `@charset "utf-8";
@namespace epub "http://www.idpf.org/2007/ops";
b, strong { font-variant: small-caps; font-weight: normal; }
p { margin: 0; text-indent: 1em; }
section > p:first-child, hr + p { text-indent: 0; }
#chapter-2 > p:nth-of-type(3) { text-align: center; text-transform: uppercase; text-indent: 0; }
blockquote[epub|type~="z3998:letter"] { font-style: italic; margin: 1em 2.5em; }
[epub|type~="z3998:letter"] i { font-style: normal; }
[epub|type~="se:letter.dateline"], [epub|type~="z3998:valediction"] { text-align: right; }
[epub|type~="z3998:salutation"] { font-variant: small-caps; text-indent: 0; }
p[epub|type~="z3998:signature"] { font-variant: small-caps; text-align: right; }
blockquote p:not([epub|type]) { text-indent: 0; }
.telegram { font-variant: all-small-caps; }
section[epub|type~="titlepage"] p { left: -999em; position: absolute; }
blockquote p:last-child { margin-bottom: 0; }
section p + p::before { content: ""; display: block; }
`
	SECompatCSS = `@namespace epub "http://www.idpf.org/2007/ops";
section[epub|type~="titlepage"] p { display: none; }
@supports (font-size: 0) {
	section[epub|type~="titlepage"] p { display: block; }
}
`
	seHTML = `<section epub:type="titlepage"><p>` + SETitlePage + `</p></section>
<section id="chapter-2" epub:type="chapter">
<p>` + SEFirst + `</p>
<p>A second paragraph, indented, with <b>` + SESecondBold + `</b> in small capitals.</p>
<p>` + SEThird + `</p>
<hr/>
<p>` + SEAfterBreak + `</p>
<blockquote epub:type="z3998:letter">
<p epub:type="se:letter.dateline">` + SEDateline + `</p>
<p epub:type="z3998:salutation">` + SESalutation + `</p>
<p>The body of the letter, in italic, with <i>` + SEBodyTitle + `</i> upright.</p>
<p epub:type="z3998:valediction">` + SEValediction + `</p>
<p epub:type="z3998:signature">` + SESignature + `</p>
</blockquote>
<p class="telegram">` + SETelegram + `</p>
</section>
`
)

var selectorsBuilders = map[string]func(testing.TB) Built{
	"epub-se-selectors": func(tb testing.TB) Built {
		lines := paragraphs(SETitlePage, SEFirst)
		lines = append(lines, Line{Kind: ParagraphLine, Text: SESecond, Emphasised: []string{SESecondBold}},
			Line{Kind: ParagraphLine, Text: SEThird}, Line{Kind: EmptyLine})
		lines = append(lines, paragraphs(SEAfterBreak, SEDateline, SESalutation)...)
		lines = append(lines, Line{Kind: ParagraphLine, Text: SEBody, Emphasised: []string{SEBodyTitle}})
		lines = append(lines, paragraphs(SEValediction, SESignature, SETelegram)...)
		return styleFormKind(tb, [][2]string{{"core.css", SECoreCSS}, {"compat.css", SECompatCSS}},
			`<link rel="stylesheet" href="compat.css"/>`, seHTML, lines)
	},
}
