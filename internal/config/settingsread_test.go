package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"github.com/harleypig/termreader/internal/common"
)

// The list of problems of a settings file is bounded (#160): a file of a
// million wrong lines printed a line for each, 354 MiB. The first
// maxProblems are listed, then one line counts the rest; a read error after
// them is still told. A line that is no option is quoted cut short.
//
// Goes red if every problem is listed, if the count of the rest is wrong
// or missing, if a problem that fits the bound is counted instead of
// listed, or if a line of 64 KiB is quoted whole.
func TestReadOptionsProblemsBounded(t *testing.T) {
	for _, c := range []struct {
		wrong     int
		wantLines int
		wantLast  string
	}{
		{maxProblems, maxProblems, fmt.Sprintf("%d:", maxProblems)},
		{maxProblems + 1, maxProblems + 1, "1 more problem is not listed"},
		{maxProblems + 1000, maxProblems + 1, "1000 more problems are not listed"},
	} {
		t.Run(fmt.Sprint(c.wrong), func(t *testing.T) {
			dir := t.TempDir()
			writeConfig(t, dir, strings.Repeat("nonsense\n", c.wrong))
			problems := mustInitConfigIn(t, dir).Problems()
			if len(problems) != c.wantLines {
				t.Fatalf("%d problems, want %d", len(problems), c.wantLines)
			}
			if last := problems[len(problems)-1].String(); !strings.Contains(last, c.wantLast) {
				t.Errorf("last problem %q, want it to hold %q", last, c.wantLast)
			}
		})
	}

	t.Run("a long line", func(t *testing.T) {
		dir := t.TempDir()
		writeConfig(t, dir, strings.Repeat("é", 30000)+"\n")
		problems := mustInitConfigIn(t, dir).Problems()
		want := `"` + strings.Repeat("é", maxQuoted) + `…" ` + notAnOption
		if len(problems) != 1 || problems[0].Text != want {
			t.Errorf("problems %.200v, want one: %.200q", problems, want)
		}
	})
}

// Every message about the settings file or -o quotes a name or a value cut
// as a line that is no option is (#160): an unknown option's name, a value
// an option does not take, a part of it, and the value an option stays at,
// were quoted whole, up to 64 KiB a message.
//
// Goes red if any message here quotes more than maxQuoted columns of the
// long text.
func TestProblemsQuoteNamesAndValuesCut(t *testing.T) {
	long := strings.Repeat("x", 10000)
	tooMuch := strings.Repeat("x", maxQuoted+1)
	for _, line := range []string{
		long + " = 1",
		"useDb = " + long,
		"readerBoxes = " + long,
		"readerLinks = " + long,
		"readerMouse = " + long,
		"readerSearch = " + long,
		"readerPages = " + long,
		"readerMaxWidth = " + long,
		"readerClickArea = " + long,
		"textColor = " + long,
		"textColor = red " + long,
		"readerStyles = " + long,
		"readerStyles = italic:" + long,
		"readerStyles = " + long + ":bold",
		"readerStyles = italic:bold:" + long,
		"readerStyles = " + long + "\nreaderStyles = x",
		"readerTopLine = " + long,
		"readerTopLine = %{title}" + long + "\nreaderTopLine = x",
		"readerBookStyles = " + long,
		"readerEndMark = " + long + "\nreaderEndMark = ",
	} {
		name := line[:min(len(line), 30)]
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeConfig(t, dir, line+"\n")
			problems := mustInitConfigIn(t, dir).Problems()
			if len(problems) == 0 {
				t.Fatal("no problem reported")
			}
			for _, p := range problems {
				if strings.Contains(p.Text, tooMuch) {
					t.Errorf("the message quotes %d bytes: %.200s…", len(p.Text), p.Text)
				}
			}

			last := line[strings.LastIndex(line, "\n")+1:]
			var conf Config
			if err := conf.SetOption(last); err == nil {
				t.Fatal("-o took it")
			} else if strings.Contains(err.Error(), tooMuch) {
				t.Errorf("-o: the message quotes %d bytes: %.200s…", len(err.Error()), err)
			}
		})
	}

	var conf Config
	if err := conf.SetOption(long); err == nil || strings.Contains(err.Error(), tooMuch) {
		t.Errorf("-o of no option: %.200v", err)
	}
	if _, _, err := checkValue(Change{long, "1"}); err == nil || strings.Contains(err.Error(), tooMuch) {
		t.Errorf("a change of no setting: %.200v", err)
	}
	if _, _, err := checkValue(Change{"justify", long}); err == nil || strings.Contains(err.Error(), tooMuch) {
		t.Errorf("a change to a value the list cannot set: %.200v", err)
	}
}

