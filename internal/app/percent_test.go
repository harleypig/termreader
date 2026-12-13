package app

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"testing"

	"github.com/harleypig/termreader/internal/common"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// Going to a percentage of the book (issue #283): what is taken as a
// percentage, the line it goes to, and that line in a book as the reader
// formats it, FB2 and EPUB.

// What is typed is a percentage when it is digits with at most one decimal
// point, from 0 to 100; everything else is refused, with the reason.
//
// Goes red if a sign, an exponent or a fraction that big.Rat reads is
// taken, if a number above 100 is, or if an empty line is not refused.
func TestParsePercent(t *testing.T) {
	for typed, want := range map[string]string{
		"0": "0", "100": "100", "37": "37", "37.5": "75/2", ".5": "1/2", "50.": "50",
		"007": "7", " 42 ": "42", "100.0": "100", "99.99": "9999/100",
	} {
		got, err := parsePercent(typed)
		if err != nil || got.RatString() != want {
			t.Errorf("parsePercent(%q) = %v, %v; want %s", typed, got, err, want)
		}
	}

	for typed, reason := range map[string]error{
		"": ErrNoPercent, "  ": ErrNoPercent,
		"abc": ErrNotPercent, ".": ErrNotPercent, "1.2.3": ErrNotPercent, "-5": ErrNotPercent,
		"+5": ErrNotPercent, "1e2": ErrNotPercent, "1/2": ErrNotPercent, "50%": ErrNotPercent,
		"3,5": ErrNotPercent, "١٢": ErrNotPercent,
		"101": ErrPercentTooLarge, "100.01": ErrPercentTooLarge, "99999999999999999999": ErrPercentTooLarge,
	} {
		_, err := parsePercent(typed)
		var refused *PercentError
		if !errors.Is(err, reason) || !errors.As(err, &refused) {
			t.Errorf("parsePercent(%q) = %v, want %v", typed, err, reason)
		}
	}
}

// The line a percentage goes to is the first one whose percent, as the
// line at the top shows it (common.PercentRead), is that percentage or
// more: the line before it shows less. 0 is the first line and 100 the
// last. Every whole percentage of books of many lengths, and a few
// fractions.
//
// Goes red if the line is one too far or one short (the figure would then
// be one above the percentage, or below it), or if 0 or 100 goes outside
// the book.
func TestPercentLine(t *testing.T) {
	for _, total := range []int{1, 2, 3, 7, 99, 100, 101, 120, 333, 1000, 12345} {
		for _, p := range []string{"0", "0.5", "1", "12.5", "33.3", "50", "66.67", "99", "99.5", "100"} {
			percent, _ := new(big.Rat).SetString(p)
			line := percentLine(percent, total)
			if line < 0 || line >= total {
				t.Fatalf("%s%% of %d lines is line %d, outside the book", p, total, line)
			}
			// the percent of a line, exactly: (line+1)*100/total
			shows := func(l int) *big.Rat { return big.NewRat(int64(l+1)*100, int64(total)) }
			if line > 0 && shows(line).Cmp(percent) < 0 {
				t.Errorf("%s%% of %d lines is line %d, which is only at %s%%", p, total, line, shows(line).FloatString(2))
			}
			if line > 0 && shows(line-1).Cmp(percent) >= 0 {
				t.Errorf("%s%% of %d lines is line %d, but line %d is at %s%% already", p, total, line, line-1, shows(line-1).FloatString(2))
			}
		}
		for p := range 101 {
			line := percentLine(big.NewRat(int64(p), 1), total)
			if got := common.PercentRead(line, total); got < p || line > 0 && common.PercentRead(line-1, total) >= p {
				t.Errorf("%d%% of %d lines is line %d, which shows %d%%", p, total, line, got)
			}
		}
		if got := percentLine(big.NewRat(100, 1), total); got != total-1 {
			t.Errorf("100%% of %d lines is line %d, want the last, %d", total, got, total-1)
		}
	}
	if got := percentLine(big.NewRat(50, 1), 0); got != 0 {
		t.Errorf("50%% of a book without lines is line %d, want 0", got)
	}
}

// percentBook writes a book of three chapters of numbered paragraphs, as
// FB2 or as EPUB, and returns its path.
func percentBook(t *testing.T, format string) string {
	t.Helper()
	b := doeBook("Percent",
		testsupport.Section{Title: "Chapter 1", Paragraphs: numberedParagraphs("One", 50)},
		testsupport.Section{Title: "Chapter 2", Paragraphs: numberedParagraphs("Two", 50)},
		testsupport.Section{Title: "Chapter 3", Paragraphs: numberedParagraphs("Three", 50)},
	)
	if format == "epub" {
		return testsupport.TempFile(t, "percent.epub", testsupport.EPUB(t, b))
	}
	return fb2Book(t, "percent.fb2", b)
}

