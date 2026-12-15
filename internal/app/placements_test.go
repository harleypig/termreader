package app

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	cf "github.com/harleypig/termreader/internal/config"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// The layout of a book's styles (#190, step 3): place.go.

// layoutKinds are the test books whose styles place a paragraph, and so
// are laid out otherwise with the layout part of readerBookStyles on.
var layoutKinds = map[string]bool{
	"epub-style-example": true, "epub-style-cascade": true,
	"epub-layout-align": true, "epub-layout-sides": true, "epub-layout-indent": true,
	"epub-layout-space": true, "epub-layout-crafted": true,
	"epub-layout-rule": true, "epub-layout-kept": true, "epub-layout-break": true, "epub-layout-mixed": true,
	// laid out by the selectors of step 5: a letter set in, its dateline
	// and valediction set right, paragraphs not indented by their place
	"epub-se-selectors": true,
	// by the selectors that need what follows: a paragraph set right, one
	// not indented, a quotation set in (#190)
	"epub-following": true,
	// its paragraphs' indent; its scenes are sceneKinds'
	"epub-scenes": true,
}

// sceneKinds are the test books whose styles draw a scene (scenes.go), and
// so have rows that hold no text of the book, or an <hr>'s line, with the
// layout part on.
var sceneKinds = map[string]bool{
	"epub-scenes": true,
}

// hiddenKinds are the test books whose styles leave a block out for
// certain, and so show fewer lines with the hidden part on.
var hiddenKinds = map[string]bool{
	"epub-style-example": true, "epub-hidden": true, "epub-hidden-crafted": false,
	// its visibility: hidden block and the one off the page; the display:
	// none that a read @supports undoes stays shown
	"epub-sheet-hiding": true,
	// its title page, off the page by an attribute selector, and shown
	// again by @supports where an old reader's rule hid it
	"epub-se-selectors": true,
}

// lineTexts returns, for each line of the book, the characters of it the
// rows show, spaces, the rules of fbutils.Placement and the line of an
// <hr> (fbutils.Scenes.Here) left out, in the
// order shown, and fails where they are not the line's own: a row that
// drops, repeats or moves text. A line hidden shows nothing.
func lineTexts(t *testing.T, what string, parsed []fbutils.Line, rows []fbutils.Row, hidden []bool) []string {
	t.Helper()
	out := make([]strings.Builder, len(parsed))
	for _, r := range rows {
		if !r.Frame.IsRule() {
			out[r.Line].WriteString(strings.NewReplacer(" ", "", fbutils.RuleChar, "", fbutils.RuleAcross, "").Replace(withoutDrawn(r)))
		}
	}
	texts := make([]string, len(parsed))
	for i := range out {
		texts[i] = out[i].String()
		if i < len(hidden) && hidden[i] {
			if texts[i] != "" {
				t.Fatalf("%s: hidden line %d shows %q", what, i, texts[i])
			}
			texts[i] = strings.ReplaceAll(parsed[i].Text, " ", "")
			continue
		}
		if want := strings.ReplaceAll(parsed[i].Text, " ", ""); texts[i] != want {
			t.Fatalf("%s: line %d shows %q, want %q", what, i, texts[i], want)
		}
	}
	return texts
}

// withoutDrawn returns the text of a row without what is drawn on it for
// the book (fbutils.Drawn): a list's marker, the bar between two cells,
// quotation marks (#190).
func withoutDrawn(r fbutils.Row) string {
	chars := []rune(r.Text)
	keep := make([]bool, len(chars))
	for i := range keep {
		keep[i] = true
	}
	for _, m := range r.Marks {
		if m.Kind == fbutils.Drawn {
			for k := max(m.Start, 0); k < min(m.End, len(chars)); k++ {
				keep[k] = false
			}
		}
	}
	var out strings.Builder
	for i, c := range chars {
		if keep[i] {
			out.WriteRune(c)
		}
	}
	return out.String()
}

