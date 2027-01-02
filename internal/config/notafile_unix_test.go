//go:build unix

package config

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/harleypig/termreader/internal/common"
)

// within runs f, and fails the test if it waits on the named pipe.
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		f()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatalf("%s is waiting on the named pipe", what)
	}
}

// mustPipe makes a named pipe at path, and a writer for it at the end of
// the test, so that a read waiting on it ends.
func mustPipe(t *testing.T, path string) {
	t.Helper()
	if err := syscall.Mkfifo(path, 0o644); err != nil {
		t.Skipf("no named pipe here: %v", err)
	}
	t.Cleanup(func() {
		if w, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			w.Close()
		}
	})
}

// A named pipe in the settings file's place is refused, not read (#160):
// opening it waits for a writer that never comes, so the start, the
// settings screen and a save each hung. Each now says what it is, and the
// start counts the settings as unread.
//
// Goes red, by its time limit, if any of the three opens the pipe, or if
// the start's message does not name a named pipe.
func TestSettingsFileNamedPipe(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, common.CONFIGFILE)
	mustPipe(t, path)

	var conf *Config
	var err error
	within(t, "the start", func() { conf, err = InitConfigIn(dir) })
	if err != nil {
		t.Fatal(err)
	}
	want := "cannot read the settings: it is a named pipe, not a file"
	if p := conf.Problems(); len(p) != 1 || p[0].Text != want || !conf.SettingsUnread() {
		t.Errorf("problems %v, unread %v; want %q and unread", p, conf.SettingsUnread(), want)
	}

	within(t, "the settings screen", func() { conf.Settings() })

	within(t, "a save", func() { _, _, err = conf.SaveSettings([]Change{{"justify", "on"}}) })
	if err == nil || !strings.Contains(err.Error(), "it is a named pipe, not a file") {
		t.Errorf("save: %v, want it refused as a named pipe", err)
	}
}

// The same in the place of the last opened book (#292): the start is not
// kept waiting, reads no last book, and says why.
//
// Goes red, by its time limit, if the pipe is opened, or if the message
// does not name a named pipe.
func TestLastFileNamedPipe(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, common.LASTFILE)
	mustPipe(t, path)
	conf, err := InitConfigIn(dir)
	if err != nil {
		t.Fatal(err)
	}

	var last LastFileInfo
	within(t, "the read of the last book", func() { last = conf.ReadLastFileInfo() })
	if last.File != "" {
		t.Errorf("last book %+v, want none", last)
	}
	want := path + ": cannot read the last opened book: it is a named pipe, not a file"
	if p := conf.Problems(); len(p) != 1 || p[0].String() != want || conf.SettingsUnread() {
		t.Errorf("problems %v, unread %v; want %q and the settings read", p, conf.SettingsUnread(), want)
	}
}
