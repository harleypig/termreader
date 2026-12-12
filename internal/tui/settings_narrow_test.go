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

// The note of a row is shown whole, or as its first whole words with the
// cut marked, or not at all; never cut inside a word. Every width from the
// smallest terminal to one where the notes fit, a note from the file
// (textColor) and one of a change (justify).
//
// Goes red if a note is cut where the column ends, as it was: at 33
// columns "from the file" showed as a stray "f".
func TestSettingsNoteNeverCutInAWord(t *testing.T) {
	read := 0
	for cols := app.MinTerminalWidth; cols <= 70; cols++ {
		s := openBook(t, bookOptions{conf: settingsConf, cols: cols, rows: 40})
		s.press("s")
		s.selectSetting("justify", "")
		s.press("Right")
		for name, note := range map[string]string{"textColor": noteFromFile, "justify": noteChanged} {
			row := strings.Trim(s.settingLine(name), frameVertical)
			_, value, _ := s.display.settingRow(s.itemOf(name, ""), s.display.settings.items()[s.itemOf(name, "")])
			_, after, ok := strings.Cut(row, " "+value+" ")
			if !ok {
				t.Fatalf("at %d columns the row of %s does not show %q: %q", cols, name, value, row)
			}
			shown := strings.TrimSuffix(strings.TrimSpace(after), changedMark)
			shown = strings.TrimSpace(shown)
			read++
			switch {
			case shown == "", shown == note:
			case strings.HasSuffix(shown, cutMark) && strings.HasPrefix(note+" ", strings.TrimSuffix(shown, cutMark)+" "):
			default:
				t.Errorf("at %d columns the note of %s is %q, want %q whole, its first words, or nothing", cols, name, shown, note)
			}
		}
	}
	if read == 0 {
		t.Fatal("no note read")
	}
}

// At 27x17 a row whose note has no room is marked where it was changed
// here, and the explanation of the selected row says the note (#160).
//
// Goes red if a change at the smallest terminal leaves nothing on the row
// to show it, as it did: the note "changed here" had no column there and
// was cut away whole.
func TestSettingsChangeSeenAt27x17(t *testing.T) {
	s := openBook(t, bookOptions{conf: settingsConf, cols: app.MinTerminalWidth, rows: app.MinTerminalHeight})
	s.press("s")
	s.selectSetting("backColor", "")
	s.press("Right")
	row := strings.TrimRight(strings.TrimSuffix(s.settingLine("backColor"), frameVertical), " ")
	if !strings.HasSuffix(row, changedMark) {
		t.Errorf("the changed row has no mark: %q", row)
	}
	if other := strings.TrimRight(strings.TrimSuffix(s.settingLine("useDb"), frameVertical), " "); strings.HasSuffix(other, changedMark) {
		t.Errorf("a row not changed has the mark: %q", other)
	}
	if shown := strings.Join(s.explanationRows(), " "); !strings.HasPrefix(shown, "Changed here.") {
		t.Errorf("the explanation does not begin with the note:\n%s", strings.Join(s.explanationRows(), "\n"))
	}

	s.selectSetting("textColor", "")
	if shown := strings.Join(s.explanationRows(), " "); !strings.HasPrefix(shown, "From the file.") {
		t.Errorf("the explanation of a row from the file does not begin with its note:\n%s", strings.Join(s.explanationRows(), "\n"))
	}
}

// At 27x17 the list keeps half the rows inside the frame whatever setting
// is selected, so that Page Down moves by several settings; the
// explanation under it is cut to the rest, and ends in the dots.
//
// Goes red if a long explanation takes all but the three rows the list
// kept at least, as it did: a page was two rows for most settings, and
// Page Down often moved one setting.
func TestSettingsPageAt27x17(t *testing.T) {
	s := openBook(t, bookOptions{conf: settingsConf, cols: app.MinTerminalWidth, rows: app.MinTerminalHeight})
	s.press("s")
	half := (app.MinTerminalHeight - 2 + 1) / 2
	for i := range s.display.settings.items() {
		s.display = s.display.settingSelected(i)
		if rows := s.display.settingsListRows(); rows < half {
			name := s.display.settings.list[s.display.settings.items()[i].setting].Name
			t.Errorf("with %s selected the list has %d rows, want %d at least", name, rows, half)
		}
	}

	s.display = s.display.settingSelected(0)
	for range 3 {
		before, _ := s.display.settings.lineOf(s.display.settings.item)
		s.press("PageDown")
		after, _ := s.display.settings.lineOf(s.display.settings.item)
		if after-before < half-2 {
			t.Errorf("Page Down moved from row %d of the list to row %d, want %d rows at least", before, after, half-2)
		}
	}
}

// A notice under the list makes the list shorter, and the selected row
// stays among the rows it shows (#160): readerClickArea, near the end of
// the list, given a number it does not take, at 46 columns and every
// height from 17 to 30, so that at some of them the row is the last the
// list shows when the notice comes.
//
// Goes red if the list keeps its first row while the notice takes rows
// from its end, as it did at 46x17: the selected row scrolled out of
// sight under the explanation.
func TestSettingsNoticeKeepsTheSelectionInSight(t *testing.T) {
	moved := 0
	for rows := 17; rows <= 30; rows++ {
		s := openBook(t, bookOptions{conf: settingsConf, cols: 46, rows: rows})
		s.press("s")
		s.selectSetting("readerClickArea", "")
		_, before := s.display.settingsListArea()
		s.press("9", "9", "9", "9", "Enter")
		if s.display.settings.notice.text() == "" {
			t.Fatal("no notice: the check reads nothing")
		}
		top, shown := s.display.settingsListArea()
		if shown < before {
			moved++
		}
		if y := s.itemRow(s.display.settings.item); y < top || y >= top+shown {
			t.Errorf("at 46x%d the selected row is row %d of the screen, the list rows %d to %d:\n%s", rows, y, top, top+shown-1, strings.Join(s.screen(), "\n"))
		}
	}
	if moved == 0 {
		t.Fatal("the notice never made the list shorter: the check reads nothing")
	}
}