// checkPlacesFound fails where a character of a line is not found by RowOf
// in a row of that line that begins at or before it; one of a hidden line,
// in a row of a line before it.
func checkPlacesFound(t *testing.T, what string, parsed []fbutils.Line, rows []fbutils.Row, hidden []bool) {
	t.Helper()
	for i, l := range parsed {
		for c, r := range []rune(l.Text) {
			if r == ' ' {
				continue
			}
			k := fbutils.RowOf(rows, i, c)
			if i < len(hidden) && hidden[i] {
				if rows[k].Line >= i && k > 0 {
					t.Fatalf("%s: character %d of hidden line %d is found at row %d %+v", what, c, i, k, rows[k])
				}
				continue
			}
			if row := rows[k]; row.Line != i || row.Offset > c || row.Frame.IsRule() {
				t.Fatalf("%s: character %d of line %d is found at row %d %+v", what, c, i, k, row)
			}
		}
	}
}

// The pins of step 3, over every test book that reads, at a dozen widths
// from the least to 200 for the layout kinds and at two for the rest,
// justified and not:
//
//   - with readerBookStyles on, a book whose styles place no paragraph
//     (every FB2 book, every EPUB book but the layout kinds) has exactly
//     the rows it has with the layout part off;
//   - a layout kind is laid out otherwise, and a scene kind draws its
//     scenes in rows that hold no text of the book;
//   - on or off, every line shows the same text in its rows, and every
//     place of the book (a saved place, a search hit, a contents entry:
//     each a line and a character) is found by RowOf in a row of its line
//     that begins at or before it, so a place opens at the same text.
//
// Falsifier: placements or scenes made for a book whose styles say nothing
// of layout, a layout kind that changes nothing, a placed row that drops
// or moves text, or a scene row RowOf finds (lineTexts and
// checkPlacesFound read a row of a scene as a row of text).
func TestLayoutPins(t *testing.T) {
	var on, off cf.Config
	if err := off.SetOption("readerBookStyles = boxes looks"); err != nil {
		t.Fatal(err)
	}
	for _, kind := range testsupport.Kinds {
		if kind.Outcome == testsupport.Refused {
			continue
		}
		built := testsupport.BuildKind(t, kind.Name)
		book, err := ReadBookLooks(testsupport.TempFile(t, built.Name, built.Data), true)
		if err != nil {
			t.Fatalf("%s: %v", kind.Name, err)
		}
		if layoutKinds[kind.Name] == (book.placed == nil) {
			t.Errorf("%s: placements %v, want %v", kind.Name, book.placed != nil, layoutKinds[kind.Name])
		}
		if hiddenKinds[kind.Name] == (book.hidden == nil) {
			t.Errorf("%s: hidden lines %v, want %v", kind.Name, book.hidden != nil, hiddenKinds[kind.Name])
		}
		if sceneKinds[kind.Name] == (book.scenes == nil) {
			t.Errorf("%s: scenes %v, want %v", kind.Name, book.scenes != nil, sceneKinds[kind.Name])
		}
		changed := layoutKinds[kind.Name] || hiddenKinds[kind.Name] || sceneKinds[kind.Name]
		// every width from the least to 200 is the formatter's test
		// (TestPlacedRowsKeepText); here a spread of them
		widths := []int{fbutils.MinWidth, 60}
		if changed {
			widths = []int{fbutils.MinWidth, 21, 25, 27, 33, 40, 47, 60, 80, 121, 160, 200}
		}
		for _, width := range widths {
			for _, justify := range []bool{false, true} {
				on.Justify, off.Justify = justify, justify
				what := fmt.Sprintf("%s at %d, justify %v", kind.Name, width, justify)
				rowsOn, _ := shownBook(t, on, book, width)
				rowsOff, _ := shownBook(t, off, book, width)
				if !changed && !reflect.DeepEqual(rowsOn, rowsOff) {
					t.Fatalf("%s: the rows differ with the layout and hidden parts on", what)
				}
				if changed && width == 60 && reflect.DeepEqual(rowsOn, rowsOff) {
					t.Errorf("%s: its styles change no row", what)
				}
				if a, b := lineTexts(t, what+" on", book.parsed, rowsOn, book.hidden), lineTexts(t, what+" off", book.parsed, rowsOff, nil); !reflect.DeepEqual(a, b) {
					t.Fatalf("%s: the lines show other text on and off", what)
				}
				checkPlacesFound(t, what+" on", book.parsed, rowsOn, book.hidden)
				checkPlacesFound(t, what+" off", book.parsed, rowsOff, nil)
			}
		}
	}
}

