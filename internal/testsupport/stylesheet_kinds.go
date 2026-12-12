package testsupport

import (
	"path"
	"strings"
	"testing"
)

// The kinds of book of the stylesheet study (#221, docs/STYLESHEETS.md):
// the clean and the sloppy kinds of stylesheet it found that no other kind
// already holds. Every stylesheet here is written for the tests in the
// shape the study describes; none is copied from a book, and no text of a
// book is in them. They are kept in a file of their own and added at the
// end of Kinds, as the layout kinds are, so that a change to the list
// beside them merges without a conflict.
//
// Each says what it asks for in colours, sizes and other properties the
// screen does not draw yet, never in a look, a box or a layout the screen
// draws: the tests of every kind in internal/app and internal/epub hold
// that a book outside their own short lists draws as it would without its
// stylesheet. What the reader takes of each is pinned in
// stylesheet_kinds_test.go, through the normal form of its styles.

func init() {
	Kinds = append(Kinds, sheetKinds...)
	for name, build := range sheetBuilders {
		builders[name] = build
	}
}

var sheetKinds = []Kind{
	{"epub-sheet-fallback", EPUBFormat, Works, Reads, "A colour and a background each given twice, the second in a newer form (light-dark()) for a reader that can read it, as pandoc writes them", "#221: a declaration given twice, the second in a newer form"},
	{"epub-sheet-selectors", EPUBFormat, Works, Reads, "Selectors a reader of classes cannot match, as Standard Ebooks writes them: @namespace and epub:type, :has(), :nth-of-type(), a sibling, and ::before with content", "#221: a selector a reader cannot match"},
	{"epub-sheet-hiding", EPUBFormat, Works, Reads, "Text hidden by a stylesheet three ways: display: none shown again inside @supports, off the page by position: absolute and left: -999em, and visibility: hidden", "#221: display: none used to hide or to show, and hidden by position"},
	{"epub-sheet-web-serial", EPUBFormat, Works, Reads, "Not standard: as the web-serial tools leave a book: classes kept with no rule for them, another voice in an inline colour, and one-property size classes", "#221: a class used and never defined; text meaning carried only by a colour"},
	{"epub-sheet-values", EPUBFormat, Works, Reads, "Colours given five ways (a name, #rgb, #rrggbb, rgb(), rgba()) and sizes in units a terminal has no meaning for (pt, rem, pc, vh, %, px)", "#221: colours given five ways; units a terminal has no meaning for"},
	{"epub-sheet-vendor", EPUBFormat, Works, Reads, "Properties in vendor forms: -epub-hyphens, -webkit-hyphens, adobe-hyphenate, -epub-writing-mode, and -moz-pre-wrap as a value", "#221: a property in a vendor form"},
	{"epub-sheet-at-rules", EPUBFormat, Works, Reads, "The at-rules and properties of the EPUB 3 samples: @charset, @font-face naming a font the book does not hold, @page, @media aural, display: oeb-page-head, float and clear", "#221: @font-face with a missing font, and what the samples hold that the others do not"},
	{"epub-sheet-query-link", EPUBFormat, Works, Reads, "Not standard: the stylesheet linked with a query (style.css?v=2), which names no other file in a zip", "#160, #214: a stylesheet linked with a query string"},
	{"epub-sheet-too-large", EPUBFormat, Works, Reads, "Not standard: a stylesheet over the 1 MiB a stylesheet may have, passed over whole", "#189, #214: a stylesheet over the size limit"},
	{"epub-sheet-unparseable", EPUBFormat, Works, Reads, "Not standard: rules that cannot be parsed between rules that can: an unknown at-rule with and without a block, a selector that is no selector, and a block left open at the end", "#221: rules the reader cannot parse"},
	{"epub-sheet-bom", EPUBFormat, Works, Reads, "A stylesheet that begins with a UTF-8 byte order mark", "#221: a byte order mark"},
	{"epub-sheet-utf16", EPUBFormat, Works, Reads, "A stylesheet in UTF-16 with a byte order mark, which EPUB 3.3 allows", "#221: a UTF-16 stylesheet, not checked in other programs"},
	{"epub-sheet-charset", EPUBFormat, Works, Reads, "Not standard: a stylesheet that says @charset \"iso-8859-1\" and holds a byte that is not UTF-8 in a face's name", "#221: a stylesheet in another charset"},
}

