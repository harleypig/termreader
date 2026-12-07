package app

import (
	"strings"
	"testing"
)

// Addresses that carry characters a terminal takes as commands (#193),
// read end to end from an EPUB book: the FB2 parser refuses a book with
// such a character in an attribute, so EPUB is where one reaches the
// reader. TestLinksShownOfALine pins linksShown on a line made by hand;
// this checks the same promise through the parser, the formatter and the
// copy key together.
//
// It goes red when an escape (ESC, C1 CSI), a bell, a NUL that the HTML
// parser hands on, DEL or another control character of an address reaches
// a row or the copied text: for example when linksShown stops passing the
// address through visible. It does not cover characters that are no
// control character (a bidirectional override, a zero-width joiner):
// the book's own text keeps those too, and the issue does not ask to drop
// them.
func TestLinksShownHostileAddressesReachNoRow(t *testing.T) {
	hostile := []string{
		"&#x1b;[31m", "&#x1b;]0;title&#x7;", "&#x9b;31m", "&#7;", "&#x7f;", "a&#9;b&#10;c",
	}
	var body strings.Builder
	body.WriteString("<h1>Hostile</h1>")
	for i, h := range hostile {
		body.WriteString(`<p>Case ` + string(rune('a'+i)) + ` <a href="https://h.example/` + h + `">link</a> end.</p>`)
	}
	path := writeEPUB(t, "hostile.epub", body.String(), "<h1>End</h1><p>The end.</p>")

	for _, width := range []int{20, 27, 80} {
		s := linksSession(t, path, width, 20, true)
		shown := joined(s)
		// counted in the copied text, where an address is not broken into
		// rows
		copied := s.ScreenText(0, len(s.lines))
		if n := strings.Count(copied, "](https://h.example/"); n != len(hostile) {
			t.Fatalf("width %d: %d of %d addresses shown; the test reads nothing otherwise:\n%s", width, n, len(hostile), copied)
		}
		for what, text := range map[string]string{"rows": shown, "copied text": copied} {
			for _, r := range text {
				if r == '\n' {
					continue
				}
				if r < ' ' || r >= 0x7f && r < 0xa0 {
					t.Errorf("width %d: %U is in the %s:\n%q", width, r, what, text)
					break
				}
			}
		}
	}
}
