package fb2text

import (
	"runtime"
	"strconv"
	"testing"
	"unsafe"
)

// The table of looks holds each look once: its index finds a look by a
// hash, not by a second copy of it (#190, step 3's list). Interning a look
// again gives its number, and a look past MaxStyles still gets 0.
//
// Falsifier: the index keyed by the look itself, which keeps every look a
// second time, about a kilobyte each: the heap then holds more than the
// table's own array by that much.
func TestStylesHoldEachLookOnce(t *testing.T) {
	const n = 2000
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	table := NewStyles()
	for i := range n {
		if got := table.Intern(Style{Color: "#" + strconv.Itoa(100000+i)}); got != i+1 {
			t.Fatalf("look %d numbered %d", i, got)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	held := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	array := int64(cap(table.Table)) * int64(unsafe.Sizeof(Style{}))
	// the index's own entries, the origins and the colours' text are a few
	// dozen bytes a look
	if held > array+n*200 {
		t.Errorf("the table holds %d bytes for %d looks, its array %d", held, n, array)
	}
	if got := table.Intern(Style{Color: "#100007"}); got != 8 {
		t.Errorf("a look interned again numbered %d, want 8", got)
	}
	if got := table.Intern(Style{}); got != 0 {
		t.Errorf("the empty look numbered %d", got)
	}
	runtime.KeepAlive(table)
}
