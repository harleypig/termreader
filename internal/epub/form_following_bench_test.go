package epub

import (
	"bytes"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// seShapeBook returns a book of 27,000 paragraphs in Standard Ebooks'
// shape (testsupport.SECoreCSS over its body, again and again), with the
// rules of core.css less those named in drop, and the rules of extra.
func seShapeBook(b testing.TB, drop []string, extra string) []byte {
	var css strings.Builder
	for _, line := range strings.SplitAfter(testsupport.SECoreCSS, "\n") {
		keep := true
		for _, d := range drop {
			if strings.Contains(line, d) {
				keep = false
			}
		}
		if keep {
			css.WriteString(line)
		}
	}
	css.WriteString(extra)
	body := strings.Repeat(testsupport.SEBodyHTML, 27000/12)
	return styledBook(b, css.String(), body)
}

// BenchmarkFormFollowing measures the form of a book in Standard Ebooks'
// shape with the selectors that need what follows an element, against the
// same book without them (#190): "se" is the book's own rules but
// :nth-of-type() and :last-child, "se-nth" adds :nth-of-type() back,
// "classes" is the class rules alone, and the others add one kind each.
func BenchmarkFormFollowing(b *testing.B) {
	books := map[string][]byte{
		"se":       seShapeBook(b, []string{"nth-of-type", "last-child"}, ""),
		"se-nth":   seShapeBook(b, []string{"last-child"}, ""),
		"classes":  styledBook(b, ".telegram { font-variant: all-small-caps; }\n", strings.Repeat(testsupport.SEBodyHTML, 27000/12)),
		"se-last":  seShapeBook(b, []string{"nth-of-type"}, ""),
		"se-has":   seShapeBook(b, []string{"nth-of-type", "last-child"}, "section:has(hr) { margin: 1em 0; }\nblockquote:has(> p.x) { color: red; }\n"),
		"se-tilde": seShapeBook(b, []string{"nth-of-type", "last-child"}, "hr ~ p { text-indent: 0; }\n"),
		"se-after": seShapeBook(b, []string{"nth-of-type", "last-child"}, "hr + p::before { content: \"* * *\"; display: block; }\n"),
	}
	for name, data := range books {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, _, _, _ = ParseStyles(bytes.NewReader(data), int64(len(data)))
			}
		})
	}
}
