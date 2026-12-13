// What the reader takes today of each kind of the stylesheet study (#221).
// An external test package, as read_test.go is: the pins go through
// internal/epub, whose tests import package testsupport.
package testsupport_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/harleypig/termreader/internal/epub"
	"github.com/harleypig/termreader/internal/testsupport"
)

// sheetForm returns the normal form of the last n lines of the book of the
// kind, one string a line: its text and its block's look, then each
// stretch whose look differs, its text and what differs; and what of its
// styles was passed over.
func sheetForm(t *testing.T, kind string, n int) (form []string, passedOver string) {
	t.Helper()
	data := testsupport.BuildKind(t, kind).Data
	_, lines, table, err := epub.ParseStyles(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("%s: %v", kind, err)
	}
	if len(lines) < n || len(table.Lines) != len(lines) {
		t.Fatalf("%s: %d lines and the form of %d, want at least %d", kind, len(lines), len(table.Lines), n)
	}
	for i := len(lines) - n; i < len(lines); i++ {
		l, f := lines[i], table.Lines[i]
		s := fmt.Sprintf("%q: %s", l.Text, table.Table[f.Style].Describe())
		for _, st := range f.Styles {
			s += fmt.Sprintf(" | %q: %s", l.Text[st.Start:st.End], table.Table[st.Style].DescribeAgainst(table.Table[f.Style]))
		}
		form = append(form, s)
	}
	return form, fmt.Sprint(table.PassedOver)
}

// sheetFiles returns the files of the book of the kind, unpacked.
func sheetFiles(t *testing.T, kind string) map[string][]byte {
	t.Helper()
	data := testsupport.BuildKind(t, kind).Data
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name], err = io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

// Each kind of the stylesheet study, and what the reader takes of it today:
// the form of its lines and what it passed over. A pin, not a judgement:
// where the reader differs from CSS, the comment beside the row says so,
// and the row changes when the reader does.
//
// Falsifier, row by row: the reader taking a look the row does not name,
// or losing one it names (a second, newer declaration winning over the
// first; a selector it cannot match matched; @supports no longer read; a
// stylesheet linked with a query not found; one over the bound read; the
// rule after an unknown at-rule lost; a byte order mark or UTF-16 no longer
// read; a byte that is not UTF-8 kept), or anything newly passed over.
// What it does not cover: how the screen draws any of it, which the tests
// of every kind in internal/app hold to "as without the stylesheet".
func TestSheetKindsForm(t *testing.T) {
	for _, tt := range []struct {
		kind   string
		form   []string
		passed string
	}{
		// CSS: a reader that cannot use the second value keeps the first
		{"epub-sheet-fallback", []string{
			`"A colour given twice.": colour #222222`,
			`"A ground given twice.": background #ffffff`,
		}, "[]"},
		// the attribute selector colours the letter, which the dateline
		// takes inside it; the second <p> is the body; h2 + p matches
		// nothing here; :has() and ::before are counted, not read
		// section:has(> p.dateline) is read (#190), and wins over the
		// attribute by its specificity, as in CSS
		{"epub-sheet-selectors", []string{
			`"Monday.": colour #008000`,
			`"The body of a letter.": colour #000080`,
			`"A. B.": colour #008080`,
		}, `[{OEBPS/sheet.css 1 selector of a kind not read yet (a pseudo-class of a reader's act, :has() of more than one compound, :nth-child() of a selector, a pseudo-element, or no selector at all)}]`},
		// @supports for a property the form knows is read, so the text
		// shown again is shown
		{"epub-sheet-hiding", []string{
			`"Hidden, then shown again.": display block`,
			`"Off the page for the eye.": position absolute, at left -999em`,
			`"Invisible, keeping its space.": invisible`,
		}, "[]"},
		// a class with no rule changes nothing, as in CSS
		{"epub-sheet-web-serial", []string{
			`"A class with no rule.": `,
			`"A radio message in a voice.":  | "radio message": colour #0000ff`,
			`"Large and small.":  | "Large": size larger | "small": size smaller`,
		}, "[]"},
		{"epub-sheet-values", []string{
			`"named short long rgb rgba":  | "named": colour #800000 | "short": colour #aa00bb | "long": colour #a0b0c0 | "rgb": colour #0a141e | "rgba": colour #0a141e`,
			`"pt rem pc vh pct px":  | "pt": size 12pt | "rem": size 1.2rem | "pc": size 1pc | "vh": size 3vh | "pct": size 80% | "px": size 14px`,
		}, "[]"},
		// vendor forms are carried as written, not taken as the plain
		// property (crengine takes them as hyphens)
		{"epub-sheet-vendor", []string{
			`"Hyphens in three spellings.": -epub-hyphens: auto; -epub-writing-mode: horizontal-tb; -webkit-hyphens: auto; adobe-hyphenate: none`,
			`"A value in a vendor form.": white space -moz-pre-wrap`,
		}, "[]"},
		// @font-face, @page and @media aural are stepped over in silence
		{"epub-sheet-at-rules", []string{
			`"A running head.": display oeb-page-head`,
			`"Set to one side.": colour #0a0a0a, clear: both; float: right`,
			`"In a face the book does not hold.": face Missing Face, serif`,
		}, "[]"},
		{"epub-sheet-query-link", []string{
			`"Coloured by a stylesheet linked with a query.": colour #cc0000`,
		}, "[]"},
		{"epub-sheet-too-large", []string{
			`"Not coloured: its stylesheet is too large.": `,
		}, "[{OEBPS/sheet.css larger than 1 MiB}]"},
		// differs from CSS twice: the bad selector list is counted as
		// selectors of kinds not read yet rather than dropped as a parse
		// error, and the block left open is read, which CSS also does
		{"epub-sheet-unparseable", []string{
			`"After an unknown at-rule.": colour #111111`,
			`"A selector that is no selector.": `,
			`"After an unknown block.": colour #222222`,
			`"In a block left open.": colour #444444`,
		}, `[{OEBPS/sheet.css 2 selectors of kinds not read yet (a pseudo-class of a reader's act, :has() of more than one compound, :nth-child() of a selector, a pseudo-element, or no selector at all)}]`},
		{"epub-sheet-bom", []string{
			`"Coloured past a byte order mark.": colour #00bb00`,
		}, "[]"},
		{"epub-sheet-utf16", []string{
			`"Coloured by a stylesheet in UTF-16.": colour #0000bb`,
		}, "[]"},
		// @charset is passed over and the byte that is not UTF-8 dropped:
		// the face is "Caf", where a reader honouring @charset has "Café"
		{"epub-sheet-charset", []string{
			`"In a face named in Latin-1.": colour #b0b0b0, face Caf`,
		}, "[]"},
	} {
		t.Run(tt.kind, func(t *testing.T) {
			form, passed := sheetForm(t, tt.kind, len(tt.form))
			if !slices.Equal(form, tt.form) {
				t.Errorf("form:\n%s\nwant:\n%s", strings.Join(form, "\n"), strings.Join(tt.form, "\n"))
			}
			if passed != tt.passed {
				t.Errorf("passed over %s, want %s", passed, tt.passed)
			}
		})
	}
}

