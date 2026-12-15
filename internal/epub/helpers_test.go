package epub

import (
	"bytes"
	"cmp"
	"slices"
	"strconv"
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

// sameLines compares lines as the reader draws them (drawn) with the lines
// that are expected: the tests were written when the text held what is
// drawn now, and pin that the screen did not change with #190. What the
// text itself holds is pinned where it is the subject (block_test.go,
// cell_test.go).
func sameLines(t *testing.T, got, want []fb2text.Line) {
	t.Helper()
	got = drawn(got)
	if show(got) != show(want) {
		t.Errorf("lines:\n%swant:\n%s", show(got), show(want))
	}
}

// drawn returns lines as the reader draws their text by default, written
// here apart from fb2text so that a fault there cannot reach this oracle:
// "| " before the text of a cell that follows another of its row, "- " or
// the number and a dot before the first text of a list's item, and straight
// quotation marks around a quotation (#190). The emphasised parts move
// with the text and take in none of it.
func drawn(lines []fb2text.Line) []fb2text.Line {
	type put struct {
		at, order int
		text      string
	}
	out := make([]fb2text.Line, len(lines))
	for i, l := range lines {
		var puts []put
		switch l.Begins {
		case fb2text.Unordered:
			puts = append(puts, put{0, 2, "- "})
		case fb2text.Ordered:
			puts = append(puts, put{0, 2, strconv.Itoa(int(l.Number)) + ". "})
		}
		for _, m := range l.Marks {
			switch m.Kind {
			case fb2text.Cell:
				puts = append(puts, put{m.Start, 1, "| "})
			case fb2text.Quoted:
				puts = append(puts, put{m.Start, 3, `"`}, put{m.End, 0, `"`})
			}
		}
		slices.SortStableFunc(puts, func(a, b put) int {
			if c := cmp.Compare(a.at, b.at); c != 0 {
				return c
			}
			return cmp.Compare(a.order, b.order)
		})
		shift := func(b int, after bool) int {
			moved := b
			for _, p := range puts {
				if p.at < b || p.at == b && after {
					moved += len(p.text)
				}
			}
			return moved
		}
		var text strings.Builder
		at := 0
		for _, p := range puts {
			text.WriteString(l.Text[at:p.at])
			text.WriteString(p.text)
			at = p.at
		}
		text.WriteString(l.Text[at:])
		l.Text = text.String()
		var emphasis []fb2text.Span
		for _, e := range l.Emphasis {
			emphasis = append(emphasis, fb2text.Span{Start: shift(e.Start, true), End: shift(e.End, false)})
		}
		l.Emphasis = emphasis
		out[i] = l
	}
	return out
}
