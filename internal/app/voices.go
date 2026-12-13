package app

import (
	"fmt"
	"io"
	"slices"
	"strings"

	cf "github.com/harleypig/termreader/internal/config"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// Another voice (#191, step 4 of #190): text a book sets apart by what a
// terminal cannot show is drawn in one of a few spare looks, the kinds
// voice1, voice2 and voice3 of readerStyles, so that the reader still sees
// that it is set apart. It is part of the looks part of readerBookStyles,
// and goes with it.
//
//   - In an EPUB book a voice is a colour, a colour behind the text and a
//     face, as the normal form gives them (fbutils.Style): the same three
//     are the same voice, whatever class or element asks for them. A
//     fixed-width face is not a voice, as it is drawn already (fixed), and
//     the face is told by the first family named. A size is not a voice:
//     headings, notes and small print change it for reasons of their own.
//     The text with none of the three, and the most of the paragraphs'
//     text that has the same three (a colour every paragraph is given), is
//     the ordinary text, and no voice.
//   - In an FB2 book a voice is a named style, <style name="...">: the same
//     name is the same voice.
//
// The voices are numbered in the order they first come in the paragraphs
// of the book; titles and the like are not counted, but a title in the
// colour of a voice is drawn in its look. The first is drawn as voice1,
// the second as voice2, and the third and every one after it as voice3:
// the last look is shared, and -styles and -show-passed-over say so. A
// voice is drawn together with the kinds the text has besides (italic and
// a voice is both looks), and its look takes the colour of the text.
//
// The colours of the book are never drawn: the spare looks are the
// reader's own (readerStyles), and the text is the same with them and
// without.

// spareLooks is how many spare looks there are: the kinds voice1 to
// voice3.
const spareLooks = 3

// voiceKey is what of a look of the form a voice is told by.
type voiceKey struct {
	colour, background, face string
}

// String describes the key for -styles: "colour #33aa77, face georgia".
func (k voiceKey) String() string {
	var parts []string
	for _, p := range [][2]string{{"colour", k.colour}, {"background", k.background}, {"face", k.face}} {
		if p[1] != "" {
			parts = append(parts, p[0]+" "+p[1])
		}
	}
	return strings.Join(parts, ", ")
}

// notAColour are the words of a colour or a face that ask for none of its
// own, and so tell no voice.
var notAColour = []string{"inherit", "initial", "unset", "revert", "currentcolor", "transparent", "none"}

// voiceWord returns a colour or a face as a voice is told by it: in lower
// case, "" for one that asks for nothing of its own.
func voiceWord(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if slices.Contains(notAColour, s) {
		return ""
	}
	return s
}

// voiceKeyOf returns what a look of the form tells a voice by.
func voiceKeyOf(s fbutils.Style) voiceKey {
	k := voiceKey{colour: voiceWord(s.Color), background: voiceWord(s.Background)}
	if !fixedFace(s.Face) {
		first, _, _ := strings.Cut(s.Face, ",")
		k.face = voiceWord(strings.Trim(first, ` "'`))
	}
	return k
}

// bookVoices are the voices of a book. looks gives the voice of each look
// of the form's table, by its number, from 1, and 0 for none; names the
// voice of each named style of an FB2 book. what describes each voice, in
// the order they are numbered.
type bookVoices struct {
	looks []int
	names map[string]int
	what  []string
}

// voiceKind returns the kind of text voice n, from 1, is drawn as: the
// last spare look for every voice past them.
func voiceKind(n int) cf.StyleKind {
	return cf.StyleVoice1 + cf.StyleKind(min(n, spareLooks)-1)
}

// note says that the last spare look is shared, where there are more
// voices than spare looks; "" otherwise.
func (v bookVoices) note() string {
	if len(v.what) <= spareLooks {
		return ""
	}
	return fmt.Sprintf("%d voices and %d spare looks: voice%d is shared by the last %d",
		len(v.what), spareLooks, spareLooks, len(v.what)-spareLooks+1)
}

// formVoices returns the voices of an EPUB book from the form of its
// styles (the package notes above). A line past the form's lines, or one
// that has the looks of its tags, is ordinary text.
func formVoices(parsed []fbutils.Line, form *fbutils.Styles) bookVoices {
	keys := make([]voiceKey, len(form.Table))
	for n, s := range form.Table {
		keys[n] = voiceKeyOf(s)
	}
	keyOf := func(n int) voiceKey {
		if n <= 0 || n >= len(keys) {
			return voiceKey{}
		}
		return keys[n]
	}

	// how much of the paragraphs' text has each key, and the keys in the
	// order they first come
	count := map[voiceKey]int{}
	var order []voiceKey
	add := func(k voiceKey, n int) {
		if _, ok := count[k]; !ok {
			order = append(order, k)
		}
		count[k] += n
	}
	for i := range parsed {
		l := &parsed[i]
		if l.Kind != fbutils.Paragraph || l.Text == "" {
			continue
		}
		if i >= len(form.Lines) || form.Lines[i].Tags {
			add(voiceKey{}, len(l.Text))
			continue
		}

		ll := form.Lines[i]
		block, at := keyOf(ll.Style), 0
		for _, st := range ll.Styles {
			if st.Start < at || st.End > len(l.Text) || st.Start >= st.End {
				continue
			}
			if at < st.Start {
				add(block, st.Start-at)
			}
			add(keyOf(st.Style), st.End-st.Start)
			at = st.End
		}
		if at < len(l.Text) {
			add(block, len(l.Text)-at)
		}
	}

	ordinary, most := voiceKey{}, -1
	for _, k := range order {
		if count[k] > most {
			ordinary, most = k, count[k]
		}
	}

	var v bookVoices
	voiceOf := map[voiceKey]int{}
	for _, k := range order {
		if k != (voiceKey{}) && k != ordinary {
			v.what = append(v.what, k.String())
			voiceOf[k] = len(v.what)
		}
	}
	if len(voiceOf) == 0 {
		return v
	}
	v.looks = make([]int, len(keys))
	for n, k := range keys {
		v.looks[n] = voiceOf[k]
	}
	return v
}

// namedVoices returns the voices of an FB2 book: its named styles, in the
// order they first come in its paragraphs.
func namedVoices(parsed []fbutils.Line) bookVoices {
	var v bookVoices
	for i := range parsed {
		if parsed[i].Kind != fbutils.Paragraph {
			continue
		}
		for _, m := range parsed[i].Marks {
			if m.Kind != fbutils.Styled || m.Name == "" {
				continue
			}
			if _, ok := v.names[m.Name]; ok {
				continue
			}
			if v.names == nil {
				v.names = map[string]int{}
			}
			v.what = append(v.what, "style "+m.Name)
			v.names[m.Name] = len(v.what)
		}
	}
	return v
}

// setVoices gives an FB2 book the voices of its named styles.
func (b *Book) setVoices() {
	v := namedVoices(b.parsed)
	b.named, b.voicesNote = v.names, v.note()
}

// writeVoices writes the voices of a book for -styles: each with the
// look it is drawn as, and the note where the last look is shared.
func writeVoices(w io.Writer, v bookVoices) {
	if len(v.what) == 0 {
		fmt.Fprint(w, "\nVoices: none\n")
		return
	}
	fmt.Fprintf(w, "\nVoices: %d\n", len(v.what))
	for n, what := range v.what {
		fmt.Fprintf(w, "  %s: %s\n", voiceKind(n+1), what)
	}
	if note := v.note(); note != "" {
		fmt.Fprintf(w, "  %s\n", note)
	}
}
