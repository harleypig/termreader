package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/common"
)

// coupledValue returns the value the setting other shows when name is set
// to value, where the two are one setting under two names: readerBoxes is
// the boxes part of readerBookStyles.
func coupledValue(name, value, other string) (string, bool) {
	switch {
	case name == "readerBookStyles" && other == "readerBoxes":
		return onOff(value == "on" || strings.Contains(value, "boxes")), true
	case name == "readerBoxes" && other == "readerBookStyles":
		if value == "off" {
			return "looks layout hidden", true
		}
		return "on", true
	}
	return "", false
}

// readerBookStyles takes on, off and a list of the parts that are built,
// shows a list the screen steps to as that value and any other as written,
// and refuses the parts not built yet with a message that says so.
// Falsifier: hidden or layout refused or not read, or a part of the list
// not read.
func TestBookStylesValues(t *testing.T) {
	for _, c := range []struct {
		value                        string
		boxes, looks, layout, hidden bool
		shown                        string
	}{
		{"on", true, true, true, true, "on"},
		{"1", true, true, true, true, "on"},
		{"off", false, false, false, false, "off"},
		{"false", false, false, false, false, "off"},
		{"boxes", true, false, false, false, "boxes"},
		{"Looks", false, true, false, false, "looks"},
		{"layout", false, false, true, false, "layout"},
		{"hidden", false, false, false, true, "hidden"},
		{"looks, boxes", true, true, false, false, "looks, boxes"},
		{"looks layout", false, true, true, false, "looks layout"},
		{"looks hidden", false, true, false, true, "looks hidden"},
		{"layout,boxes,looks", true, true, true, false, "layout,boxes,looks"},
		{"layout,boxes,looks hidden", true, true, true, true, "layout,boxes,looks hidden"},
	} {
		b, problem := parseBookStyles(c.value)
		if problem != "" || b.Boxes() != c.boxes || b.Looks() != c.looks || b.Layout() != c.layout || b.Hidden() != c.hidden ||
			bookStylesText(b) != c.shown {
			t.Errorf("%q: boxes %v looks %v layout %v hidden %v shown %q, problem %q; want %v %v %v %v %q", c.value,
				b.Boxes(), b.Looks(), b.Layout(), b.Hidden(), bookStylesText(b), problem, c.boxes, c.looks, c.layout, c.hidden, c.shown)
		}
	}
	// every value the screen steps to reads back as itself
	for _, choice := range bookStylesChoices {
		if b, problem := parseBookStyles(choice); problem != "" || bookStylesText(b) != choice {
			t.Errorf("the choice %q reads back as %q, problem %q", choice, bookStylesText(b), problem)
		}
	}
	for value, want := range map[string]string{
		"colours": `"colours" is not on or off`,
		" , ":     "is empty",
	} {
		if _, problem := parseBookStyles(value); !strings.Contains(problem, want) {
			t.Errorf("%q: problem %q, want %q", value, problem, want)
		}
	}
}

// readerBoxes is the boxes part of readerBookStyles: the line read last
// counts, a later line of the file that disagrees about boxes is a problem
// of that line, and -o over the file is no problem. Falsifier: one of the
// two names winning whatever the order, or a disagreement passing unsaid.
func TestBookStylesAndBoxes(t *testing.T) {
	for _, c := range []struct {
		file, option string
		boxes, looks bool
		problem      string
	}{
		{"readerBookStyles = on\nreaderBoxes = off\n", "", false, true, "2: readerBoxes = \"off\" disagrees with readerBookStyles"},
		{"readerBoxes = off\nreaderBookStyles = on\n", "", true, true, "2: readerBookStyles = \"on\" disagrees with readerBoxes"},
		{"readerBookStyles = looks\nreaderBoxes = off\n", "", false, true, ""},
		{"readerBoxes = off\n", "", false, true, ""},
		{"readerBookStyles = off\n", "readerBoxes=on", true, false, ""},
		{"readerBookStyles = layout\n", "", false, false, ""},
		{"readerBookStyles = hidden\n", "", false, false, ""},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, common.CONFIGFILE), []byte(c.file), 0o644); err != nil {
			t.Fatal(err)
		}
		conf := mustInitConfigIn(t, dir)
		if c.option != "" {
			if err := conf.SetOption(c.option); err != nil {
				t.Errorf("%q, -o %s: %v", c.file, c.option, err)
			}
		}
		var problems []string
		for _, p := range conf.Problems() {
			problems = append(problems, strings.TrimPrefix(p.String(), p.File+":"))
		}
		got := strings.Join(problems, "\n")
		if (c.problem == "") != (got == "") || !strings.Contains(got, c.problem) {
			t.Errorf("%q: problems %q, want %q", c.file, got, c.problem)
		}
		if b := conf.BookStyles; b.Boxes() != c.boxes || b.Looks() != c.looks || conf.NoBoxes == c.boxes {
			t.Errorf("%q: boxes %v (NoBoxes %v), looks %v; want %v, %v", c.file, b.Boxes(), conf.NoBoxes, b.Looks(), c.boxes, c.looks)
		}
	}
}
