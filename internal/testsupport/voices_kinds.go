package testsupport

import (
	"strings"
	"testing"
)

// The kinds of book of step 4 of #190, another voice (#191): text a book
// sets apart by what a terminal cannot show. Kept in a file of their own,
// as layout_rest_kinds.go is, so that a change to the lists beside them
// merges without a conflict.

func init() {
	Kinds = append(Kinds, voicesKinds...)
	for name, build := range voicesBuilders {
		builders[name] = build
	}
}

var voicesKinds = []Kind{
	{"epub-voices", EPUBFormat, Works, Reads, "Five voices set apart by a colour, a face, a background and two more colours, one of them again in the middle of a line; a fixed-width face and a size, which are no voice", "#191: another voice"},
	{"fb2-voices", FB2Format, Works, Reads, "Five named styles, one of them again in the middle of a line", "#191: another voice"},
	{"epub-voices-crafted", EPUBFormat, Works, Reads, "Made to cost: 4,000 paragraphs, each in a colour of its own, as many as the table of looks holds", "#191: voices are bounded"},
	{"epub-voices-one-colour", EPUBFormat, Works, Reads, "The paragraphs of epub-voices-crafted all in one colour: the book's ordinary text, and no voice", "#191: the ordinary text is no voice"},
}

// VoicesSaid are the paragraphs of the voices books, each in a voice of
// its own, in the order they come; VoicesAgain is a line with the first
// voice again in it, on VoicesAgainSaid.
var VoicesSaid = []string{
	"Over the radio: come in.",
	"A thought in another face.",
	"A signal on a yellow ground.",
	"A fourth voice in red.",
	"A fifth voice in blue.",
}

// The rest of the text of the voices books.
const (
	VoicesAgain     = "Ordinary words, and the first voice again."
	VoicesAgainSaid = "the first voice again"
	voicesOrdinary  = "An ordinary paragraph, long enough that the ordinary text is the most of the book, as it is in any book: " +
		"the voices are the few words set apart from it."
	voicesNone = "Fixed-width words, and big ones, are no voice."

	// VoicesCSS is the stylesheet of epub-voices.
	VoicesCSS = `.radio { color: #3a7; }
.mind { font-family: "Georgia", serif; }
.signal { background-color: yellow; }
.fourth { color: red; }
.fifth { color: blue; font-size: 2em; }
.code { font-family: "Courier New", monospace; }
.big { font-size: 1.5em; }
`
)

// voicesHTML returns the paragraphs of a voices book: each voice in the
// element open and close give it with its name, as an EPUB class or an FB2
// named style.
func voicesHTML(open func(name string) string, close string) string {
	names := []string{"radio", "mind", "signal", "fourth", "fifth"}
	var w strings.Builder
	w.WriteString("<p>" + voicesOrdinary + "</p>\n")
	for i, said := range VoicesSaid {
		w.WriteString("<p>" + open(names[i]) + said + close + "</p>\n")
	}
	w.WriteString("<p>Ordinary words, and " + open("radio") + VoicesAgainSaid + close + ".</p>\n")
	return w.String()
}

// voicesLines are the lines a reader is to give of a voices book, after
// its title.
func voicesLines(none bool) []Line {
	lines := paragraphs(voicesOrdinary)
	lines = append(lines, paragraphs(VoicesSaid...)...)
	lines = append(lines, paragraphs(VoicesAgain)...)
	if none {
		lines = append(lines, paragraphs(voicesNone)...)
	}
	return lines
}

// VoicesCraftedCount is how many paragraphs epub-voices-crafted has, each
// in a colour of its own.
const VoicesCraftedCount = 4000

var voicesBuilders = map[string]func(testing.TB) Built{
	"epub-voices": func(tb testing.TB) Built {
		html := voicesHTML(func(name string) string { return `<span class="` + name + `">` }, "</span>") +
			`<p><span class="code">Fixed-width words</span>, and <span class="big">big ones</span>, are no voice.</p>` + "\n"
		return styleFormKind(tb, [][2]string{{"voices.css", VoicesCSS}}, "", html, voicesLines(true))
	},
	"fb2-voices": func(tb testing.TB) Built {
		b := scriptBook(tb, Latin, StylesText)
		k := asFB2(tb, b)
		k.Data = Replace(tb, k.Data, "<p>"+StylesText+"</p>",
			voicesHTML(func(name string) string { return `<style name="` + name + `">` }, "</style>"))
		k.Lines = append(k.Lines[:len(k.Lines)-1], voicesLines(false)...)
		return k
	},
	"epub-voices-crafted":    func(tb testing.TB) Built { return voicesCrafted(tb, true) },
	"epub-voices-one-colour": func(tb testing.TB) Built { return voicesCrafted(tb, false) },
}

// voicesCrafted builds epub-voices-crafted, each paragraph in a colour of
// its own where distinct is true, and epub-voices-one-colour, every
// paragraph in the same one, where it is false.
func voicesCrafted(tb testing.TB, distinct bool) Built {
	var html strings.Builder
	texts := make([]string, 0, VoicesCraftedCount)
	for i := range VoicesCraftedCount {
		text := "Paragraph " + strings.Repeat("x", i%7+1) + " in a colour of its own."
		texts = append(texts, text)
		colour := 0
		if distinct {
			colour = i
		}
		html.WriteString(`<p style="color: #` + hex6(colour) + `">` + text + "</p>\n")
	}
	return styleFormKind(tb, [][2]string{{"crafted.css", "p { margin: 0; }\n"}}, "", html.String(), paragraphs(texts...))
}

// hex6 returns n as six hexadecimal digits.
func hex6(n int) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 6)
	for i := 5; i >= 0; i-- {
		out[i] = digits[n&15]
		n >>= 4
	}
	return string(out)
}
