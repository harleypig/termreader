package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/app"
	"github.com/harleypig/termreader/internal/testsupport"
)

// -styles prints the looks of the worked example of #190, the lines that
// use them and that nothing was passed over, and ends without the reader.
// Falsifiers: the option not wired (usage error), a line or a stretch of
// the example missing from the printout.
func TestStylesPrintout(t *testing.T) {
	path := testsupport.TempFile(t, "example.epub", testsupport.BuildKind(t, "epub-style-example").Data)
	var stdout, stderr bytes.Buffer
	code := runTo([]string{"-styles", path}, &stdout, &stderr, nil)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"(EPUB)\n",
		`"Dear Mina, the Demeter came in last night."` + "\n     block: italic, indent 1em, space above 1em, space below 0, left 2.5em, right 2.5em [style ",
		`     "Demeter": upright [style `,
		"] (mark: italic)\n",
		`     "last night": small capitals, not bold [style `,
		"] (mark: bold)\n",
		// a line with no stretch is an entry, a run of them one entry, each
		// look has its count of lines, and a said zero is written
		"line 11: block indent 1em, space above 0, space below 0, left 0, right 0, left out [style ",
		"lines 7-8: block indent 1em, space above 0, space below 0, left 0, right 0 [style ",
		" (2 lines): indent 1em, space above 0",
		`     "Ping.": colour #33aa77, face monospace [style `,
		"blockquote.letter i (OEBPS/example.css)",
		"\nPassed over: nothing\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the printout has no %q:\n%s", want, out)
		}
	}
}

// -styles refuses a file that is not a book as the reader does: the same
// message, and exit 1. Falsifier: -styles printing "Looks: 0" for it, or a
// zip without an .fb2 not said to be no EPUB either.
func TestStylesNotABook(t *testing.T) {
	files := map[string]string{"empty": testsupport.TempFile(t, "empty.fb2", nil)}
	for _, k := range testsupport.Kinds {
		if k.Outcome == testsupport.Refused {
			b := testsupport.BuildKind(t, k.Name)
			files[k.Name] = testsupport.TempFile(t, k.Name+"."+string(k.Format), b.Data)
		}
	}
	for _, name := range []string{"fb2-not-a-book", "fb2-not-fictionbook", "epub-no-text", "fb2-zip-no-book"} {
		if files[name] == "" {
			t.Fatalf("no test book %s", name)
		}
	}
	for name, path := range files {
		_, readErr := app.ReadBook(path)
		if readErr == nil {
			continue
		}
		var stdout, stderr bytes.Buffer
		if code := runTo([]string{"-styles", path}, &stdout, &stderr, nil); code != exitError {
			t.Errorf("%s: exit %d, want %d; %s", name, code, exitError, stdout.String())
		}
		if want := "termreader: " + readErr.Error() + "\n"; stderr.String() != want {
			t.Errorf("%s: %q, want %q", name, stderr.String(), want)
		}
		if name == "fb2-zip-no-book" && !strings.Contains(stderr.String(), "and is not an EPUB book") {
			t.Errorf("%s: %q", name, stderr.String())
		}
	}
}

// What -h says of the printout is what it prints: the looks with their
// count of lines, what was passed over, then the lines, a run of them as
// one entry in the form -h quotes. Falsifier: -h describing a printout
// that lists the lines of each look, or quoting an entry the printout does
// not write.
func TestStylesHelpIsTrue(t *testing.T) {
	var help, stderr bytes.Buffer
	runTo([]string{"-h"}, &help, &stderr, nil)
	text := help.String() + stderr.String()
	for _, want := range []string{"how many lines use", "then what was passed over", `("lines 7-8: block ...")`, "written in full"} {
		if !strings.Contains(text, want) {
			t.Errorf("-h has no %q", want)
		}
	}

	path := testsupport.TempFile(t, "example.epub", testsupport.BuildKind(t, "epub-style-example").Data)
	var stdout bytes.Buffer
	if code := runTo([]string{"-styles", path}, &stdout, &stderr, nil); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	out := stdout.String()
	looks, passed, lines := strings.Index(out, "\nLooks: "), strings.Index(out, "\nPassed over"), strings.Index(out, "\nLines:\n")
	if looks < 0 || !(looks < passed && passed < lines) || !strings.Contains(out, " lines): ") ||
		!strings.Contains(out[lines:], "\nlines 7-8: block ") {
		t.Errorf("the printout is not what -h says:\n%s", out)
	}
}

