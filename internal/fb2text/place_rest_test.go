package fb2text

import (
	"strings"
	"testing"
)

// The rest of step 3 of #190 in the formatter: a rule at one side, rows
// broken where the book's lines break, and lines left out.

// shownText returns the text of the rows of line ind, spaces and rules
// left out.
func shownText(rows []Row, ind int) string {
	var b strings.Builder
	for _, r := range rows {
		if r.Line == ind && !r.Frame.IsRule() {
			b.WriteString(strings.NewReplacer(" ", "", RuleChar, "").Replace(r.Text))
		}
	}
	return b.String()
}

// A rule at the left stands two cells left of every row of text, at the
// right one cell past the room, and neither where the width is too narrow
// for them; the text is the same and every character is found in its row.
//
// Falsifier: the rule written over text, a row of text without it, the
// first row of a hanging indent left of it, or the text moved.
func TestPlacedRules(t *testing.T) {
	text := "A quotation long enough to wrap onto more than one row of text at forty cells."
	parsed := []Line{{Kind: Paragraph, Text: text}}
	for _, c := range []struct {
		name string
		p    Placement
	}{
		{"left", Placement{Left: 2, RuleLeft: true}},
		{"left, hanging", Placement{Left: 2, RuleLeft: true, Indent: true, First: -4}},
		{"right", Placement{RuleRight: true}},
		{"both, centred", Placement{RuleLeft: true, RuleRight: true, Align: AlignCenter}},
	} {
		for _, width := range []int{MinWidth, MinWidth + 3, 40, 80} {
			rows, err := FormatLayout(parsed, Layout{Width: width, Place: func(int) (Placement, bool) { return c.p, true }})
			if err != nil {
				t.Fatal(err)
			}
			if got := shownText(rows, 0); got != strings.ReplaceAll(text, " ", "") {
				t.Fatalf("%s at %d: shows %q", c.name, width, got)
			}
			ruleL, ruleR := c.p.rules(width)
			left, right, _ := c.p.sides(width)
			for _, r := range rows {
				runes := []rune(r.Text)
				if ruleL != (len(runes) > left-2 && left >= 2 && string(runes[left-2]) == RuleChar) {
					t.Errorf("%s at %d: row %q, rule at the left %v", c.name, width, r.Text, ruleL)
				}
				if ruleR != strings.HasSuffix(r.Text, " "+RuleChar) {
					t.Errorf("%s at %d: row %q, rule at the right %v", c.name, width, r.Text, ruleR)
				}
				if ruleR && cellsOf(r.Text, TerminalCells) != width-right+2 {
					t.Errorf("%s at %d: row %q is %d cells, want the rule at %d", c.name, width, r.Text,
						cellsOf(r.Text, TerminalCells), width-right+2)
				}
			}
			if width == MinWidth && (ruleL || ruleR) {
				t.Errorf("%s: rules drawn at the least width", c.name)
			}
			for k, ch := range []rune(text) {
				if ch == ' ' {
					continue
				}
				if r := rows[RowOf(rows, 0, k)]; r.Offset > k {
					t.Fatalf("%s at %d: character %d found in row %+v", c.name, width, k, r)
				}
			}
		}
	}
}

// A line kept as written breaks its rows where the book breaks it, then at
// the width; the first row of each part but the first has no indent, and
// offsets rise.
//
// Falsifier: a break not taken, taken at the wrong byte, or a part's first
// row given the offset of the part before.
func TestKeptRows(t *testing.T) {
	text := "Roses are red, violets are blue, the lines stay as written."
	breaks := []int{strings.Index(text, " violets"), strings.Index(text, " the lines")}
	parsed := []Line{{Kind: Paragraph, Text: text}}
	p := Placement{Breaks: breaks}
	rows, err := FormatLayout(parsed, Layout{Width: 60, Place: func(int) (Placement, bool) { return p, true }})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"  Roses are red,", "violets are blue,", "the lines stay as written."}
	if len(rows) != len(want) {
		t.Fatalf("%d rows %+v, want %q", len(rows), rows, want)
	}
	for k, r := range rows {
		if r.Text != want[k] {
			t.Errorf("row %d %q, want %q", k, r.Text, want[k])
		}
		if k > 0 && r.Offset <= rows[k-1].Offset {
			t.Errorf("row %d at offset %d after %d", k, r.Offset, rows[k-1].Offset)
		}
	}
	if k := RowOf(rows, 0, strings.Index(text, "violets")); k != 1 {
		t.Errorf("violets found in row %d, want 1", k)
	}
	// narrow: every part wraps again, and nothing is lost
	rows, _ = FormatLayout(parsed, Layout{Width: MinWidth, Place: func(int) (Placement, bool) { return p, true }})
	if got := shownText(rows, 0); got != strings.ReplaceAll(text, " ", "") {
		t.Errorf("at the least width shows %q", got)
	}
}

// A line left out has no rows and no space around it; a place in it is
// found at the row before.
//
// Falsifier: rows or space rows made for a hidden line, or the line after
// it losing its own.
func TestHiddenLines(t *testing.T) {
	parsed := []Line{{Kind: Paragraph, Text: "One."}, {Kind: Paragraph, Text: "Gone."}, {Kind: Paragraph, Text: "Two."}}
	hide := func(i int) bool { return i == 1 }
	rows, err := FormatLayout(parsed, Layout{Width: 40, Space: 1, Hide: hide})
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, r := range rows {
		if r.Line == 1 {
			t.Errorf("a row of the hidden line: %+v", r)
		}
		texts = append(texts, r.Text)
	}
	if want := []string{"  One.", "", "  Two."}; strings.Join(texts, "|") != strings.Join(want, "|") {
		t.Errorf("rows %q, want %q", texts, want)
	}
	if k := RowOf(rows, 1, 2); rows[k].Line != 0 {
		t.Errorf("a place in the hidden line found at %+v", rows[k])
	}
}