// The stylesheets and the documents of the stylesheet kinds. Each line of
// a document is a paragraph whose text says what it shows.
const (
	SheetFallbackCSS = `p.fg { color: #222222; color: light-dark(#222222, #dddddd); }
p.bg { background-color: white; background-color: light-dark(white, black); }
`
	SheetFallbackHTML = `<p class="fg">A colour given twice.</p>
<p class="bg">A ground given twice.</p>
`
	SheetSelectorsCSS = `@charset "utf-8";
@namespace epub "http://www.idpf.org/2007/ops";
[epub|type~="z3998:letter"] { color: #800000; }
section:has(> p.dateline) { color: #008000; }
p:nth-of-type(2) { color: #000080; }
h2 + p { color: #808000; }
p.signature::before { content: "-- "; color: #808080; }
.signature { color: #008080; }
`
	SheetSelectorsHTML = `<section epub:type="z3998:letter"><p class="dateline">Monday.</p>
<p>The body of a letter.</p>
<p class="signature">A. B.</p></section>
`
	SheetHidingCSS = `.titlepage { display: none; }
@supports (font-size: 0) { .titlepage { display: block; } }
.offscreen { left: -999em; position: absolute; }
.ghost { visibility: hidden; }
`
	SheetHidingHTML = `<p class="titlepage">Hidden, then shown again.</p>
<p class="offscreen">Off the page for the eye.</p>
<p class="ghost">Invisible, keeping its space.</p>
`
	SheetWebSerialCSS = `.big { font-size: larger; }
.small { font-size: smaller; }
`
	SheetWebSerialHTML = `<p class="chapter-inner site-text-9">A class with no rule.</p>
<p>A <span style="color: #0000ff">radio message</span> in a voice.</p>
<p><span class="big">Large</span> and <span class="small">small</span>.</p>
`
	SheetValuesCSS = `.n { color: maroon; }
.s { color: #a0b; }
.l { color: #a0b0c0; }
.r { color: rgb(10, 20, 30); }
.a { color: rgba(10, 20, 30, 0.5); }
.pt { font-size: 12pt; }
.rem { font-size: 1.2rem; }
.pc { font-size: 1pc; }
.vh { font-size: 3vh; }
.pct { font-size: 80%; }
.px { font-size: 14px; }
`
	SheetValuesHTML = `<p><span class="n">named</span> <span class="s">short</span> <span class="l">long</span> <span class="r">rgb</span> <span class="a">rgba</span></p>
<p><span class="pt">pt</span> <span class="rem">rem</span> <span class="pc">pc</span> <span class="vh">vh</span> <span class="pct">pct</span> <span class="px">px</span></p>
`
	SheetVendorCSS = `p.v { -epub-hyphens: auto; -webkit-hyphens: auto; adobe-hyphenate: none; -epub-writing-mode: horizontal-tb; }
p.w { white-space: -moz-pre-wrap; }
`
	SheetVendorHTML = `<p class="v">Hyphens in three spellings.</p>
<p class="w">A value in a vendor form.</p>
`
	SheetAtRulesCSS = `@charset "utf-8";
@font-face { font-family: "Missing Face"; src: url(fonts/missing.otf); }
@page { margin: 5pt; }
@media aural { p { color: red; } }
.head { display: oeb-page-head; }
.side { float: right; clear: both; color: #0a0a0a; }
.face { font-family: "Missing Face", serif; }
`
	SheetAtRulesHTML = `<p class="head">A running head.</p>
<p class="side">Set to one side.</p>
<p class="face">In a face the book does not hold.</p>
`
	SheetQueryCSS  = ".q { color: #cc0000; }\n"
	SheetQueryHTML = "<p class=\"q\">Coloured by a stylesheet linked with a query.</p>\n"
	// SheetTooLargeRule is the one rule of the stylesheet of
	// epub-sheet-too-large; a comment after it takes it past the bound.
	SheetTooLargeRule   = ".big { color: #ff0000; }\n"
	SheetTooLargeHTML   = "<p class=\"big\">Not coloured: its stylesheet is too large.</p>\n"
	SheetUnparseableCSS = `@unknown-rule something;
.a { color: #111111; }
@weird { p { color: red; } }
p..x, ### { color: #333333; }
.b { color: #222222; }
.c { color: #444444;
`
	SheetUnparseableHTML = `<p class="a">After an unknown at-rule.</p>
<p class="x">A selector that is no selector.</p>
<p class="b">After an unknown block.</p>
<p class="c">In a block left open.</p>
`
	SheetBOMCSS      = ".m { color: #00bb00; }\n"
	SheetBOMHTML     = "<p class=\"m\">Coloured past a byte order mark.</p>\n"
	SheetUTF16CSS    = ".w { color: #0000bb; }\n"
	SheetUTF16HTML   = "<p class=\"w\">Coloured by a stylesheet in UTF-16.</p>\n"
	SheetCharsetHTML = "<p class=\"f\">In a face named in Latin-1.</p>\n"
)

// sheetTooLarge is the stylesheet of epub-sheet-too-large: its rule, then
// a comment that takes it a little over 1 MiB, the bound of
// internal/epub's maxStyleSize.
func sheetTooLarge() string {
	return SheetTooLargeRule + "/*" + strings.Repeat("x", 1<<20) + "*/\n"
}

// sheetCharset is the stylesheet of epub-sheet-charset: a face named
// "Café" with the é as its one Latin-1 byte, 0xE9, which is not UTF-8.
func sheetCharset() []byte {
	return []byte("@charset \"iso-8859-1\";\n.f { font-family: \"Caf\xe9\"; color: #b0b0b0; }\n")
}

