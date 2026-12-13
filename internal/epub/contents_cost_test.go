package epub

import (
	"archive/zip"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/harleypig/termreader/internal/testsupport"
)

// The table of contents of a deep navigation document is read in time and
// memory that grow with its length, each step measured alone (#160).
//
// TestContentsEPUBNavInSpineOfThousands times the whole book, and there the
// text the navigation document is read as takes most of the time: work in
// the table that is quadratic but cheap per step (walking up the parent
// entries of each entry, or copying the list of open items for each one)
// stays under testsupport.LinearBound at every size tried (#214). So each
// step is measured here without the rest of the book, by the measure that
// sees what it could do wrong:
//
//   - parseNav by the bytes it allocates. They do not depend on the
//     machine, and a copy of the open items for each entry allocates the
//     square of the depth. Work that allocates nothing it does not see.
//   - place by its time on a nested table against a flat one as long.
//     Walking up the parents allocates nothing, so only the time sees it,
//     and the two tables differ in nothing but what the walk would cost.
//
// A count of operations kept in the code was the other way, and it cannot
// see either break: a counter counts the steps it was put in, and each
// break is a new loop with no counter in it.

// deepNav returns a navigation document whose n entries are each inside
// the one before it, the shape whose open items and parents are as many
// as its entries.
func deepNav(n int) []byte {
	var b strings.Builder
	for k := range n {
		fmt.Fprintf(&b, `<li><a href="c.xhtml#x%d">Entry %d</a><ol>`, k, k)
	}
	b.WriteString(strings.Repeat("</ol></li>", n))
	return []byte(testsupport.XHTML("Contents", `<nav epub:type="toc"><ol>`+b.String()+`</ol></nav>`))
}

// navAllocationBound is the most four times the depth may allocate,
// against the bytes for one time the depth. The real code allocates 4.4 to
// 4.8 times as much at depths of 1,000 to 32,000 (the slices it appends to
// grow in steps, so the ratio is not 4 exactly); copying the open items for
// each entry allocates 14.7 to 15.6 times as much at the same depths.
const navAllocationBound = 8

// Copying the list of open items for each entry (items = append(
// slices.Clone(items), …)) turns this red: 15.6 times as much at a depth
// of 2,000. Seen red with that break and green without it.
func TestContentsNavAllocatesItsDepth(t *testing.T) {
	file := &zip.File{}
	resolve := func(string) (*zip.File, string) { return file, "" }
	allocated := func(n int) uint64 {
		data := deepNav(n)
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		links := parseNav(data, resolve)
		runtime.ReadMemStats(&after)
		// the document was read whole and as nested as it is, so the bytes
		// are those of the work this test is about
		if len(links) != n {
			t.Fatalf("depth %d: %d entries", n, len(links))
		}
		if last := links[n-1]; last.parent != n-2 || last.title != fmt.Sprintf("Entry %d", n-1) {
			t.Fatalf("depth %d: the last entry %+v", n, last)
		}
		return after.TotalAlloc - before.TotalAlloc
	}
	const n = 2000
	small, large := allocated(n), allocated(4*n)
	t.Logf("depth %d: %d bytes, depth %d: %d bytes", n, small, 4*n, large)
	if growth := float64(large) / float64(small); growth > navAllocationBound {
		t.Errorf("four times the depth allocated %.1f times as much, want at most %d", growth, navAllocationBound)
	}
}

// placeRuns is how many times a timed run places the table: once takes
// about 0.07 ms for 2,000 entries, too short to time alone.
const placeRuns = 50

// placeDepthBound is the most the deep table may take against the flat one
// of as many entries. The real code does the same for each entry either
// way and takes 0.9 to 1.3 times as long, with the race detector too;
// walking up the parents takes 55 to 75 times as long at 2,000 entries
// (115 with the race detector), as the walk is a thousand steps for each
// entry on average.
const placeDepthBound = 3

// Walking up the parent entries of each entry to count the kept ones
// turns this red. Seen red with that break and green without it.
//
// It compares two tables of as many entries, one each inside the one
// before it and one flat, rather than a table and one four times as long:
// timed alone at 2,000 and 8,000 entries, place itself takes 5 to 8.9
// times as long for four times the entries, from run to run, too near
// testsupport.LinearBound to tell from a break (#214 found the same of
// parseNav and place together). The cost of the depth is what the walk adds, and the two tables
// differ in nothing else. What this does not see is work that grows with
// the square of the entries whatever their depth.
func TestContentsPlaceTakesItsDepth(t *testing.T) {
	table := func(n int, nested bool) (*contents, []tocLink) {
		file := &zip.File{}
		c := &contents{starts: map[*zip.File]int{file: 0}}
		links := make([]tocLink, n)
		for i := range links {
			links[i] = tocLink{title: "Entry", parent: -1, file: file}
			if nested {
				links[i].parent = i - 1
			}
		}
		return c, links
	}
	const n = 2000
	deep, deepLinks := table(n, true)
	flat, flatLinks := table(n, false)
	// every entry is found, so each deep one is one deeper than the one
	// before: the depth is what the parents give, read through all of them
	for _, want := range []struct {
		c     *contents
		links []tocLink
		depth int
	}{{deep, deepLinks, n}, {flat, flatLinks, 1}} {
		toc := want.c.place(want.links)
		if len(toc) != n {
			t.Fatalf("%d entries placed, want %d", len(toc), n)
		}
		if got := toc[n-1].Depth; got != want.depth {
			t.Fatalf("the last entry at depth %d, want %d", got, want.depth)
		}
	}

	// the better of five runs each, taken in turn, so that a pause of the
	// runtime or the machine lands on one run and not on one of the tables
	timed := func(c *contents, links []tocLink) time.Duration {
		runtime.GC()
		start := time.Now()
		for range placeRuns {
			_ = c.place(links)
		}
		return time.Since(start)
	}
	var deepTook, flatTook time.Duration
	for i := range 5 {
		d, f := timed(deep, deepLinks), timed(flat, flatLinks)
		if i == 0 || d < deepTook {
			deepTook = d
		}
		if i == 0 || f < flatTook {
			flatTook = f
		}
	}
	t.Logf("%d entries nested: %v, flat: %v", n, deepTook, flatTook)
	if ratio := float64(deepTook) / float64(max(flatTook, time.Microsecond)); ratio > placeDepthBound {
		t.Errorf("the nested table took %.1f times as long as the flat one, want at most %d", ratio, placeDepthBound)
	}
}
