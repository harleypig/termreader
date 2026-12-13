//go:build terminal

package termtest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// Another voice in a real terminal (#191, step 4 of #190): five voices of
// an EPUB book (a colour, a face, a background, two more colours) and of an
// FB2 book (five named styles), drawn in the spare looks in the order they
// come: cyan, magenta, green, and green for the fourth and the fifth; with
// the looks part of readerBookStyles off, in the colour of the text.

// fgOf returns the colours of the text of the characters of the first
// place text is on the screen.
func fgOf(screen [][]readerCell, text string) ([]int, bool) {
	want := []rune(text)
	for _, line := range screen {
		for x := 0; x+len(want) <= len(line); x++ {
			match := true
			for k, r := range want {
				if line[x+k].Char != r {
					match = false
					break
				}
			}
			if !match {
				continue
			}
			fg := make([]int, len(want))
			for k := range want {
				fg[k] = line[x+k].Fg
			}
			return fg, true
		}
	}
	return nil, false
}

// Goes red if a voice is not drawn in its spare look, a voice past the
// third is not drawn in the third, a voice is drawn with the looks part
// off, or the ordinary text takes a colour.
func TestReaderVoices(t *testing.T) {
	const cyan, magenta, green, text = 36, 35, 32, 39
	for _, c := range []struct{ kind, file string }{{"epub-voices", "voices.epub"}, {"fb2-voices", "voices.fb2"}} {
		for _, conf := range []string{"", "readerBookStyles = boxes layout hidden\n"} {
			what := c.kind + " with " + strings.TrimSpace(conf)
			dir := t.TempDir()
			if conf != "" {
				readerConf(t, dir, conf)
			}
			path := testsupport.WriteFile(t, filepath.Join(dir, c.file), testsupport.BuildKind(t, c.kind).Data)
			s := Start(t, Options{Cols: 80, Rows: 24, Dir: dir}, path)
			s.WaitFor("A fifth voice in blue.")
			screen := readerCells(s)

			want := []int{cyan, magenta, green, green, green}
			if conf != "" {
				want = []int{text, text, text, text, text}
			}
			for i, said := range testsupport.VoicesSaid {
				fg, ok := fgOf(screen, said)
				if !ok {
					t.Fatalf("%s: %q is not on the screen:\n%s", what, said, strings.Join(s.Screen(), "\n"))
				}
				for k, f := range fg {
					if f != want[i] {
						t.Errorf("%s: character %d of %q has the colour %d, want %d", what, k, said, f, want[i])
						break
					}
				}
			}
			if fg, ok := fgOf(screen, "Ordinary words, and "); !ok || fg[0] != text {
				t.Errorf("%s: the ordinary words %v", what, fg)
			}
			if fg, ok := fgOf(screen, testsupport.VoicesAgainSaid); !ok || fg[0] != want[0] {
				t.Errorf("%s: the first voice again %v, want %d", what, fg, want[0])
			}
		}
	}
}
