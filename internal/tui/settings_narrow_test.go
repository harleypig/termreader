package tui

import (
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/app"
)

// The settings screen in a narrow or a short terminal (#160): what each row
// of the list keeps when its columns are cut, and how many rows the list
// keeps beside the explanation.

// A name too long for its column is cut in its middle, and its end, which
// tells it from the names that begin alike, is kept.
func TestShownName(t *testing.T) {
	for _, c := range []struct {
		name  string
		width int
		want  string
	}{
		{"useDb", 10, "useDb"},
		{"readerSearch", 12, "readerSearch"},
		{"readerBoxes", 10, "read…Boxes"},
		{"readerStyles", 10, "rea…Styles"},
		{"readerEndMark", 10, "re…EndMark"},
		{"readerEndSpace", 10, "r…EndSpace"},
		{"readerClickArea", 10, "…ClickArea"},
		{"readerBookStyles", 10, "Boo…Styles"},
		{"readerParagraphSpace", 10, "Para…Space"},
		{"readerBookStyles", 13, "re…BookStyles"},
		{"readerParagraphSpace", 13, "Paragra…Space"},
		{"readerBookStyles", 5, "…yles"},
		{"justify", 5, "…tify"},
		{"readerBoxes", 1, "s"},
		{"readerBoxes", 0, ""},
	} {
		if got := shownName(c.name, c.width); got != c.want {
			t.Errorf("shownName(%q, %d) = %q, want %q", c.name, c.width, got, c.want)
		}
	}
}

// At 27 columns, the smallest terminal, every row of the list shows its
// setting's name in a form no other row has, and ending in the last word of
// the name.
//
// Goes red if the names are cut at their end, as they were: readerBook and
// readerBoxe, readerEndM and readerEndS, read nearly alike, the words that
// tell them apart cut off.
func TestSettingsNamesDifferAt27Columns(t *testing.T) {
	s := openBook(t, bookOptions{conf: settingsConf, cols: app.MinTerminalWidth, rows: 60})
	s.press("s")
	seen := map[string]string{}
	for _, item := range s.display.settings.items() {
		if item.name != "" {
			continue
		}
		name := s.display.settings.list[item.setting].Name
		row := s.screen()[s.itemRow(s.itemOf(name, ""))]
		shown := strings.Fields(strings.Trim(row, frameVertical))[0]
		last := name[max(strings.LastIndexFunc(name, isCapital), 0):]
		if !strings.HasSuffix(shown, last) {
			t.Errorf("%s shows as %q, without its last word %q", name, shown, last)
		}
		if other, ok := seen[shown]; ok {
			t.Errorf("%s and %s both show as %q", other, name, shown)
		}
		seen[shown] = name
	}
	if len(seen) < 10 {
		t.Fatalf("only %d names read from the screen: the check reads too little", len(seen))
	}
}