// A quoted line is cut to maxQuoted columns of a terminal, between two
// characters as the terminal draws them (#160): it was cut after
// maxQuoted characters, so a wide letter took two columns of the count's
// one, and a letter could lose its combining mark at the cut.
//
// Goes red if the cut counts characters or bytes rather than columns, if
// it parts a mark from its letter, or if a text that fits is cut.
func TestShortenedByColumns(t *testing.T) {
	const mark = "́"
	for _, c := range []struct {
		name, text, want string
	}{
		{"fits", strings.Repeat("a", maxQuoted), strings.Repeat("a", maxQuoted)},
		{"one column over", strings.Repeat("a", maxQuoted+1), strings.Repeat("a", maxQuoted) + "…"},
		{"wide letters", strings.Repeat("中", maxQuoted), strings.Repeat("中", maxQuoted/2) + "…"},
		{"a wide letter across the bound", "a" + strings.Repeat("中", maxQuoted), "a" + strings.Repeat("中", (maxQuoted-1)/2) + "…"},
		{"combining marks", "x" + strings.Repeat("e"+mark, maxQuoted), "x" + strings.Repeat("e"+mark, maxQuoted-1) + "…"},
		{"marks that fit", strings.Repeat("e"+mark, maxQuoted), strings.Repeat("e"+mark, maxQuoted)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := shortened(c.text); got != c.want {
				t.Errorf("shortened(%q)\n= %q\nwant %q", c.text, got, c.want)
			}
		})
	}
}

// The read of the settings at start and the settings screen's are tried
// again while the file is refused as in use, as the save's read is (#160):
// Windows can refuse to open the file while another process replaces it.
// The refusal is made here, so the test means the same on every system:
// the errors of readInUse are made to hold the one refused with.
//
// Goes red if either read gives up at the first refusal: the start then
// reports "cannot read the settings", or the screen takes justify for the
// default.
func TestSettingsReadsRefusedWhileInUse(t *testing.T) {
	inUse := errors.New("in use by another process")
	savedInUse, savedOpen := readInUse, openFile
	t.Cleanup(func() { readInUse, openFile = savedInUse, savedOpen })
	readInUse = []error{inUse}

	calls := 0
	refuseTwice := func(path string) (*os.File, error) {
		calls++
		if calls%3 != 0 {
			return nil, &fs.PathError{Op: "open", Path: path, Err: inUse}
		}
		return os.Open(path)
	}
	openFile = refuseTwice

	dir := t.TempDir()
	writeConfig(t, dir, "justify = 1\n")
	conf := mustInitConfigIn(t, dir)
	if !conf.Justify || conf.Problems() != nil || calls != 3 {
		t.Fatalf("start: justify %v, problems %v, %d opens; want on, none, 3", conf.Justify, conf.Problems(), calls)
	}

	calls = 0
	for _, s := range conf.Settings() {
		if s.Name == "justify" && s.Source != SourceFile {
			t.Errorf("justify's source %v after the screen's read was refused, want the file", s.Source)
		}
	}
	if calls != 3 {
		t.Errorf("%d opens by the screen, want 3", calls)
	}
}

// A read of the settings refused with access denied is not tried again
// (#160): Windows refuses a rename onto a file another process holds open
// with access denied, so the save's rename waits on it; but it is also
// what a file the user may not read gives, every time, and the start and
// each opening of the settings screen waited 2 s on it. The refusal is
// made here with errno 5, ERROR_ACCESS_DENIED on Windows, and the rename's
// list holds it as Windows's does, so the test means the same on every
// system.
//
// Goes red if the start, the settings screen or a save's read is made
// more than once while it is refused with access denied.
func TestSettingsReadsAccessDeniedNotRetried(t *testing.T) {
	accessDenied := syscall.Errno(5)
	savedInUse, savedOpen, savedRead := renameInUse, openFile, readFile
	t.Cleanup(func() { renameInUse, openFile, readFile = savedInUse, savedOpen, savedRead })
	renameInUse = []error{accessDenied}

	dir := t.TempDir()
	writeConfig(t, dir, "justify = 1\n")
	opens, reads := 0, 0
	openFile = func(path string) (*os.File, error) {
		opens++
		return nil, &fs.PathError{Op: "open", Path: path, Err: accessDenied}
	}
	readFile = func(path string) ([]byte, error) {
		reads++
		return nil, &fs.PathError{Op: "open", Path: path, Err: accessDenied}
	}

	conf := mustInitConfigIn(t, dir)
	if !conf.SettingsUnread() || opens != 1 {
		t.Errorf("start: unread %v after %d opens; want unread after 1", conf.SettingsUnread(), opens)
	}

	opens = 0
	conf.Settings()
	if opens != 1 {
		t.Errorf("%d opens by the screen, want 1", opens)
	}

	if _, _, err := conf.SaveSettings([]Change{{"justify", "on"}}); !errors.Is(err, accessDenied) || reads != 1 {
		t.Errorf("save: %v after %d reads; want access denied after 1", err, reads)
	}
}