// What a look of the form is laid out as, property by property: the
// lengths of the package notes of place.go.
//
// Falsifier: a unit turned into another number of cells or rows, a
// percentage of indent taken, left or justify taken for anything but the
// reader's own, or space not bounded.
func TestPlacementOf(t *testing.T) {
	l := func(n float64, unit string) fbutils.Length { return fbutils.Length{Num: n, Unit: unit, Said: true} }
	none := fbutils.Length{}
	for _, c := range []struct {
		name        string
		style       fbutils.Style
		p           fbutils.Placement
		left, right [2]int
	}{
		{"nothing", fbutils.Style{}, fbutils.Placement{}, [2]int{}, [2]int{}},
		{"centre", fbutils.Style{Align: "center"}, fbutils.Placement{Align: fbutils.AlignCenter}, [2]int{}, [2]int{}},
		{"right", fbutils.Style{Align: "right"}, fbutils.Placement{Align: fbutils.AlignRight}, [2]int{}, [2]int{}},
		{"end", fbutils.Style{Align: "end"}, fbutils.Placement{Align: fbutils.AlignRight}, [2]int{}, [2]int{}},
		{"left", fbutils.Style{Align: "left"}, fbutils.Placement{}, [2]int{}, [2]int{}},
		{"justify", fbutils.Style{Align: "justify"}, fbutils.Placement{}, [2]int{}, [2]int{}},
		{"indent 1em", fbutils.Style{Indent: l(1, "em")}, fbutils.Placement{Indent: true, First: 2}, [2]int{}, [2]int{}},
		{"indent 0", fbutils.Style{Indent: l(0, "")}, fbutils.Placement{Indent: true}, [2]int{}, [2]int{}},
		{"indent -1.5em", fbutils.Style{Indent: l(-1.5, "em")}, fbutils.Placement{Indent: true, First: -3}, [2]int{}, [2]int{}},
		{"indent 5%", fbutils.Style{Indent: l(5, "%")}, fbutils.Placement{}, [2]int{}, [2]int{}},
		{"indent a billion em", fbutils.Style{Indent: l(1e9, "em")}, fbutils.Placement{Indent: true, First: 32767}, [2]int{}, [2]int{}},
		{"sides in units", fbutils.Style{Margin: [4]fbutils.Length{none, l(24, "pt"), none, l(16, "px")}, Padding: [4]fbutils.Length{none, none, none, l(1, "em")}},
			fbutils.Placement{}, [2]int{4, 0}, [2]int{4, 0}},
		{"sides in percent", fbutils.Style{Margin: [4]fbutils.Length{none, l(10, "%"), none, l(5, "%")}}, fbutils.Placement{}, [2]int{0, 5}, [2]int{0, 10}},
		{"a negative margin takes the padding away", fbutils.Style{Margin: [4]fbutils.Length{none, none, none, l(-3, "em")}, Padding: [4]fbutils.Length{none, none, none, l(1, "em")}},
			fbutils.Placement{}, [2]int{}, [2]int{}},
		{"space", fbutils.Style{Margin: [4]fbutils.Length{l(1, "em"), none, l(24, "px"), none}, Padding: [4]fbutils.Length{l(0.4, "em"), none, none, none}},
			fbutils.Placement{Above: 1, Below: 2}, [2]int{}, [2]int{}},
		{"space bounded", fbutils.Style{Margin: [4]fbutils.Length{l(1e9, "em"), none, l(2, "em"), none}, Padding: [4]fbutils.Length{none, none, l(2, "em"), none}},
			fbutils.Placement{Above: 3, Below: 3}, [2]int{}, [2]int{}},
		{"space in percent or a keyword", fbutils.Style{Margin: [4]fbutils.Length{l(10, "%"), none, {Unit: "auto", Said: true}, none}}, fbutils.Placement{}, [2]int{}, [2]int{}},
	} {
		p, left, right := placementOf(c.style)
		if !reflect.DeepEqual(p, c.p) || [2]int{left.cells, left.percent} != c.left || [2]int{right.cells, right.percent} != c.right {
			t.Errorf("%s: %+v, left %+v, right %+v; want %+v, %v, %v", c.name, p, left, right, c.p, c.left, c.right)
		}
	}
}

