package epub

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// The selectors that need what follows an element, on the book made for
// them (#190): what each rule chooses, by the line it lands on.
//
// Falsifiers, by line: :has(> h2) not read, or read as a descendant of
// any depth so that :has(> h3) matches too (the lead not bold, or
// italic); "~" not read (the later paragraph not in small capitals);
// :nth-last-child() counted from the first (the one before last not in
// capitals); :empty not read, or an element that holds an element taken
// as empty (the paragraph after the empty block indented);
// :has(+ p.sig) not read (the quotation not set in); :last-child counted
// among elements of the name alone, or the count ahead and as read
// disagreeing (the last paragraph not set right, or the last in its div
// set right); :only-child not read (not italic); :last-of-type matching a
// paragraph without the class.
func TestFormFollowing(t *testing.T) {
	lines, table := kindForm(t, "epub-following")
	for _, tt := range []struct {
		text string
		want func(fb2text.Style) bool
	}{
		{testsupport.FollowingLede, func(s fb2text.Style) bool { return s.Weight == 700 && s.Slant == "" }},
		{testsupport.FollowingLater, func(s fb2text.Style) bool { return s.SmallCaps == "small-caps" }},
		{testsupport.FollowingBeforeLast, func(s fb2text.Style) bool { return s.Transform == "uppercase" && s.Align == "" }},
		{testsupport.FollowingLastInDiv, func(s fb2text.Style) bool { return s.Transform == "" && s.Align == "" }},
		{testsupport.FollowingAfterEmpty, func(s fb2text.Style) bool { return s.Indent.String() == "0" }},
		{testsupport.FollowingQuote, func(s fb2text.Style) bool { return s.Margin[3].String() == "2em" }},
		{testsupport.FollowingSignature, func(s fb2text.Style) bool { return s.Indent.String() == "1em" && s.Lines == "" }},
		{testsupport.FollowingOnly, func(s fb2text.Style) bool { return s.Slant == "italic" }},
		{testsupport.FollowingLast, func(s fb2text.Style) bool { return s.Align == "right" && s.Lines == "" }},
	} {
		if s, _ := lineLook(t, lines, table, tt.text); !tt.want(s) {
			t.Errorf("%q: %s", tt.text, s.Describe())
		}
	}
	if len(table.PassedOver) != 0 {
		t.Errorf("passed over %v, want nothing", table.PassedOver)
	}
}