// A value this reader took from the settings file keeps the file as its
// source when the file cannot be read now (#160): it came from the file at
// start, which is still what the reader runs with. A file taken away since
// sets nothing, as before, and SettingsUnread still tells only of the start.
//
// Goes red if a value read at start shows as the default once the file
// cannot be read, if a line that set nothing at start (a wrong value) is
// counted as setting it, or if a file that is gone still counts as setting
// its options.
func TestSettingsSourceWhenTheFileCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "justify = 1\nreaderPages = sideways\n")
	conf := mustInitConfigIn(t, dir)
	path := filepath.Join(dir, common.CONFIGFILE)

	sources := func() map[string]Source {
		got := map[string]Source{}
		for _, s := range conf.Settings() {
			got[s.Name] = s.Source
		}
		return got
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	got := sources()
	if got["justify"] != SourceFile || got["readerPages"] != SourceDefault {
		t.Errorf("unreadable: justify %v, readerPages %v; want the file, the default", got["justify"], got["readerPages"])
	}
	if conf.SettingsUnread() {
		t.Error("SettingsUnread after the file became unreadable since the start")
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if got := sources(); got["justify"] != SourceDefault {
		t.Errorf("file gone: justify %v, want the default", got["justify"])
	}
}

// A value saved from the settings screen in this run keeps the file as its
// source once the file cannot be read (#160), as a value read at start
// does: the save wrote it there. A value kept for this run only does not.
//
// Goes red if WithChanges with saved leaves the record of what the file
// sets (fileSet) as the start made it, so the saved value shows as this
// run's or the default; or if a value not saved is recorded as the file's.
func TestSettingsSourceOfASaveWhenTheFileCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "# nothing set\n")
	conf := mustInitConfigIn(t, dir)

	changes := []Change{{"justify", "on"}}
	if _, _, err := conf.SaveSettings(changes); err != nil {
		t.Fatal(err)
	}
	saved, err := conf.WithChanges(changes, true)
	if err != nil {
		t.Fatal(err)
	}
	thisRun, err := saved.WithChanges([]Change{{"readerPages", "one"}}, false)
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, common.CONFIGFILE)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	got := map[string]Source{}
	for _, s := range thisRun.Settings() {
		got[s.Name] = s.Source
	}
	if got["justify"] != SourceFile || got["readerPages"] != SourceThisRun {
		t.Errorf("unreadable: justify %v, readerPages %v; want the file (%v), this run (%v)",
			got["justify"], got["readerPages"], SourceFile, SourceThisRun)
	}
	if conf.fileSet["justify"] {
		t.Error("WithChanges changed the record of the configuration it was called on")
	}
}

// A save reads no file larger than maxSettingsFile (#160): it holds the
// file whole and its new text beside it, 2.1 GB for a file with a line of
// 1 GiB. The refusal says why and leaves the file as it was; a file of
// exactly maxSettingsFile bytes is saved.
//
// Goes red if the bound is off by one either way, if the save reads the
// large file whole, or if its refusal is not a *SettingsWriteError.
func TestSaveSettingsFileTooLarge(t *testing.T) {
	if testing.Short() {
		t.Skip("writes 16 MiB")
	}
	for _, c := range []struct {
		size  int64
		saved bool
	}{{maxSettingsFile, true}, {maxSettingsFile + 1, false}} {
		t.Run(fmt.Sprint(c.size), func(t *testing.T) {
			dir := t.TempDir()
			writeConfig(t, dir, "")
			path := filepath.Join(dir, common.CONFIGFILE)
			// A file of NUL bytes: one long line, which a save keeps as it is.
			if err := os.Truncate(path, c.size); err != nil {
				t.Fatal(err)
			}
			conf := mustInitConfigIn(t, dir)

			_, _, err := conf.SaveSettings([]Change{{"justify", "on"}})
			info, statErr := os.Stat(path)
			if statErr != nil {
				t.Fatal(statErr)
			}
			if c.saved {
				if err != nil || info.Size() <= c.size {
					t.Errorf("err %v, size %d; want it saved", err, info.Size())
				}
				return
			}
			var writeErr *SettingsWriteError
			if !errors.As(err, &writeErr) || !errors.Is(err, errSettingsTooLarge) || info.Size() != c.size {
				t.Errorf("err %v, size %d; want the refusal and the file unchanged", err, info.Size())
			}
			if err != nil && !strings.Contains(err.Error(), "larger than 16 MiB") {
				t.Errorf("message %q does not give the bound", err)
			}
		})
	}
}