// Space that every placed paragraph has at a side is the page's and is
// taken off; space one paragraph has more of stays. A line of a document
// that says nothing of its styles (Tags) is not counted.
//
// Falsifier: the page's space left on every paragraph, or taken off by
// another measure than the least.
func TestPlacementsTakeOffThePage(t *testing.T) {
	l := func(n float64, unit string) fbutils.Length { return fbutils.Length{Num: n, Unit: unit, Said: true} }
	body := fbutils.Style{Margin: [4]fbutils.Length{{}, l(5, "%"), {}, l(5, "%")}}
	quote := body
	quote.Padding[3] = l(2, "em")
	form := &fbutils.Styles{Table: []fbutils.Style{{}, body, quote}, Lines: []fbutils.LineLook{
		{Style: 1}, {Style: 2}, {Style: 1}, {Tags: true},
	}}
	parsed := []fbutils.Line{{Text: "a"}, {Text: "b"}, {Text: "c"}, {Text: "d"}}
	got := placements(parsed, form)
	want := []fbutils.Placement{{}, {Left: 4}, {}, {}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("placements %+v, want %+v", got, want)
	}
	// the body alone is the page: nothing is placed
	form.Lines[1].Style = 1
	if got := placements(parsed, form); got != nil {
		t.Errorf("placements %+v for a book of the page's space alone, want none", got)
	}
}

// A styled book whose styles say nothing of layout costs with the layout
// part on what it costs with it off: the same rows, no placements kept, and
// the bytes allocated to read and format it within 1%.
//
// Falsifier: placements kept for a book whose every placement is zero, or
// a placement worked out and kept for each line rather than each look.
func TestLayoutUnusedCostsNothing(t *testing.T) {
	var body strings.Builder
	for i := range 20000 {
		fmt.Fprintf(&body, "<p class=\"p\">Paragraph %d, with <span class=\"u\">a word</span> and <i>another</i>.</p>\n", i)
	}
	const css = `.u { text-decoration: underline } .p { font-weight: normal }`
	doc := testsupport.Stylesheet(testsupport.XHTML("", body.String()), "style.css")
	opf := testsupport.PackageOf(testsupport.OPFMetadata(testsupport.SampleBook(t, testsupport.Latin)), "ch1.xhtml")
	data := testsupport.OEBPS(t, opf, testsupport.Text("ch1.xhtml", doc), testsupport.Text("style.css", css))
	path := testsupport.TempFile(t, "looks.epub", data)

	var on, off cf.Config
	if err := off.SetOption("readerBookStyles = boxes looks"); err != nil {
		t.Fatal(err)
	}
	offBytes, _, offRows := openAllocs(t, path, true, off, 78)
	onBytes, book, onRows := openAllocs(t, path, true, on, 78)
	if book.placed != nil {
		t.Errorf("placements kept for %d lines, want none", len(book.placed))
	}
	if !reflect.DeepEqual(onRows, offRows) {
		t.Error("the rows differ with the layout part on")
	}
	if limit := offBytes + offBytes/100; onBytes > limit {
		t.Errorf("allocated %d bytes with the layout part on, %d off: more than 1%% more", onBytes, offBytes)
	}
}

// Turning the layout part on and off on an open book lays it out again,
// reading the form where the book was opened with both parts off.
//
// Falsifier: Configure not formatting again when only the layout part
// changes, or the form not read when the part is turned on.
func TestLayoutSettingChanged(t *testing.T) {
	built := testsupport.BuildKind(t, "epub-layout-align")
	path := testsupport.TempFile(t, built.Name, built.Data)
	_, confDir := newTestSession(t)
	s := sessionIn(t, confDir, false)
	conf := s.conf
	if err := conf.SetOption("readerBookStyles = off"); err != nil {
		t.Fatal(err)
	}
	s.conf = conf
	book, err := ReadBookLooks(s.ChooseBook(path), s.ReadsForm())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Start(book, 60, 20); err != nil {
		t.Fatal(err)
	}
	centred := func() bool {
		for _, r := range s.lines {
			if strings.HasPrefix(r.Text, "   ") && strings.TrimSpace(r.Text) == "Centred line." {
				return true
			}
		}
		return false
	}
	if centred() {
		t.Fatal("centred with the parts off")
	}
	for _, c := range []struct {
		value   string
		centred bool
	}{{"layout", true}, {"looks", false}, {"on", true}} {
		if err := conf.SetOption("readerBookStyles = " + c.value); err != nil {
			t.Fatal(err)
		}
		s.Configure(&conf, 60)
		if centred() != c.centred {
			t.Errorf("readerBookStyles = %s: centred %v, want %v", c.value, centred(), c.centred)
		}
	}
}