// The kinds whose point is in their bytes or their links, which the form
// above reads the same either way: a stylesheet without its byte order
// mark, in UTF-8, without its Latin-1 byte, under the bound, or linked
// without a query would give the same form. So this reads the files.
//
// Falsifier: a kind built without what makes it that kind: the BOM or
// UTF-16's mark dropped, the Latin-1 byte written as UTF-8, the stylesheet
// under 1 MiB, the link's query gone or the archive holding a file of the
// name with the query, epub:type or light-dark() not in the book.
func TestSheetKindsShape(t *testing.T) {
	sheet := func(kind string) []byte { return sheetFiles(t, kind)["OEBPS/sheet.css"] }
	for _, tt := range []struct {
		kind string
		ok   func() bool
	}{
		{"epub-sheet-bom", func() bool { return bytes.HasPrefix(sheet("epub-sheet-bom"), []byte{0xef, 0xbb, 0xbf}) }},
		{"epub-sheet-utf16", func() bool {
			s := sheet("epub-sheet-utf16")
			return bytes.HasPrefix(s, []byte{0xff, 0xfe}) && bytes.Contains(s, []byte{'c', 0, 'o', 0, 'l', 0})
		}},
		{"epub-sheet-charset", func() bool {
			s := sheet("epub-sheet-charset")
			return !utf8.Valid(s) && bytes.Contains(s, []byte("Caf\xe9")) && bytes.HasPrefix(s, []byte(`@charset "iso-8859-1";`))
		}},
		{"epub-sheet-too-large", func() bool { return len(sheet("epub-sheet-too-large")) > 1<<20 }},
		{"epub-sheet-query-link", func() bool {
			files := sheetFiles(t, "epub-sheet-query-link")
			_, withQuery := files["OEBPS/style.css?v=2"]
			return bytes.Contains(files["OEBPS/ch2.xhtml"], []byte(`href="style.css?v=2"`)) &&
				files["OEBPS/style.css"] != nil && !withQuery
		}},
		{"epub-sheet-selectors", func() bool {
			files := sheetFiles(t, "epub-sheet-selectors")
			return bytes.Contains(files["OEBPS/ch2.xhtml"], []byte(`epub:type="z3998:letter"`)) &&
				bytes.Contains(files["OEBPS/ch2.xhtml"], []byte(`xmlns:epub=`))
		}},
		{"epub-sheet-fallback", func() bool {
			return bytes.Contains(sheet("epub-sheet-fallback"), []byte("color: #222222; color: light-dark("))
		}},
	} {
		if !tt.ok() {
			t.Errorf("%s: built without what makes it its kind", tt.kind)
		}
	}
}
