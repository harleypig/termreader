package app

import (
	"bytes"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	cf "github.com/harleypig/termreader/internal/config"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// voicesPlain is readerStyles with every spare look plain: a book's
// voices drawn as nothing.
const voicesPlain = "voice1:plain voice2:plain voice3:plain"

// voiceKinds are the test books that set text apart by a colour, a
// background or a face, or by a named FB2 style, and so are drawn with a
// spare look; every other book draws as it does with the spare looks
// plain.
var voiceKinds = map[string]bool{
	"fb2-styles":             true,
	"epub-style-example":     true,
	"epub-style-cascade":     true,
	"epub-sheet-at-rules":    true,
	"epub-sheet-bom":         true,
	"epub-sheet-charset":     true,
	"epub-sheet-fallback":    true,
	"epub-sheet-query-link":  true,
	"epub-sheet-selectors":   true,
	"epub-sheet-unparseable": true,
	"epub-sheet-utf16":       true,
	"epub-sheet-values":      true,
	"epub-sheet-web-serial":  true,
	"epub-voices":            true,
	"epub-voices-crafted":    true,
	"fb2-voices":             true,
}

// voicedSession is styledSession with the book read as the reader reads it
// at the start: with the form of its styles where the settings ask for it.
func voicedSession(t *testing.T, kind string, width int, settings string) *Session {
	t.Helper()
	built := testsupport.BuildKind(t, kind)
	path := testsupport.TempFile(t, built.Name, built.Data)
	_, confDir := newTestSession(t)
	writeSettings(t, confDir, "readerPages = one\n"+settings)
	s := sessionIn(t, confDir, false)
	book, err := ReadBookLooks(s.ChooseBook(path), s.ReadsForm())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Start(book, width, 20); err != nil {
		t.Fatal(err)
	}
	return s
}

// cellLooks returns the look of each character of each row as stretches
// give it, with no colour: what a row looks like but for the spare looks,
// which are colours alone by default.
func cellLooks(rows []fbutils.Row, styles [][]Styled) [][]cf.Look {
	out := make([][]cf.Look, len(rows))
	for i, r := range rows {
		out[i] = make([]cf.Look, len([]rune(r.Text)))
		for _, st := range styles[i] {
			for k := st.Start; k < st.End && k < len(out[i]); k++ {
				look := st.Look
				look.Colour = cf.ColourDefault
				out[i][k] = look
			}
		}
	}
	return out
}

// The pins of step 4, over every test book that reads, at two widths: a
// book in voiceKinds is drawn with a spare look somewhere, every other book
// exactly as with the spare looks plain; and in every book the spare looks
// change nothing but colours, in the colours of the spare looks alone, and
// leave the rows as they are.
//
// Falsifier: a voice found in a book that sets nothing apart by a colour or
// a face (the ordinary text taken for a voice, a fixed-width face or a
// size taken for one), a spare look that changes an attribute or a row, or
// a book in voiceKinds that draws no voice.
func TestVoicesPins(t *testing.T) {
	var voiced, plain cf.Config
	for _, c := range []*cf.Config{&voiced, &plain} {
		if err := c.SetOption("readerBookStyles = boxes looks"); err != nil {
			t.Fatal(err)
		}
	}
	if err := plain.SetOption("readerStyles = " + voicesPlain); err != nil {
		t.Fatal(err)
	}
	spare := map[cf.ColourName]bool{}
	for _, k := range []cf.StyleKind{cf.StyleVoice1, cf.StyleVoice2, cf.StyleVoice3} {
		spare[cf.DefaultLook(k).Colour] = true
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
		for _, width := range []int{fbutils.MinWidth, 60} {
			rowsOn, stylesOn := shownBook(t, voiced, book, width)
			rowsOff, stylesOff := shownBook(t, plain, book, width)
			if !reflect.DeepEqual(rowsOn, rowsOff) {
				t.Fatalf("%s at %d: the spare looks change the rows", kind.Name, width)
			}
			if !reflect.DeepEqual(cellLooks(rowsOn, stylesOn), cellLooks(rowsOff, stylesOff)) {
				t.Errorf("%s at %d: the spare looks change more than a colour", kind.Name, width)
			}
			coloured := false
			for _, row := range stylesOn {
				for _, st := range row {
					if st.Look.Colour != cf.ColourDefault {
						coloured = true
						if !spare[st.Look.Colour] {
							t.Errorf("%s at %d: a colour that is no spare look's: %v", kind.Name, width, st.Look)
						}
					}
				}
			}
			if coloured != voiceKinds[kind.Name] {
				t.Errorf("%s at %d: drawn with a spare look %v, want %v", kind.Name, width, coloured, voiceKinds[kind.Name])
			}
		}
	}
}

// The voices of a form, case by case. Falsifier: a voice numbered out of
// the order it first comes in, the ordinary text or a title counted as a
// voice, a fixed face, a size or a keyword taken for one, two classes with
// one colour told apart, or the sharing of the last look unsaid.
func TestFormVoices(t *testing.T) {
	para := func(text string) fbutils.Line { return fbutils.Line{Kind: fbutils.Paragraph, Text: text} }
	span := func(start, end, style int) fbutils.StyleSpan {
		return fbutils.StyleSpan{Span: fbutils.Span{Start: start, End: end}, Style: style}
	}
	table := []fbutils.Style{
		{},
		{Color: "#000000"},                  // 1: the colour of every paragraph
		{Color: "#33aa77"},                  // 2
		{Color: "#33AA77", Slant: "italic"}, // 3: the voice of 2, italic
		{Face: "Georgia, serif"},            // 4
		{Face: "Courier New, monospace"},    // 5: fixed, no voice
		{Size: fbutils.Length{Num: 2, Unit: "em", Said: true}}, // 6: no voice
		{Color: "inherit", Background: "transparent"},          // 7: no voice
		{Background: "yellow"},                                 // 8
		{Color: "red"},                                         // 9
		{Color: "blue"},                                        // 10: a title's alone
	}
	parsed := []fbutils.Line{
		{Kind: fbutils.Title, Text: "Title"},
		para("Ordinary text, and a radio voice."),
		para("A Georgia line."),
		para("Code, big, kept."),
		para("A highlight, red."),
		para("Plain again, and long enough to be the most of the book's text."),
		para("Italic radio."),
	}
	form := &fbutils.Styles{Table: table, Lines: []fbutils.LineLook{
		{Style: 10},
		{Style: 1, Styles: []fbutils.StyleSpan{span(22, 33, 2)}},
		{Style: 4},
		{Style: 1, Styles: []fbutils.StyleSpan{span(0, 4, 5), span(6, 9, 6), span(11, 15, 7)}},
		{Style: 1, Styles: []fbutils.StyleSpan{span(2, 11, 8), span(13, 16, 9)}},
		{Style: 1},
		{Style: 1, Styles: []fbutils.StyleSpan{span(0, 6, 3)}},
	}}
	v := formVoices(parsed, form)
	if want := []string{"colour #33aa77", "face georgia", "background yellow", "colour red"}; !reflect.DeepEqual(v.what, want) {
		t.Errorf("voices %q, want %q", v.what, want)
	}
	if want := []int{0, 0, 1, 1, 2, 0, 0, 0, 3, 4, 0}; !reflect.DeepEqual(v.looks, want) {
		t.Errorf("voice of each look %v, want %v", v.looks, want)
	}
	if want := "4 voices and 3 spare looks: voice3 is shared by the last 2"; v.note() != want {
		t.Errorf("note %q, want %q", v.note(), want)
	}
	looks := formLooks(form, v)
	if looks[3].kinds != styleSet(0).with(cf.StyleItalic).with(cf.StyleVoice1) || looks[9].kinds != styleSet(0).with(cf.StyleVoice3) {
		t.Errorf("italic radio shown as %v, the fourth voice as %v", looks[3].kinds, looks[9].kinds)
	}

	// a book with no colour of its own: a colour on a few words is a voice
	// and the rest is ordinary; a book whose one colour is on most of its
	// text has no voice
	few := formVoices([]fbutils.Line{para("Some words, and a voice.")},
		&fbutils.Styles{Table: table, Lines: []fbutils.LineLook{{Styles: []fbutils.StyleSpan{span(18, 23, 2)}}}})
	most := formVoices([]fbutils.Line{para("Some words, and a voice.")},
		&fbutils.Styles{Table: table, Lines: []fbutils.LineLook{{Style: 2, Styles: []fbutils.StyleSpan{span(18, 23, 0)}}}})
	if !reflect.DeepEqual(few.what, []string{"colour #33aa77"}) || most.what != nil || most.looks != nil {
		t.Errorf("a few words: %q; most of the text: %q, %v", few.what, most.what, most.looks)
	}

	// a line with the looks of its tags is ordinary text, so the colour of
	// every styled paragraph is still a voice where it is the lesser part
	tags := formVoices([]fbutils.Line{para("A long line of a document that says nothing of styles."), para("Coloured.")},
		&fbutils.Styles{Table: table, Lines: []fbutils.LineLook{{Tags: true}, {Style: 9}}})
	if !reflect.DeepEqual(tags.what, []string{"colour red"}) {
		t.Errorf("beside a document without styles: %q", tags.what)
	}
}

// FB2's named styles are voices in the order they first come in its
// paragraphs. Falsifier: a name counted twice, a title's style counted, or
// another kind of mark taken for a voice.
func TestNamedVoices(t *testing.T) {
	styled := func(name string) fbutils.Mark {
		return fbutils.Mark{Kind: fbutils.Styled, Name: name, Span: fbutils.Span{End: 1}}
	}
	v := namedVoices([]fbutils.Line{
		{Kind: fbutils.Title, Text: "T", Marks: []fbutils.Mark{styled("title")}},
		{Kind: fbutils.Paragraph, Text: "p", Marks: []fbutils.Mark{styled("radio"), {Kind: fbutils.Italic, Span: fbutils.Span{End: 1}}, styled("mind")}},
		{Kind: fbutils.Paragraph, Text: "q", Marks: []fbutils.Mark{styled("mind"), styled("radio"), styled("")}},
	})
	if !reflect.DeepEqual(v.names, map[string]int{"radio": 1, "mind": 2}) || v.note() != "" {
		t.Errorf("names %v, note %q", v.names, v.note())
	}
}

// The voices test books, in a reader: five voices of a colour, a face and
// a background in an EPUB book, five named styles in an FB2 book, each
// drawn in the spare look of its order, the fourth and fifth in the third;
// the same look for the same voice on every row; with the looks part off,
// or readerStyles off, none. -show-passed-over says the last look is
// shared.
//
// Falsifier: the voices numbered otherwise, a voice drawn in two looks, the
// spare looks drawn with the looks part off, or the sharing unsaid.
func TestVoicesInTheReader(t *testing.T) {
	want := []string{"cyan", "magenta", "green", "green", "green"}
	for _, kind := range []string{"epub-voices", "fb2-voices"} {
		s := voicedSession(t, kind, 150, "")
		for i, text := range testsupport.VoicesSaid {
			got := lineStyles(s, text)
			if len(got) != 1 || !strings.HasSuffix(got[0], "|"+want[i]) {
				t.Errorf("%s: voice %d %q drawn as %q, want %s", kind, i+1, text, got, want[i])
			}
		}
		if got := lineStyles(s, testsupport.VoicesAgain); !reflect.DeepEqual(got, []string{testsupport.VoicesAgainSaid + "|cyan"}) {
			t.Errorf("%s: the first voice again drawn as %q", kind, got)
		}

		s.tellPassedOver = true
		if got := s.passedOverNotice(); !strings.Contains(got, "voices: 5 voices and 3 spare looks: voice3 is shared by the last 3") {
			t.Errorf("%s: the notice %q", kind, got)
		}

		for _, settings := range []string{"readerBookStyles = boxes layout hidden\n", "readerStyles = off\n"} {
			off := voicedSession(t, kind, 150, settings)
			off.tellPassedOver = true
			if got := off.passedOverNotice(); strings.Contains(got, "voices") {
				t.Errorf("%s with %q: the notice %q", kind, settings, got)
			}
			if off.TextStyles(0, len(off.lines)) == nil {
				continue // readerStyles off: nothing is drawn in a look at all
			}
			for _, text := range testsupport.VoicesSaid {
				if got := lineStyles(off, text); got != nil {
					t.Errorf("%s with %q: %q drawn as %q", kind, settings, text, got)
				}
			}
		}
	}
}

// -styles writes the voices of a book and the look each is drawn as.
// Falsifier: the section missing, a voice in another look than the reader
// draws it in, or the sharing unsaid.
func TestWriteStylesVoices(t *testing.T) {
	for kind, want := range map[string][]string{
		"epub-voices": {"\nVoices: 5\n", "  voice1: colour #33aa77\n", "  voice2: face georgia\n", "  voice3: background #ffff00\n",
			"  5 voices and 3 spare looks: voice3 is shared by the last 3\n"},
		"fb2-voices": {"\nVoices: 5\n", "  voice1: style radio\n", "  voice2: style mind\n", "  voice3: style signal\n"},
		"epub-plain": {"\nVoices: none\n"},
	} {
		built := testsupport.BuildKind(t, kind)
		var out bytes.Buffer
		if err := WriteStyles(&out, testsupport.TempFile(t, built.Name, built.Data)); err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		for _, w := range want {
			if !strings.Contains(out.String(), w) {
				t.Errorf("%s: -styles says no %q:\n%s", kind, w, out.String())
			}
		}
	}
}

// A book whose every paragraph is in a colour of its own, as many as the
// table of looks holds, opens in about the time of the same book in one
// colour, which has no voice: finding the voices is one pass over the
// stretches of the paragraphs. The bound is loose, three times and 100 ms,
// so that a loaded machine does not turn it red; the figures are logged.
//
// Falsifier: finding the voices growing with the square of the looks (a
// search of the voices found so far for each stretch), or the crafted book
// shown with no voice.
func TestVoicesCraftedCost(t *testing.T) {
	var conf cf.Config
	open := func(kind string) (time.Duration, *Book) {
		built := testsupport.BuildKind(t, kind)
		path := testsupport.TempFile(t, built.Name, built.Data)
		var times []time.Duration
		var book *Book
		for range 5 {
			start := time.Now()
			var err error
			book, err = ReadBookLooks(path, true)
			if err != nil {
				t.Fatal(err)
			}
			s := &Session{conf: conf}
			if _, err := s.formatRows(book, 60); err != nil {
				t.Fatal(err)
			}
			times = append(times, time.Since(start))
		}
		slices.Sort(times)
		return times[2], book
	}
	crafted, book := open("epub-voices-crafted")
	ordinary, plain := open("epub-voices-one-colour")
	t.Logf("median of 5 to open and format: %v crafted (%s), %v in one colour", crafted, book.voicesNote, ordinary)
	if book.voicesNote == "" || plain.voicesNote != "" {
		t.Errorf("voices noted %q crafted, %q in one colour", book.voicesNote, plain.voicesNote)
	}
	if crafted > 3*ordinary+100*time.Millisecond {
		t.Errorf("the crafted book took %v, the ordinary one %v", crafted, ordinary)
	}
}