// The settings screen reads the file line by line, as the start does
// (#160): it read it whole before, about its size again in memory. A file
// past maxSettingsFile is read too, to its last line.
//
// Goes red if Settings holds the file whole (it then allocates more than
// the file's 17 MiB), or stops before a line at the end of a large file.
func TestSettingsReadsALargeFileLineByLine(t *testing.T) {
	if testing.Short() {
		t.Skip("reads 17 MiB")
	}
	dir := t.TempDir()
	writeConfig(t, dir, "")
	file, err := os.OpenFile(filepath.Join(dir, common.CONFIGFILE), os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	// NUL bytes, as the file has a hole there, and then the line
	_, err = file.WriteAt([]byte("\njustify = 1\n"), 17<<20)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		t.Fatal(err)
	}
	conf := mustInitConfigIn(t, dir)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	settings := conf.Settings()
	runtime.ReadMemStats(&after)

	if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 4<<20 {
		t.Errorf("Settings allocated %d bytes for a file of 17 MiB, want less than 4 MiB", allocated)
	}
	for _, s := range settings {
		if s.Name == "justify" && s.Source != SourceFile {
			t.Errorf("justify's source %v, want the file: its line is the last", s.Source)
		}
	}
}

// Three readers say which options the settings file sets, and must agree
// line for line (#160): the save's (parseSettingsText and obeyed, which
// the settings screen used before it read line by line), the screen's
// line-by-line read (optionsInFile), and the record the start keeps for a
// file that cannot be read later (fileSet). Where they part, the screen
// says "from the file" for a value the save would not find there, or the
// other way round, and only once the file becomes unreadable.
//
// The cases are the ones where the two ways of cutting a file into lines
// can differ: a byte order mark, CRLF and a lone CR, no final line end,
// and lines at and around maxSettingsLine, the CR counted in.
//
// Goes red if optionsInFile or readOptions counts a line past
// maxSettingsLine (a long check dropped), keeps the byte order mark on
// the first line's name (the mark's trim dropped), or counts an option
// whose only line has a value the reader does not take. It does not cover
// how a save changes the file; settingswrite_test.go does.
func TestOptionsInFileAgreesWithTheSave(t *testing.T) {
	const option = "justify = 1"
	for _, c := range []struct {
		name, content string
	}{
		{"mark and CRLF", byteOrderMark + option + "\r\nuseDb = 0\r\n"},
		{"a mark on a later line", "useDb = 0\n" + byteOrderMark + option + "\n"},
		{"no final line end", "useDb = 0\n" + option},
		{"a lone CR at the end", option + "\r"},
		{"letter case", "JUSTIFY = on\n"},
		{"a later line takes no value", option + "\njustify = maybe\n"},
		{"the only line takes no value", "justify = maybe\n"},
		{"a commented line", "# " + option + "\n"},
		{"exactly the bound", padTo(option, maxSettingsLine) + "\n"},
		{"one past the bound", padTo(option, maxSettingsLine+1) + "\n"},
		{"the bound with CRLF", padTo(option, maxSettingsLine) + "\r\n"},
		{"one under the bound with CRLF", padTo(option, maxSettingsLine-1) + "\r\n"},
		{"exactly the bound, no line end", padTo(option, maxSettingsLine)},
		{"one past the bound, no line end", padTo(option, maxSettingsLine+1)},
		{"the bound and a lone CR", padTo(option, maxSettingsLine) + "\r"},
		{"a mark and the bound", byteOrderMark + padTo(option, maxSettingsLine-len(byteOrderMark)) + "\n"},
		{"a mark and one past the bound", byteOrderMark + padTo(option, maxSettingsLine+1-len(byteOrderMark)) + "\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			writeConfig(t, dir, c.content)
			conf := mustInitConfigIn(t, dir)

			screen, err := optionsInFile(filepath.Join(dir, common.CONFIGFILE))
			if err != nil {
				t.Fatal(err)
			}
			save := parseSettingsText([]byte(c.content))
			// Every row, so that a reader counting an option no line sets
			// is caught as well as one missing an option a line sets.
			for _, row := range settingRows {
				want := save.obeyed(row) >= 0
				if screen[row.name] != want || conf.fileSet[row.name] != want {
					t.Errorf("%s: the screen's read %v, the start's record %v; the save's read %v",
						row.name, screen[row.name], conf.fileSet[row.name], want)
				}
			}
		})
	}
}
