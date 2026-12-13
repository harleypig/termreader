package app

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// sampleBook is the path of the sample book, which TestMain writes before
// the tests run and removes after them: one file for every test, as a kept
// file was, so a test that opens it twice opens the same path.
var sampleBook string

// TestMain writes the sample book into a directory of its own and removes
// that directory when the tests are done, so a run leaves the temporary
// directory as it found it.
func TestMain(m *testing.M) {
	os.Exit(runWithSample(m))
}

func runWithSample(m *testing.M) int {
	dir, err := os.MkdirTemp("", "termreader-app-sample-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "sample book:", err)
		return 1
	}
	defer os.RemoveAll(dir)

	sampleBook = filepath.Join(dir, "sample.fb2")
	if err := os.WriteFile(sampleBook, testsupport.SampleFB2(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "sample book:", err)
		return 1
	}
	return m.Run()
}