// Each pseudo-class and combinator that needs what follows, apart, with
// what it must not match.
//
// Falsifiers: :only-child true of a first child with a sibling after it;
// :last-of-type or :only-of-type counting every element rather than those
// of its name; :nth-last-of-type() counted from the first; :empty true of
// an element holding only a space (CSS counts text, white space too);
// :has() of a descendant stopping at the children; :has(~ x) only looking
// at the element right after; "~" looking at elements after rather than
// before, or past the parent.
func TestFormFollowingEach(t *testing.T) {
	css := `div.a > p:only-child { color: red; }
div.b > p:last-of-type { color: green; }
div.b > p:only-of-type { font-style: italic; }
div.b > p:nth-last-of-type(2) { text-transform: uppercase; }
span:empty + b { font-weight: bold; }
div.c:has(i) { text-align: center; }
div.d > p:has(~ p.z) { text-decoration: underline; }
div.e > h3 ~ p { font-variant: small-caps; }`
	looks := blockLooks(t, css, `<div class="a"><p>Only.</p></div><div class="a"><p>First of two.</p><p>Second of two.</p></div>
<div class="b"><p>B one.</p><p>B two.</p><span>s</span><p>B three.</p></div>
<div class="b"><h4>H</h4><p>Only p.</p></div>
<p><span> </span><b>Not empty before.</b></p>
<div class="c"><div><p>Deep <i>i</i>.</p></div></div>
<div class="d"><p>D one.</p><p>D two.</p><p class="z">D three.</p><p>D four.</p></div>
<div class="e"><p>E before.</p><h3>E</h3><p>E after.</p></div><p>E outside.</p>`)
	for text, want := range map[string]string{
		"Only.":             "colour #ff0000",
		"First of two.":     "",
		"Second of two.":    "",
		"B one.":            "",
		"B two.":            "capitals",
		"B three.":          "colour #008000",
		"Only p.":           "italic, colour #008000",
		"Not empty before.": "",
		"Deep i.":           "centre",
		"D one.":            "underline",
		"D two.":            "underline",
		"D three.":          "",
		"D four.":           "",
		"E before.":         "",
		"E after.":          "small capitals",
		"E outside.":        "",
	} {
		if got := lookOf(t, looks, text).Describe(); !strings.Contains(got, want) || want == "" && got != "" {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
	// a span that holds nothing is empty: the <b> after it is a stretch
	// of its own
	lines, table := styledForm(t, styledBook(t, `span:empty + b { font-variant: small-caps; }`, `<p><span></span><b>Empty</b> before.</p>`))
	_, ll := lineLook(t, lines, table, "Empty before.")
	if len(ll.Styles) != 1 || table.Table[ll.Styles[0].Style].SmallCaps != "small-caps" {
		t.Errorf("an element after an empty span: %v", ll.Styles)
	}
}

// documents returns the HTML documents of an EPUB file.
func documents(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil
	}
	out := map[string][]byte{}
	for _, f := range zr.File {
		if !strings.HasSuffix(f.Name, "html") {
			continue
		}
		r, err := f.Open()
		if err != nil {
			continue
		}
		b, err := io.ReadAll(r)
		r.Close()
		if err == nil {
			out[f.Name] = b
		}
	}
	return out
}

// lostShape tells whether the form of a document, read with a stylesheet
// that needs what follows every element, says the count ahead and the
// reading disagreed.
func lostShape(doc []byte) (bool, []fb2text.PassedOver) {
	doc = append([]byte(`<style>*:last-child { color: red; }</style>`), doc...)
	table := fb2text.NewStyles()
	form := &formBook{table: table, sheets: func(string, string) []*cssSheet { return nil }, doc: "doc"}
	convertDocumentForm(doc, true, &boxFinder{}, form)
	return strings.Contains(fmt.Sprint(table.PassedOver), "not known"), table.PassedOver
}

// withoutMiddle returns a document larger than any that is read
// (maxDocumentSize) without the middle of its text, and every other as it
// is. The converter is never given a document of that size, and going
// through 32 MiB of one letter, in one paragraph, took 60 to 173 s in CI
// (#302). What is left out holds no tag: the test fails if it does.
func withoutMiddle(t *testing.T, name string, doc []byte) []byte {
	t.Helper()
	const kept = 64 << 10
	if int64(len(doc)) <= maxDocumentSize {
		return doc
	}
	head, middle, tail := doc[:kept], doc[kept:len(doc)-kept], doc[len(doc)-kept:]
	if bytes.ContainsAny(middle, "<>&") {
		t.Fatalf("%s: more than text in the middle of the document", name)
	}
	return slices.Concat(head, tail)
}

// The count of a document's elements ahead (scanShape) and the converter
// open and close the same elements, in every document of every EPUB test
// book and in documents made to differ: tags not closed, a <p> a block
// closes, content skipped and hidden, a head not closed, end tags with no
// start.
//
// Falsifier: the count leaving out one of the converter's rules (a
// paragraph a block closes, a <br> or <hr> that is never opened, content
// skipped): the two disagree, and the form says what follows is not known.
func TestShapeAgrees(t *testing.T) {
	docs := map[string][]byte{
		"made": []byte(`<html><head><title>x</title><link rel="x"/><body><p>one<div>two<p>three</div></b></p>` +
			`<p hidden>gone<i>x</i></p><br><hr/><svg><image/><g><p>in svg</p></g></svg><span/><em>e<p>f</em>` +
			`<table><tr><td>a<td>b</table><ul><li>1<li>2</ul><script>if (a<b) {}</script><pre>p</pre></body></html>`),
	}
	for _, k := range testsupport.Kinds {
		if _, skip := testsupport.NotRead[k.Name]; skip || k.Format != testsupport.EPUBFormat {
			continue
		}
		for name, doc := range documents(t, testsupport.BuildKind(t, k.Name).Data) {
			docs[k.Name+"/"+name] = withoutMiddle(t, k.Name+"/"+name, doc)
		}
	}
	for name, doc := range docs {
		if lost, passed := lostShape(doc); lost {
			t.Errorf("%s: %v", name, passed)
		}
	}
}

// FuzzShapeAgrees is TestShapeAgrees for any document.
func FuzzShapeAgrees(f *testing.F) {
	f.Add(`<p>a<div>b</p></div><hr><br/><p hidden>c</p>`)
	f.Add(`<head><body><svg><p>x</p></svg><p/><title/>y`)
	f.Fuzz(func(t *testing.T, doc string) {
		if lost, passed := lostShape([]byte(doc)); lost {
			t.Fatalf("%v", passed)
		}
	})
}

// The memo of looks keys an element by what follows it where the
// selectors read it: paragraphs of one chain, one last and one not, one
// holding an <i> and one not, one empty and one not, get the looks of
// their own. Each kind is in a document of its own, as "+" after a
// pseudo-class keeps no look in the memo.
//
// Falsifier: the key leaving out whether the element is last, empty, or
// has what :has() asks, so the second takes the first one's look.
func TestFormFollowingMemo(t *testing.T) {
	for _, tt := range []struct {
		css, body string
		want      map[string]string
	}{
		{`p:last-child { color: red; }`, `<div><p>Not last.</p><p>Last.</p></div><div><p>Again not last.</p><p>Again last.</p></div>`,
			map[string]string{"Not last.": "", "Last.": "colour #ff0000", "Again not last.": "", "Again last.": "colour #ff0000"}},
		{`p:has(i) { font-weight: bold; }`, `<div><p>Has <i>i</i>.</p><p>Has none.</p><p>Has <i>i</i> again.</p></div>`,
			map[string]string{"Has i.": "bold", "Has none.": "", "Has i again.": "bold"}},
		{`div:empty { color: red; } div div p { font-style: italic; }`, `<div><div></div><div><p>In a full one.</p></div></div>`,
			map[string]string{"In a full one.": "italic"}},
	} {
		looks := blockLooks(t, tt.css, tt.body)
		for text, want := range tt.want {
			if got := lookOf(t, looks, text).Describe(); got != want {
				t.Errorf("%s: %q: %q, want %q", tt.css, text, got, want)
			}
		}
	}
}

// A count ahead that would be made more often than maxShapeScans - each
// <style> naming an attribute the last count did not keep - stops, and
// the form says what follows is not known there; a hidden block that a
// rule needing what follows could show is shown then.
//
// Falsifier: counting again without bound (each count is a pass over the
// document), or the rule then matching nothing in silence.
func TestShapeScansBound(t *testing.T) {
	var body strings.Builder
	for i := range maxShapeScans + 2 {
		fmt.Fprintf(&body, `<style>[data-a%d] { color: red; } p:last-child { display: block; }</style><p data-a%d="x">P%d.</p>`, i, i, i)
	}
	body.WriteString(`<p class="h">Hidden, unless a last child shows it.</p><p>Last.</p>`)
	lines, table := styledForm(t, styledBook(t, `.h { display: none; }`, body.String()))
	if !strings.Contains(fmt.Sprint(table.PassedOver), "more than 4 times") {
		t.Errorf("passed over %v, want the bound of the count", table.PassedOver)
	}
	if s, _ := lineLook(t, lines, table, "Hidden, unless a last child shows it."); !s.Hidden() || !s.Unsure {
		t.Errorf("hidden %v unsure %v, want both", s.Hidden(), s.Unsure)
	}
}

// A book whose :has() selectors are made to cost - many of them, over
// many elements - stops at the bound of the work and says so. The bound
// is lowered as in TestFormSelectorsCraftedCost.
//
// Falsifier: :has() answered without counting each element tried (the
// test then runs for minutes, and nothing is said).
func TestFormHasCraftedCost(t *testing.T) {
	old := maxFormWork
	maxFormWork = 1 << 20
	defer func() { maxFormWork = old }()

	// the rules are tried at the one <div>; each :has() is asked of every
	// element
	var css, body strings.Builder
	for i := range 500 {
		fmt.Fprintf(&css, "div:has(p.x%d) { color: red; }\n", i)
	}
	body.WriteString("<div>")
	for range 20000 {
		body.WriteString(`<p class="y">Words.</p>`)
	}
	body.WriteString("</div>")
	start := time.Now()
	_, table := styledForm(t, styledBook(t, css.String(), body.String()))
	t.Logf("crafted %v at a bound of %d", time.Since(start), maxFormWork)
	if !strings.Contains(fmt.Sprint(table.PassedOver), "reached its bound") {
		t.Errorf("the bound of the work is not said: %v", table.PassedOver)
	}
}
