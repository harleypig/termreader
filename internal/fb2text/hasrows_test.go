package fb2text

import (
	"fmt"
	"testing"
)

// HasRows (#160) answers what FormatLayout answers, without formatting: for
// lines that put a section start, an empty line and a box at the start,
// alone and together, with boxes shown and not (WithoutBoxes), with lines
// left out and not (Layout.Hide, #292), at the narrowest width and a common
// one. Package app ties it to the books of
// every kind as well. Goes red if FormatLayout makes a row from lines
// HasRows says give none, or the other way round.
func TestHasRowsAsFormatted(t *testing.T) {
	section := Line{Kind: SectionStart}
	boxed := Line{Kind: SectionStart, Box: InBox | BoxStart}
	books := map[string][]Line{
		"nothing":             nil,
		"one section start":   {section},
		"two section starts":  {section, section},
		"an empty line":       {{Kind: EmptyLine}},
		"a section, an empty": {section, {Kind: EmptyLine}},
		"a boxed section":     {boxed},
		"a section, a boxed":  {section, boxed},
		"an empty paragraph":  {section, {Kind: Paragraph}},
		"a title":             {section, {Kind: Title, Text: "One"}},
	}
	for name, lines := range books {
		for _, boxes := range []bool{true, false} {
			shown := lines
			if !boxes {
				shown = WithoutBoxes(lines)
			}
			for _, width := range []int{MinWidth, 60} {
				for hidden, hide := range map[string]func(int) bool{
					"nothing": nil,
					"all":     func(int) bool { return true },
					"text":    func(i int) bool { return lines[i].Text != "" },
					"first":   func(i int) bool { return i == 0 },
				} {
					t.Run(fmt.Sprintf("%s/boxes=%v/%d/hidden=%s", name, boxes, width, hidden), func(t *testing.T) {
						rows, err := FormatLayout(shown, Layout{Width: width, Hide: hide})
						if err != nil {
							t.Fatal(err)
						}
						if got, want := HasRows(lines, boxes, hide), len(rows) > 0; got != want {
							t.Errorf("HasRows = %v, but formatting makes %d rows", got, len(rows))
						}
					})
				}
			}
		}
	}
}
