package epub

import (
	"bytes"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/fb2text"
)

// The books of the tests are built with testsupport, in the code: what is in
// a test book is then to be read next to what is expected of it.

const mimetype = "application/epub+zip"

const plainMetadata = `    <dc:title>A Book</dc:title>
    <dc:creator>Jane Doe</dc:creator>
    <dc:language>en</dc:language>`

func parse(data []byte) (fb2text.BookInfo, []fb2text.Line, error) {
	return Parse(bytes.NewReader(data), int64(len(data)), true)
}

// mustParse parses a book that has nothing wrong with it.
func mustParse(t *testing.T, data []byte) (fb2text.BookInfo, []fb2text.Line) {
	t.Helper()
	info, lines, err := parse(data)
	if err != nil {
		t.Fatalf("error = %v, want none", err)
	}
	return info, lines
}

// The tests write a line as one string, for the sake of reading them:
// "{{section}}" is the start of a section and "" an empty line; "{{title}}",
// "{{epi}}" or "{{epiauth}}" before the text make it a line of a title, of an
// epigraph or the author of one; "{{emon}}" and "{{emoff}}" are around
// emphasised text. This is the form the parsers once handed their lines to
// the formatter in (#89). A test about text that holds such brackets itself
// writes its lines as they are, as fb2text.Line values.
func ln(s string) fb2text.Line {
	switch s {
	case "":
		return fb2text.Line{Kind: fb2text.EmptyLine}
	case "{{section}}":
		return fb2text.Line{Kind: fb2text.SectionStart}
	}

	var line fb2text.Line
	for prefix, kind := range map[string]fb2text.LineKind{
		"{{title}}": fb2text.Title, "{{epi}}": fb2text.Epigraph, "{{epiauth}}": fb2text.EpigraphAuthor,
	} {
		if rest, ok := strings.CutPrefix(s, prefix); ok {
			line.Kind, s = kind, rest
			break
		}
	}
	for {
		before, rest, ok := strings.Cut(s, "{{emon}}")
		line.Text += before
		if !ok {
			return line
		}
		inside, after, _ := strings.Cut(rest, "{{emoff}}")
		if inside != "" {
			line.Emphasis = append(line.Emphasis, fb2text.Span{Start: len(line.Text), End: len(line.Text) + len(inside)})
		}
		line.Text += inside
		s = after
	}
}

func lns(ss ...string) []fb2text.Line {
	lines := make([]fb2text.Line, 0, len(ss))
	for _, s := range ss {
		lines = append(lines, ln(s))
	}
	return lines
}

// show prints lines one below the other, as the golden files do.
func show(lines []fb2text.Line) string {
	var out strings.Builder
	for _, line := range lines {
		out.WriteString(line.String() + "\n")
	}
	return out.String()
}

// showText prints formatted text, as the golden files do.
func showText(lines []string) string {
	var out strings.Builder
	for _, line := range lines {
		out.WriteString("|" + line + "|\n")
	}
	return out.String()
}

// checkLines compares lines with the lines that are expected, which are
// written as ln reads them.
func checkLines(t *testing.T, got []fb2text.Line, want ...string) {
	t.Helper()
	sameLines(t, got, lns(want...))
}

func sameLines(t *testing.T, got, want []fb2text.Line) {
	t.Helper()
	if show(got) != show(want) {
		t.Errorf("lines:\n%swant:\n%s", show(got), show(want))
	}
}
