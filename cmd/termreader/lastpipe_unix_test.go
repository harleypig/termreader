//go:build unix

package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/harleypig/termreader/internal/common"
	"github.com/harleypig/termreader/internal/testsupport"
)

// lastBookPipe makes a named pipe in the last-book file's place in dir and
// returns its path. A whole last-book file that names book waits in the
// pipe, so that a run that opens it reads that at once and shows the book:
// the tests tell so from what the run did and need no limit on time.
func lastBookPipe(t *testing.T, dir, book string) string {
	t.Helper()
	path := filepath.Join(dir, common.LASTFILE)
	if err := syscall.Mkfifo(path, 0o644); err != nil {
		t.Skipf("no named pipe here: %v", err)
	}
	// the end that reads first: without it the other cannot be opened
	// without waiting. Both stay open, so that what is written stays.
	for _, flag := range []int{os.O_RDONLY, os.O_WRONLY} {
		end, err := os.OpenFile(path, flag|syscall.O_NONBLOCK, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { end.Close() })
		if flag == os.O_WRONLY {
			// name, position, length, paragraph, offset, mark, size, time:
			// all the lines the reader asks for
			if _, err := end.WriteString(book + "\n0\n1\n0\n0\n\n0\n\n"); err != nil {
				t.Fatal(err)
			}
		}
	}
	return path
}

// A named pipe in the last-book file's place (#292), from the command line:
// a start without a book says what it is and that there is no book to open,
// a start with one opens it and says so after the UI, and -paths names it.
//
// Goes red if the run reads the pipe (the book named in it is shown, and
// nothing said), or if one of the three does not say what it is.
func TestRunLastBookNamedPipe(t *testing.T) {
	said := func(path string) string {
		return "termreader: " + path + ": cannot read the last opened book: it is a named pipe, not a file\n"
	}

	t.Run("without a book", func(t *testing.T) {
		dir := t.TempDir()
		path := lastBookPipe(t, dir, sampleBook(t, t.TempDir()))
		code, stdout, stderr, ui := runToBuffers(t, "-config-dir", dir)
		want := said(path) + "termreader: no book to open\n\n" + usageText
		if code != exitUsage || stdout != "" || stderr != want || ui.started {
			t.Errorf("exit code %d, UI started %v, standard output %q, standard error %q; want %d, no UI, nothing, %q",
				code, ui.started, stdout, stderr, exitUsage, want)
		}
	})

	t.Run("with a book", func(t *testing.T) {
		dir := t.TempDir()
		other := testsupport.WriteFile(t, filepath.Join(t.TempDir(), "other.fb2"), testsupport.SampleFB2())
		path := lastBookPipe(t, dir, sampleBook(t, t.TempDir()))
		code, stdout, stderr, ui := runToBuffers(t, "-config-dir", dir, other)
		if code != 0 || stdout != "" || stderr != said(path) || !ui.started {
			t.Errorf("exit code %d, UI started %v, standard output %q, standard error %q; want 0, the UI, nothing, %q",
				code, ui.started, stdout, stderr, said(path))
		}
	})

	t.Run("-paths", func(t *testing.T) {
		dir := t.TempDir()
		path := lastBookPipe(t, dir, sampleBook(t, t.TempDir()))
		code, stdout, stderr, _ := runToBuffers(t, "-config-dir", dir, "-paths")
		want := "\nlast opened book: " + path + " (a named pipe, which cannot be read as the last opened book)\n"
		if code != 0 || !strings.Contains(stdout, want) || stderr != "" {
			t.Errorf("exit code %d, standard output %q, standard error %q; want 0, %q in it, nothing", code, stdout, stderr, want)
		}
	})
}
