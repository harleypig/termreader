package tui

import (
	"strings"
	"testing"

	cf "github.com/harleypig/termreader/internal/config"
)

// readerBookStyles saved from the screen over a file that writes both it
// and readerBoxes, in either order: the file says one thing, the next start
// runs with what the screen showed and reports nothing, and the screen
// opened again says the boxes come from the file, which they now do.
//
// Goes red if Save rewrites only the line of readerBookStyles: the
// readerBoxes line still says on, the next start shows boxes and reports
// the two lines disagreeing, and the row's "from the file" is false.
func TestSettingsSaveBookStylesKeepsBoxesInAgreement(t *testing.T) {
	for _, c := range []struct{ before, after string }{
		{"readerBookStyles = on\nreaderBoxes = on\n", "readerBookStyles = off\nreaderBoxes = off\n"},
		{"readerBoxes = on\nreaderBookStyles = on\n", "readerBoxes = off\nreaderBookStyles = off\n"},
	} {
		s := openBook(t, bookOptions{conf: c.before})
		s.press("s")
		s.selectSetting("readerBookStyles", "")
		s.press("Right", "Escape", "Enter")
		if got, _ := s.settingsFile(); got != c.after+unspacedLines {
			t.Errorf("file after the save\n%q, want\n%q", got, c.after+unspacedLines)
		}

		again, err := cf.InitConfigIn(s.conf.SettingsDir())
		if err != nil {
			t.Fatal(err)
		}
		if p := again.Problems(); len(p) != 0 {
			t.Errorf("%q: problems at the next start: %v", c.before, p)
		}
		if again.BookStyles.Boxes() || again.BookStyles.Looks() || !again.NoBoxes {
			t.Errorf("%q: the next start takes boxes %v, looks %v", c.before, again.BookStyles.Boxes(), again.BookStyles.Looks())
		}

		s.press("s")
		if got := strings.Join(strings.Fields(strings.Trim(s.settingLine("readerBoxes"), frameVertical)), " "); got != "readerBoxes off from the file" {
			t.Errorf("%q: after the save the row is %q", c.before, got)
		}
	}
}

// No settings file: one of readerBookStyles and readerBoxes changed for
// this run changes the other, whose row then says that it follows the one
// changed, and the screen says nothing of what the file says.
//
// Goes red if the row of the other reads its new value as a change made to
// the file: "the file now says on", where there is no file.
func TestSettingsLinkedRowSaysItFollows(t *testing.T) {
	for _, c := range []struct{ changed, other string }{
		{"readerBookStyles", "readerBoxes"},
		{"readerBoxes", "readerBookStyles"},
	} {
		s := openBook(t, bookOptions{noConf: true})
		s.press("s")
		s.selectSetting(c.changed, "")
		s.press("Right", "Escape", "Right", "Enter")
		if _, ok := s.settingsFile(); ok {
			t.Fatal("This run wrote a file")
		}

		s.press("s")
		row := strings.Join(strings.Fields(strings.Trim(s.settingLine(c.other), frameVertical)), " ")
		if !strings.HasSuffix(row, "follows "+c.changed) || strings.Contains(row, "file") {
			t.Errorf("after %s changed for this run, the row %q", c.changed, row)
		}
		s.selectSetting(c.other, "")
		if screen := strings.Join(s.screen(), " "); strings.Contains(screen, "The settings file now says") {
			t.Errorf("the screen says what a file that is not there says:\n%s", strings.Join(s.screen(), "\n"))
		}
	}
}

// readerBoxes changed after readerBookStyles in the same visit (#190): with
// readerBookStyles turned off the boxes are off, and Right on readerBoxes
// turns them on again, the value they were opened with. The change is kept
// and the program runs with the boxes on; and a change of readerBoxes that
// a later change of readerBookStyles undoes is dropped, the row following
// readerBookStyles again.
//
// Goes red if a value of readerBoxes equal to the one it was opened with
// counts as no change though readerBookStyles has changed it since: Right
// then leaves the row on off, as it did.
func TestSettingsBoxesAfterBookStylesInOneVisit(t *testing.T) {
	s := openBook(t, bookOptions{})
	s.press("s")
	s.selectSetting("readerBookStyles", "")
	s.press("Right")
	s.selectSetting("readerBoxes", "")
	s.press("Right")
	row := func(name string) string {
		return strings.Join(strings.Fields(strings.Trim(s.settingLine(name), frameVertical)), " ")
	}
	if got := row("readerBoxes"); got != "readerBoxes on changed here" {
		t.Errorf("after readerBookStyles off and Right on readerBoxes the row is %q", got)
	}
	if s.session.Config().NoBoxes {
		t.Error("the program runs without the boxes")
	}

	// readerBoxes on made readerBookStyles the boxes alone; round to off
	s.selectSetting("readerBookStyles", "")
	for range 20 {
		if s.setting("readerBookStyles").Value == "off" {
			break
		}
		s.press("Right")
	}
	if got := row("readerBoxes"); got != "readerBoxes off follows readerBookStyles" {
		t.Errorf("after readerBookStyles changed again the row is %q", got)
	}
	if !s.session.Config().NoBoxes {
		t.Error("the program runs with the boxes")
	}
}

// A file whose readerBoxes line overrules the readerBookStyles line above
// it (#292): the row of readerBookStyles, whose value has the boxes its own
// line does not name, says that it follows readerBoxes.
//
// Goes red if the row says "set in the file", or the explanation "set in the
// file as boxes looks": the file holds "looks".
func TestSettingsBookStylesRowNamesTheLaterLine(t *testing.T) {
	s := openBook(t, bookOptions{conf: "readerBookStyles = looks\nreaderBoxes = on\n"})
	s.press("s")
	for name, want := range map[string]string{
		"readerBookStyles": "readerBookStyles boxes looks follows readerBoxes",
		"readerBoxes":      "readerBoxes on from the file",
	} {
		if got := strings.Join(strings.Fields(strings.Trim(s.settingLine(name), frameVertical)), " "); got != want {
			t.Errorf("the row is %q, want %q", got, want)
		}
	}
	s.selectSetting("readerBookStyles", "")
	screen := strings.Join(strings.Fields(strings.Join(s.screen(), " ")), " ")
	if strings.Contains(screen, "file as boxes looks") {
		t.Errorf("the explanation says what the file does not hold:\n%s", screen)
	}
	if help := strings.Join(s.display.settingsHelp(200), " "); !strings.Contains(help, "Set in the file, the boxes by readerBoxes; change it there.") {
		t.Errorf("the explanation is %q", help)
	}
}