// In a book as the reader formats it, FB2 and EPUB, with space between
// paragraphs and without: PercentTarget goes to the line that shows the
// percentage typed, or the row of text after a row of space; it moves
// nothing itself; and what it refuses it refuses with the reason.
//
// Goes red if PercentTarget lands on a row of space, if the row it lands
// on shows less than the percentage typed, if it moves the place, or if it
// takes a number above 100.
func TestPercentTarget(t *testing.T) {
	for _, format := range []string{"fb2", "epub"} {
		for _, space := range []int{0, 1} {
			t.Run(fmt.Sprintf("%s/space %d", format, space), func(t *testing.T) {
				_, confDir := newTestSession(t)
				writeSettings(t, confDir, fmt.Sprintf("readerParagraphSpace = %d\n", space))
				s, _ := startAt(t, confDir, percentBook(t, format), false, 40)
				total := len(s.lines)
				if total < 100 {
					t.Fatalf("the book has %d lines; it needs more than 100 to test every percentage", total)
				}
				before := s.position
				spaceRow := s.spaceRow()

				for p := range 101 {
					line, err := s.PercentTarget(fmt.Sprint(p))
					if err != nil {
						t.Fatalf("%d%%: %v", p, err)
					}
					if got := common.PercentRead(line, total); got < p {
						t.Errorf("%d%% goes to line %d, which shows %d%%", p, line, got)
					}
					if spaceRow != nil && spaceRow(line) {
						t.Errorf("%d%% goes to line %d, a row of space", p, line)
					}
					if space == 0 && line > 0 && common.PercentRead(line-1, total) >= p {
						t.Errorf("%d%% goes to line %d, but line %d shows it already", p, line, line-1)
					}
				}
				if s.position != before {
					t.Errorf("PercentTarget moved the place from %d to %d", before, s.position)
				}

				if _, err := s.PercentTarget("101"); !errors.Is(err, ErrPercentTooLarge) {
					t.Errorf("101 gives %v, want it refused as more than 100%%", err)
				}
				if _, err := s.PercentTarget("x"); !errors.Is(err, ErrNotPercent) {
					t.Errorf("x gives %v, want it refused as not a percentage", err)
				}
			})
		}
	}
}

// In books with boxes, hidden blocks, a border at one side and nesting,
// with space between paragraphs, narrow and wide: every whole percentage
// goes to the first row of text that shows it, so a box's frame or a
// hidden block counts as the rows the reader shows of it, and nothing
// more.
//
// Goes red if a percentage lands on a row of space, past a row of text
// that already shows it, or on a row that shows less.
func TestPercentTargetInBooksWithBoxesAndHiddenBlocks(t *testing.T) {
	for _, kind := range []string{"epub-style-example", "epub-hidden", "epub-layout-rule", "fb2-nested"} {
		for _, width := range []int{25, 78} {
			t.Run(fmt.Sprintf("%s/%d", kind, width), func(t *testing.T) {
				built := testsupport.BuildKind(t, kind)
				_, confDir := newTestSession(t)
				writeSettings(t, confDir, "readerParagraphSpace = 1\n")
				s, _ := startAt(t, confDir, testsupport.TempFile(t, built.Name, built.Data), false, width)
				total := len(s.lines)
				space := s.spaceRow()
				text := func(l int) bool { return space == nil || !space(l) }
				if kind == "epub-style-example" && !slices.ContainsFunc(s.lines, func(r fbutils.Row) bool {
					return r.Frame == fbutils.FrameTop || r.Frame == fbutils.RuleAbove
				}) {
					t.Fatal("the book shows no box; it does not test what it should")
				}

				for p := range 101 {
					line, err := s.PercentTarget(fmt.Sprint(p))
					if err != nil {
						t.Fatalf("%d%%: %v", p, err)
					}
					if !text(line) {
						t.Errorf("%d%% goes to line %d of %d, a row of space", p, line, total)
					}
					if common.PercentRead(line, total) < p {
						t.Errorf("%d%% goes to line %d of %d, which shows %d%%", p, line, total, common.PercentRead(line, total))
					}
					for before := range line {
						if text(before) && common.PercentRead(before, total) >= p {
							t.Errorf("%d%% goes to line %d of %d, past line %d, which shows it already", p, line, total, before)
							break
						}
					}
				}
			})
		}
	}
}
