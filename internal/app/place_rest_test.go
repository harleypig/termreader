package app

import (
	"reflect"
	"strings"
	"testing"

	cf "github.com/harleypig/termreader/internal/config"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// The rest of step 3 of #190 on the screen: a rule at one side, lines kept
// as written, page breaks, space in two units, and hidden blocks.

// kindScreen returns the rows of a test book at width with the setting
// readerBookStyles = value, as text, trailing spaces cut.
func kindScreen(t *testing.T, name, value string, width int) []string {
	t.Helper()
	built := testsupport.BuildKind(t, name)
	book, err := ReadBookLooks(testsupport.TempFile(t, built.Name, built.Data), true)
	if err != nil {
		t.Fatal(err)
	}
	var conf cf.Config
	if err := conf.SetOption("readerBookStyles = " + value); err != nil {
		t.Fatal(err)
	}
	rows, _ := shownBook(t, conf, book, width)
	var out []string
	for _, r := range rows {
		out = append(out, strings.TrimRight(r.Text, " "))
	}
	return out
}

// containsRows tells whether want stands in got, row after row.
func containsRows(got, want []string) bool {
	for i := 0; i+len(want) <= len(got); i++ {
		if reflect.DeepEqual(got[i:i+len(want)], want) {
			return true
		}
	}
	return false
}

// What each new test book shows at 40 cells, with readerBookStyles on.
//
// Falsifier: a rule not drawn or drawn on the boxed paragraph, a kept line
// joined, a page break taking no row or more than one, the em of a
// quotation inside a body margin in percent lost, or a hidden block shown
// or a visible one left out.
func TestLayoutRestScreens(t *testing.T) {
	for _, c := range []struct {
		kind string
		want [][]string
	}{
		{"epub-layout-rule", [][]string{
			{"    │   Quoted with a line at its", "    │ left, long enough to wrap onto a", "    │ second row."},
			{"  A note with a line at its right.     │"},
		}},
		{"epub-layout-kept", [][]string{
			{"  Roses are red,", "violets are blue,", "the lines stay as written."},
			{"  One Road", "Some Town"},
			{"  Not kept, so one line."},
		}},
		{"epub-layout-break", [][]string{
			{"  First.", "", "  After a page break.", "", "  After another.", "  A page break after this one.", "", "  Last."},
		}},
		{"epub-layout-mixed", [][]string{
			{"  Set at the page's margin.", "      Set in by its own em inside", "    the body's percent."},
		}},
		{"epub-hidden", [][]string{
			{"  Shown first.", "  Visible again inside.", "  Shown last."},
		}},
		{"epub-hidden-unsure", [][]string{
			{"  Shown.", "  Hidden, unless an @supports shows it.", "  Hidden, unless a :has() selector shows", "it."},
		}},
	} {
		got := kindScreen(t, c.kind, "on", 40)
		for _, want := range c.want {
			if !containsRows(got, want) {
				t.Errorf("%s: rows\n%s\nwant among them\n%s", c.kind, strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		}
	}
	// the boxed paragraph of epub-layout-rule is a box, the frame the
	// display's to draw, with no rule of its own
	for _, r := range kindScreen(t, "epub-layout-rule", "on", 40) {
		if strings.Contains(r, "Boxed") && strings.Contains(r, fbutils.RuleChar) {
			t.Errorf("the boxed paragraph shows %q", r)
		}
	}
}

// With readerBookStyles = off each new test book shows its text as it
// did before the parts were built: no rule, no kept lines, no page break,
// and every hidden block.
//
// Falsifier: a part drawn with the setting off.
func TestLayoutRestOff(t *testing.T) {
	for _, kind := range []string{"epub-layout-rule", "epub-layout-kept", "epub-layout-break", "epub-hidden"} {
		off := kindScreen(t, kind, "off", 40)
		looks := kindScreen(t, kind, "looks", 40)
		if !reflect.DeepEqual(off, looks) {
			t.Errorf("%s: off and looks alone differ:\n%s\n--\n%s", kind, strings.Join(off, "\n"), strings.Join(looks, "\n"))
		}
		joined := strings.Join(off, "\n")
		if strings.Contains(joined, fbutils.RuleChar) && kind != "epub-layout-rule" || strings.Contains(joined, "\nviolets") {
			t.Errorf("%s: off shows a part:\n%s", kind, joined)
		}
	}
	if got := strings.Join(kindScreen(t, "epub-hidden", "off", 40), "\n"); !strings.Contains(got, "Left out by display.") {
		t.Errorf("hidden text left out with the setting off:\n%s", got)
	}
	// the hidden part alone leaves blocks out and places nothing
	if got := strings.Join(kindScreen(t, "epub-hidden", "hidden", 40), "\n"); strings.Contains(got, "Invisible.") {
		t.Errorf("hidden alone shows an invisible block:\n%s", got)
	}
}

// A border, a page break and kept lines turned into a placement.
//
// Falsifier: a rule for a border of no style, of style none or of width 0,
// a rule for four sides, or a page break other than one row.
func TestPlacementOfRest(t *testing.T) {
	solid := fbutils.Border{Style: "solid"}
	for _, c := range []struct {
		name string
		s    fbutils.Style
		want fbutils.Placement
	}{
		{"left", fbutils.Style{Border: [4]fbutils.Border{{}, {}, {}, solid}}, fbutils.Placement{RuleLeft: true}},
		{"right", fbutils.Style{Border: [4]fbutils.Border{{}, solid, {}, {}}}, fbutils.Placement{RuleRight: true}},
		{"four is a box", fbutils.Style{Border: [4]fbutils.Border{solid, solid, solid, solid}}, fbutils.Placement{}},
		{"none", fbutils.Style{Border: [4]fbutils.Border{{}, {}, {}, {Style: "none"}}}, fbutils.Placement{}},
		{"width 0", fbutils.Style{Border: [4]fbutils.Border{{}, {}, {}, {Style: "solid", Width: fbutils.Length{Said: true}}}}, fbutils.Placement{}},
		{"width only", fbutils.Style{Border: [4]fbutils.Border{{}, {}, {}, {Width: fbutils.Length{Num: 3, Unit: "px", Said: true}}}}, fbutils.Placement{}},
		{"break before", fbutils.Style{BreakBefore: "always"}, fbutils.Placement{Above: 1}},
		{"break after", fbutils.Style{BreakAfter: "page"}, fbutils.Placement{Below: 1}},
		{"break avoided", fbutils.Style{BreakBefore: "avoid"}, fbutils.Placement{}},
		{"break and space", fbutils.Style{BreakBefore: "page", Margin: [4]fbutils.Length{{Num: 2, Unit: "em", Said: true}}}, fbutils.Placement{Above: 2}},
	} {
		if p, _, _ := placementOf(c.s); !reflect.DeepEqual(p, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, p, c.want)
		}
	}
}
