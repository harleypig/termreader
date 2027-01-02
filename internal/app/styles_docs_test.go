package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	fbutils "github.com/harleypig/termreader/internal/fb2text"
)

// The settings file's example and the README name the bounds at which the
// hidden part of readerBookStyles takes a block for one placed off the page,
// as the program has them (#292). A block a little nearer is on the page.
//
// Goes red if fbutils.Style.OffPage takes another bound or position than
// the two documents name, or if either leaves one out.
func TestDocsNameTheOffPageBounds(t *testing.T) {
	left := func(position string, n float64, unit string) *fbutils.Style {
		return &fbutils.Style{Position: position, Left: fbutils.Length{Num: -n, Unit: unit, Said: true}}
	}
	for _, position := range []string{"absolute", "fixed"} {
		for unit, n := range map[string]float64{"em": 50, "px": 800, "pt": 600, "%": 100} {
			if !left(position, n, unit).OffPage() || left(position, n-1, unit).OffPage() {
				t.Errorf("%s, %v%s to the left is not the bound", position, n, unit)
			}
		}
	}

	for name, want := range map[string]string{
		"termreader.conf.example": "(position: absolute or fixed, and left at least 50em, 800px, 600pt or 100% to the left",
		"README.md":               "(`position: absolute` or `fixed` and `left` at least 50em, 800px, 600pt or the whole width to the left",
	} {
		data, err := os.ReadFile(filepath.Join("..", "..", name))
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Join(strings.Fields(strings.ReplaceAll(string(data), "\n##", "\n")), " ")
		if !strings.Contains(text, want) {
			t.Errorf("%s does not say %q", name, want)
		}
	}
}

// The README says what the reader takes of a book's stylesheets once, in
// the entry of readerBookStyles, and points there from the two other places
// that speak of it (#292): a list in each went stale on its own.
//
// Goes red if the entry stops saying what is not shown, or if one of the
// other two lists what is taken again or no longer points at the entry.
func TestReadmeSaysOnceWhatIsTakenOfStylesheets(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	lineOf := func(begins string) string {
		for line := range strings.Lines(string(data)) {
			if strings.HasPrefix(line, begins) {
				return line
			}
		}
		t.Fatalf("no line begins %q", begins)
		return ""
	}

	if entry := lineOf("* **readerBookStyles** - "); !strings.Contains(entry, "overline, sizes and the colours themselves are not shown") {
		t.Error("the entry of readerBookStyles does not say what is not shown")
	}
	for _, begins := range []string{"* Of an EPUB book only the text is shown", "* `-styles` prints, on standard output"} {
		line := lineOf(begins)
		if !strings.Contains(line, "**readerBookStyles** below") {
			t.Errorf("%q does not point at readerBookStyles", begins)
		}
		for _, listed := range []string{"overline", "boxes", "scene break", "where paragraphs stand"} {
			if strings.Contains(strings.ToLower(line), listed) {
				t.Errorf("%q lists what is taken: %q", begins, listed)
			}
		}
	}
}
