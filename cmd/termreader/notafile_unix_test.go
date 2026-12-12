//go:build unix

package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A named pipe in the settings file's place (#160): -paths and
// -write-config say what it is and end, where the start's read of the
// settings waited on the pipe for a writer that never comes.
//
// Goes red, by its time limit, if the run opens the pipe, or if -paths or
// -write-config does not name it.
func TestRunPathsNamedPipe(t *testing.T) {
	confDir := t.TempDir()
	path := filepath.Join(confDir, "termreader.conf")
	if err := syscall.Mkfifo(path, 0o644); err != nil {
		t.Skipf("no named pipe here: %v", err)
	}
	// a writer for the pipe at the end, so that a read waiting on it ends
	t.Cleanup(func() {
		if w, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			w.Close()
		}
	})

	type result struct {
		code           int
		stdout, stderr string
	}
	done := make(chan result, 1)
	go func() {
		code, stdout, stderr, _ := runToBuffers(t, "-config-dir", confDir, "-paths")
		done <- result{code, stdout, stderr}
	}()
	var got result
	select {
	case got = <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("-paths is waiting on the named pipe")
	}

	want := "settings file:    " + path + " (a named pipe, which cannot be read as the settings)\n"
	if got.code != 0 || !strings.HasPrefix(got.stdout, want) || got.stderr != "" {
		t.Errorf("-paths: exit code %d, standard output %q, standard error %q; want 0, %q first, nothing",
			got.code, got.stdout, got.stderr, want)
	}

	go func() {
		code, stdout, stderr, _ := runToBuffers(t, "-config-dir", confDir, "-write-config")
		done <- result{code, stdout, stderr}
	}()
	select {
	case got = <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("-write-config is waiting on the named pipe")
	}
	want = "termreader: the settings file " + path + " is a named pipe; it is left as it is\n"
	if got.code != exitError || got.stdout != "" || !strings.HasSuffix(got.stderr, want) {
		t.Errorf("-write-config: exit code %d, standard output %q, standard error %q; want %d, nothing, %q last",
			got.code, got.stdout, got.stderr, exitError, want)
	}
}
