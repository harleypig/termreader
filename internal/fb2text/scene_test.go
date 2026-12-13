package fb2text

import (
	"reflect"
	"strings"
	"testing"
)

// The scenes of #190 in the formatter (Layout.Scenes): rows that hold no
// text of the book, drawn above and below a line, and a line drawn in an
// EmptyLine's own row.

// What the formatter makes of the scenes of each line: a SceneAbove row
// right above the line, below the space above it; a SceneBelow row right
// below it, above the space below it; an EmptyLine's Here in its own row,
// which keeps its place; nothing for a line in a box with sides, nothing
// after the last line shown (a hidden one after it included), and nothing
// for a hidden line. Without Scenes the rows are those of a layout
// without it. Every character of the book is found by RowOf in a row of
// text, so no place moves, and the text of the rows is the lines'.
//
// Falsifier: a scene row that RowOf finds (not IsRule), a scene row in the wrong order with the space, an After drawn
// at the end of the book, a scene drawn in a box with sides, or an
// EmptyLine's rule in a row of its own.
func TestFormatScenes(t *testing.T) {
	parsed := []Line{
		{Kind: Paragraph, Text: "One."},
		{Kind: EmptyLine},
		{Kind: Paragraph, Text: "Two."},
		{Kind: Paragraph, Text: "Three, in a box.", Box: BoxStart | BoxEnd},
		{Kind: Paragraph, Text: "Four."},
		{Kind: Paragraph, Text: "Five, hidden."},
	}
	stars := Scene{Text: "* * *"}
	rule := Scene{Rule: true, Percent: 50}
	scenes := map[int]Scenes{
		0: {Before: stars, After: rule},
		1: {Here: rule, Before: stars},
		2: {Here: rule},
		3: {Before: stars, After: stars},
		4: {After: stars},
		5: {Before: stars},
	}
	layout := Layout{Width: 40, Space: 1, Hide: func(i int) bool { return i == 5 },
		Scenes: func(i int) (Scenes, bool) { s, ok := scenes[i]; return s, ok }}
	rows, err := FormatLayout(parsed, layout)
	if err != nil {
		t.Fatal(err)
	}

	type got struct {
		Text  string
		Line  int
		Frame Frame
	}
	var have []got
	for _, r := range rows {
		have = append(have, got{strings.TrimRight(r.Text, " "), r.Line, r.Frame})
	}
	starsRow := strings.Repeat(" ", 17) + "* * *"
	ruleRow := strings.Repeat(" ", 10) + strings.Repeat(RuleAcross, 20)
	want := []got{
		{starsRow, 0, SceneAbove},
		{"  One.", 0, NoFrame},
		{ruleRow, 0, SceneBelow},
		// an EmptyLine's Before stands above it; its Here is in its row
		{starsRow, 1, SceneAbove},
		{ruleRow, 1, NoFrame},
		// Here on a paragraph draws nothing
		{"  Two.", 2, NoFrame},
		// in a box with sides, no scene
		{"", 3, FrameTop},
		{"  Three, in a box.", 3, FrameText},
		{"", 3, FrameBottom},
		{"  Four.", 4, NoFrame},
	}
	if !reflect.DeepEqual(have, want) {
		t.Errorf("rows:\n%+v\nwant\n%+v", have, want)
	}

	for i, l := range parsed[:5] {
		for c := range []rune(l.Text) {
			if r := rows[RowOf(rows, i, c)]; r.Line != i || r.Frame != NoFrame && r.Frame != FrameText {
				t.Errorf("character %d of line %d found at %+v", c, i, r)
			}
		}
	}

	// a box too narrow for sides has its lines at the full width: their
	// scenes are drawn, inside the lines across
	narrow := layout
	narrow.Width = MinWidth
	rows20, _ := FormatLayout(parsed, narrow)
	var frames []Frame
	for _, r := range rows20 {
		if r.Line == 3 {
			frames = append(frames, r.Frame)
		}
	}
	if want := []Frame{RuleAbove, SceneAbove, NoFrame, SceneBelow, RuleBelow}; !reflect.DeepEqual(frames, want) {
		t.Errorf("a box too narrow for sides: %v, want %v", frames, want)
	}
	for c := range []rune(parsed[3].Text) {
		if r := rows20[RowOf(rows20, 3, c)]; r.Line != 3 || r.Frame != NoFrame {
			t.Errorf("character %d of the narrow box found at %+v", c, r)
		}
	}

	layout.Scenes = nil
	without, _ := FormatLayout(parsed, layout)
	var kept []Row
	for _, r := range rows {
		if r.Frame != SceneAbove && r.Frame != SceneBelow {
			if r.Line == 1 {
				r.Text = ""
			}
			kept = append(kept, r)
		}
	}
	if !reflect.DeepEqual(kept, without) {
		t.Errorf("without its scenes the layout is not the one without Scenes")
	}
}

// A scene's row: its text in the middle of the row, cut to its width; its
// line as wide as it says, in cells and percent, within the row.
//
// Falsifier: a width past the row taken, a percent of the wrong width, or
// text wider than the scene left whole.
func TestSceneRow(t *testing.T) {
	for _, c := range []struct {
		scene Scene
		width int
		want  string
	}{
		{Scene{Text: "* * *"}, 11, "   * * *   "},
		{Scene{Text: "* * *", Cells: 3}, 11, "    * *    "},
		{Scene{Text: "日本語"}, 6, "日本語"},
		{Scene{Text: "日本語", Cells: 5}, 10, "   日本   "},
		{Scene{Rule: true}, 4, "────"},
		{Scene{Rule: true, Percent: 25}, 20, "       ─────        "},
		{Scene{Rule: true, Cells: 2, Percent: 10}, 20, "        ────        "},
		{Scene{Rule: true, Cells: 99}, 4, "────"},
	} {
		if got := c.scene.row(c.width); got != c.want {
			t.Errorf("%+v at %d: %q, want %q", c.scene, c.width, got, c.want)
		}
	}
	if !(Scene{}).IsZero() || (Scene{Rule: true}).IsZero() || (Scene{Text: "x"}).IsZero() {
		t.Error("IsZero")
	}
}
