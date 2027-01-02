package epub

import (
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"
)

// The charset of a stylesheet (#292): a byte order mark, then what @charset
// names, then UTF-8 with the bytes that are not UTF-8 dropped.
//
// Falsifier: @charset passed over (the class or the face loses its letters),
// honoured where a mark of UTF-8 stands before it or where it is not at the
// very beginning, or a charset that is not known taken for one.
func TestSheetCharset(t *testing.T) {
	const bom = "\xef\xbb\xbf"
	for _, c := range []struct {
		name, sheet string
		face        string
	}{
		{"ISO-8859-1", "@charset \"ISO-8859-1\";\n.a { font-family: \"Caf\xe9\" }", "Café"},
		{"windows-1252", "@charset \"windows-1252\";.a { font-family: \"\x8cuvre\" }", "Œuvre"},
		{"UTF-8", "@charset \"utf-8\";.a { font-family: \"Café\" }", "Café"},
		{"the mark wins", bom + "@charset \"iso-8859-1\";.a { font-family: \"Café\" }", "Café"},
		{"unknown", "@charset \"no-such\";.a { font-family: \"Caf\xe9\" }", "Caf"},
		{"UTF-16 named in bytes is UTF-8", "@charset \"utf-16\";.a { font-family: \"Café\" }", "Café"},
		{"not at the beginning", " @charset \"iso-8859-1\";.a { font-family: \"Café\" }", "Café"},
		{"none", ".a { font-family: \"Caf\xe9\" }", "Caf"},
	} {
		t.Run(c.name, func(t *testing.T) {
			looks := blockLooks(t, c.sheet, `<p class="a">X.</p>`)
			if s := lookOf(t, looks, "X."); s.Face != c.face {
				t.Errorf("face %q, want %q", s.Face, c.face)
			}
		})
	}
}

// The boxes read a stylesheet in the same charset as the form does.
//
// Falsifier: the boxes left to read the bytes as UTF-8, so that a class with
// a letter of Latin-1 finds no rule.
func TestBoxSheetCharset(t *testing.T) {
	body := strings.Replace(twoParagraphs, `class="n"`, `class="né"`, 1)
	if body == twoParagraphs {
		t.Fatal("no class n in the paragraphs")
	}
	css := "@charset \"iso-8859-1\";.n\xe9{border:1px solid}"
	if got := boxLines(t, styledBook(t, css, body)); got != boxedTwo {
		t.Errorf("lines:\n%s\nwant:\n%s", got, boxedTwo)
	}
}

// The boxes read a stylesheet in UTF-16 that begins with a byte order mark,
// in either order of the bytes, as the form does (#292).
//
// Falsifier: the boxes left to read the bytes as UTF-8, where every letter
// has a NUL beside it and no rule is found, or one order taken for the other.
func TestBoxSheetUTF16(t *testing.T) {
	for name, order := range map[string]binary.AppendByteOrder{
		"little endian": binary.LittleEndian, "big endian": binary.BigEndian,
	} {
		t.Run(name, func(t *testing.T) {
			var css []byte
			for _, u := range utf16.Encode([]rune("\ufeff.n { border: 1px solid }")) {
				css = order.AppendUint16(css, u)
			}
			if got := boxLines(t, styledBook(t, string(css), twoParagraphs)); got != boxedTwo {
				t.Errorf("lines:\n%s\nwant:\n%s", got, boxedTwo)
			}
		})
	}
}
