package fb2text

import (
	"fmt"
	"strings"
	"testing"
)

// manyLinks returns 20,000 paragraphs with five links each that lead out
// of the book: 100,000 links (#193).
func manyLinks() []Line {
	lines := make([]Line, 20000)
	for i := range lines {
		var text strings.Builder
		var links []Link
		for k := range 5 {
			text.WriteString("Some words before ")
			start := text.Len()
			text.WriteString("a linked phrase")
			links = append(links, Link{Span: Span{start, text.Len()}, Href: fmt.Sprintf("https://example.org/book/%d/link/%d", i, k)})
			text.WriteString(" and words after it. ")
		}
		lines[i] = Line{Kind: Paragraph, Text: strings.TrimSpace(text.String()), Links: links}
	}
	return lines
}

// BenchmarkFormatLinks formats a book of 100,000 links at two widths, as
// at opening and at a resize, with the addresses hidden (Links nil, the
// cost of a book before #193) and shown.
func BenchmarkFormatLinks(b *testing.B) {
	lines := manyLinks()
	for _, shown := range []bool{false, true} {
		for _, width := range []int{80, 40} {
			b.Run(fmt.Sprintf("shown=%v/width=%d", shown, width), func(b *testing.B) {
				layout := Layout{Width: width, Justify: true}
				if shown {
					layout.Links = allLinks(lines)
				}
				b.ReportAllocs()
				for b.Loop() {
					if _, err := FormatLayout(lines, layout); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