// -styles takes one book and nothing else.
func TestStylesUsage(t *testing.T) {
	for _, args := range [][]string{{"-styles"}, {"-styles", "a.epub", "b.epub"}, {"-styles", "-add", "a.epub"}} {
		var stdout, stderr bytes.Buffer
		if code := runTo(args, &stdout, &stderr, nil); code != exitUsage {
			t.Errorf("%q: exit %d, want %d", args, code, exitUsage)
		}
		if !strings.Contains(stderr.String(), "-styles takes one book") {
			t.Errorf("%q: %s", args, stderr.String())
		}
	}
}

// -o beside -styles is checked as it is without -styles, and refused with
// the same message (#160): it was not even read, so a name or a value the
// reader would refuse went without a word. A good one changes nothing.
//
// Goes red if a bad -o beside -styles prints the styles or ends with
// another code or message than the same -o without -styles, or if a good
// one is refused.
func TestStylesChecksOptions(t *testing.T) {
	path := testsupport.TempFile(t, "example.epub", testsupport.BuildKind(t, "epub-style-example").Data)
	confDir := t.TempDir()
	for _, opt := range []string{"nosuchoption=1", "justify=maybe", "readerStyles=italic:blink", "no option at all"} {
		code, stdout, stderr, _ := runToBuffers(t, "-config-dir", confDir, "-o", opt, "-styles", path)
		wantCode, _, want, _ := runToBuffers(t, "-config-dir", confDir, "-o", opt, path)
		if code != exitUsage || wantCode != exitUsage || stdout != "" || stderr != want {
			t.Errorf("-o %s -styles: exit code %d, standard output %.80q, standard error %.200q; want %d, nothing, %.200q",
				opt, code, stdout, stderr, exitUsage, want)
		}
	}

	code, stdout, stderr, _ := runToBuffers(t, "-o", "justify=1", "-styles", path)
	if code != 0 || !strings.Contains(stdout, "\nPassed over: nothing\n") || stderr != "" {
		t.Errorf("-o justify=1 -styles: exit code %d, standard error %q; want 0 and the printout", code, stderr)
	}
}

// helpEntry is the entry of option in the -h text, from its name to the
// next option, its rows joined by single spaces.
func helpEntry(t *testing.T, option string) string {
	t.Helper()
	_, _, stderr, _ := runToBuffers(t, "-h")
	_, entry, found := strings.Cut(stderr, "\n  "+option+"\n")
	if !found {
		t.Fatalf("-h has no entry %s:\n%s", option, stderr)
	}
	entry, _, _ = strings.Cut(entry, "\n  -")
	return strings.Join(strings.Fields(entry), " ")
}

// -h says that readerBookStyles decides what the reader takes of what
// -styles prints, and no list of what is not shown yet, which went stale
// with each part the setting gained.
// Falsifier: the 0.14.0 entry, "the rest is not shown yet".
func TestStylesInTheHelp(t *testing.T) {
	entry := helpEntry(t, "-styles BOOK")
	if !strings.Contains(entry, "readerBookStyles says which of them the reader takes") {
		t.Errorf("-h -styles does not say readerBookStyles decides what the reader takes: %q", entry)
	}
	if strings.Contains(entry, "not shown yet") {
		t.Errorf("-h -styles still lists what is not shown yet: %q", entry)
	}
}