// sheetKind builds a book as styleFormKind does, with the stylesheets as
// bytes: the document links href (none where it is ""), which may differ
// from the name of the file it finds, and takes epub:type as XHTML does
// where the stylesheet selects by it.
func sheetKind(tb testing.TB, sheets []File, href, html string, lines []Line) Built {
	tb.Helper()
	b := scriptBook(tb, Latin, StyleFormText)
	files := EPUBFiles(tb, b)
	doc := &files[4]
	doc.Content = Replace(tb, doc.Content, "<p>"+StyleFormText+"</p>", html)
	if strings.Contains(html, "epub:type") {
		doc.Content = Replace(tb, doc.Content, `<html xmlns="http://www.w3.org/1999/xhtml">`,
			`<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops">`)
	}
	if href != "" {
		doc.Content = Replace(tb, doc.Content, "</head>", `<link rel="stylesheet" type="text/css" href="`+href+`"/></head>`)
	}
	dir := path.Dir(doc.Name)
	for _, s := range sheets {
		files = append(files, File{Name: path.Join(dir, s.Name), Content: s.Content})
	}
	k := epubOfFiles(tb, b, files)
	k.Lines = append(k.Lines[:len(k.Lines)-1], lines...)
	return k
}

// paragraphs returns the lines of paragraphs of the texts.
func paragraphs(texts ...string) []Line {
	lines := make([]Line, 0, len(texts))
	for _, t := range texts {
		lines = append(lines, Line{Kind: ParagraphLine, Text: t})
	}
	return lines
}

// oneSheet builds a book of one stylesheet, linked by its own name.
func oneSheet(tb testing.TB, css, html string, texts ...string) Built {
	tb.Helper()
	return sheetKind(tb, []File{Text("sheet.css", css)}, "sheet.css", html, paragraphs(texts...))
}

var sheetBuilders = map[string]func(testing.TB) Built{
	"epub-sheet-fallback": func(tb testing.TB) Built {
		return oneSheet(tb, SheetFallbackCSS, SheetFallbackHTML, "A colour given twice.", "A ground given twice.")
	},
	"epub-sheet-selectors": func(tb testing.TB) Built {
		return oneSheet(tb, SheetSelectorsCSS, SheetSelectorsHTML, "Monday.", "The body of a letter.", "A. B.")
	},
	"epub-sheet-hiding": func(tb testing.TB) Built {
		return oneSheet(tb, SheetHidingCSS, SheetHidingHTML, "Hidden, then shown again.", "Off the page for the eye.", "Invisible, keeping its space.")
	},
	"epub-sheet-web-serial": func(tb testing.TB) Built {
		return oneSheet(tb, SheetWebSerialCSS, SheetWebSerialHTML, "A class with no rule.", "A radio message in a voice.", "Large and small.")
	},
	"epub-sheet-values": func(tb testing.TB) Built {
		return oneSheet(tb, SheetValuesCSS, SheetValuesHTML, "named short long rgb rgba", "pt rem pc vh pct px")
	},
	"epub-sheet-vendor": func(tb testing.TB) Built {
		return oneSheet(tb, SheetVendorCSS, SheetVendorHTML, "Hyphens in three spellings.", "A value in a vendor form.")
	},
	"epub-sheet-at-rules": func(tb testing.TB) Built {
		return oneSheet(tb, SheetAtRulesCSS, SheetAtRulesHTML, "A running head.", "Set to one side.", "In a face the book does not hold.")
	},
	"epub-sheet-query-link": func(tb testing.TB) Built {
		return sheetKind(tb, []File{Text("style.css", SheetQueryCSS)}, "style.css?v=2", SheetQueryHTML,
			paragraphs("Coloured by a stylesheet linked with a query."))
	},
	"epub-sheet-too-large": func(tb testing.TB) Built {
		return oneSheet(tb, sheetTooLarge(), SheetTooLargeHTML, "Not coloured: its stylesheet is too large.")
	},
	"epub-sheet-unparseable": func(tb testing.TB) Built {
		return oneSheet(tb, SheetUnparseableCSS, SheetUnparseableHTML,
			"After an unknown at-rule.", "A selector that is no selector.", "After an unknown block.", "In a block left open.")
	},
	"epub-sheet-bom": func(tb testing.TB) Built {
		return sheetKind(tb, []File{{Name: "sheet.css", Content: append([]byte{0xef, 0xbb, 0xbf}, SheetBOMCSS...)}}, "sheet.css", SheetBOMHTML,
			paragraphs("Coloured past a byte order mark."))
	},
	"epub-sheet-utf16": func(tb testing.TB) Built {
		return sheetKind(tb, []File{{Name: "sheet.css", Content: utf16LE([]byte(SheetUTF16CSS))}}, "sheet.css", SheetUTF16HTML,
			paragraphs("Coloured by a stylesheet in UTF-16."))
	},
	"epub-sheet-charset": func(tb testing.TB) Built {
		return sheetKind(tb, []File{{Name: "sheet.css", Content: sheetCharset()}}, "sheet.css", SheetCharsetHTML,
			paragraphs("In a face named in Latin-1."))
	},
}
