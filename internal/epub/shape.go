package epub

import (
	"bytes"
	"maps"

	"golang.org/x/net/html"
)

// What follows an element (#190): :last-child, :empty, :has() and the like
// ask about elements the converter has not read when the element opens.
// So where a document's selectors ask, the form counts the document's
// elements ahead of reading it: one more pass of the tokenizer over the
// document, opening and closing elements as the converter does (start and
// end in html.go), which keeps each element's subject and where its
// elements end. The converter then takes each element's subject from it,
// by its number in the document; one whose name is not the one counted
// there (the two ways of reading disagree) is matched without it, and the
// form says so. A document whose selectors ask for none of it is read once,
// as before.
//
// :has() is answered for the whole document at once, the first time an
// element asks, each relative selector in one pass over the elements; each
// element tried counts as work of matching (maxStyleWork).

// maxShapeScans is how many times a document's elements are counted ahead:
// again when a stylesheet read later names attributes the count did not
// keep. Past it, what follows an element is not known in that document.
const maxShapeScans = 4

// maxMemoHas is how many relative selectors of :has() a document's
// selectors may name for the memo of looks to key an element by them;
// past it, looks are not remembered in that document.
const maxMemoHas = 64

// docShape is what was counted of a document ahead: each element's subject
// by its number, the number of the element around it (-1 for none), and
// that of its last element (itself for one with none); keep is the
// attributes kept of each, and has which elements have each relative
// selector of :has() asked so far, a bit an element (nil where the work
// ran out). cost counts work of matching.
type docShape struct {
	subs   []*subject
	parent []int32
	end    []int32
	keep   map[string]bool
	has    map[*hasArg][]uint64
	cost   func(int) bool
}

// shapeOpen is an element open in the count: its name, whether it skips
// what is in it, its number (-1 for one inside skipped content, which
// selectors never see), and what it knows of the elements in it.
type shapeOpen struct {
	name string
	skip bool
	ord  int32
	kids sibling
}

// scanShape counts the elements of a document as the converter opens and
// closes them, keeping of each the attributes keep names.
func scanShape(data []byte, keep map[string]bool) *docShape {
	sh := &docShape{keep: maps.Clone(keep)}
	var stack []shapeOpen
	var top sibling
	open := map[string]int{}
	skip := 0

	pop := func() {
		e := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		open[e.name]--
		if e.skip {
			skip--
		}
		if e.ord >= 0 {
			sh.end[e.ord] = int32(len(sh.subs) - 1)
		}
	}
	closeTo := func(name string) {
		for {
			was := stack[len(stack)-1].name
			pop()
			if was == name {
				return
			}
		}
	}
	// text or an element in the innermost element selectors see: it is
	// not empty
	holds := func() {
		for i := len(stack) - 1; i >= 0; i-- {
			if stack[i].ord >= 0 {
				sh.subs[stack[i].ord].empty = false
				return
			}
		}
	}
	push := func(name string, skips bool, ord int32) {
		stack = append(stack, shapeOpen{name: name, skip: skips, ord: ord})
		open[name]++
	}
	start := func(name string, attrs map[string]string, selfClosing bool) {
		if name == "body" && open["head"] > 0 {
			closeTo("head")
		}
		if skip > 0 {
			holds()
			if !selfClosing && !voidTags[name] {
				push(name, false, -1)
			}
			return
		}
		if blockTags[name] && open["p"] > 0 {
			closeTo("p")
		}
		holds()
		in, parent := &top, int32(-1)
		if n := len(stack); n > 0 {
			in, parent = &stack[n-1].kids, stack[n-1].ord
		}
		s := newSubject(name, attrs, in, len(stack) == 0, true)
		ord := int32(len(sh.subs))
		s.ord, s.empty, s.shape = ord, true, sh
		sh.subs, sh.parent, sh.end = append(sh.subs, s), append(sh.parent, parent), append(sh.end, ord)
		if name == "br" || name == "hr" || selfClosing || voidTags[name] {
			return
		}
		skips := skipTags[name] || isHidden(name, attrs)
		push(name, skips, ord)
		if skips {
			skip++
		}
	}

	z := html.NewTokenizer(bytes.NewReader(data))
	z.AllowCDATA(true)
	for {
		switch z.Next() {
		case html.ErrorToken:
			for len(stack) > 0 {
				pop()
			}
			sh.count()
			return sh
		case html.TextToken:
			if len(z.Text()) > 0 {
				holds()
			}
		case html.StartTagToken:
			name, attrs := tagOf(z, true, keep)
			start(name, attrs, false)
		case html.SelfClosingTagToken:
			name, attrs := tagOf(z, true, keep)
			z.NextIsNotRawText()
			start(name, attrs, true)
		case html.EndTagToken:
			raw, _ := z.TagName()
			if name := localName(raw); open[name] > 0 {
				closeTo(name)
			}
		}
	}
}

// count gives each element its place counted from the last element of
// its parent, and from the last of its name.
func (sh *docShape) count() {
	var kids []int32
	types := map[string]int32{}
	siblings := func(first, last int32) {
		kids = kids[:0]
		for k := first; k <= last; k = sh.end[k] + 1 {
			kids = append(kids, k)
		}
		clear(types)
		for i := len(kids) - 1; i >= 0; i-- {
			s := sh.subs[kids[i]]
			s.fromEnd = int32(len(kids) - i)
			types[s.name]++
			s.typeFromEnd = types[s.name]
		}
	}
	n := int32(len(sh.subs))
	if n > 0 {
		siblings(0, n-1)
	}
	for k := range n {
		if sh.end[k] > k {
			siblings(k+1, sh.end[k])
		}
	}
}

// hasAt tells whether the element numbered ord has the relative selector
// a of :has(); false where the work of matching ran out.
func (sh *docShape) hasAt(a *hasArg, ord int32) bool {
	bits, done := sh.has[a]
	if !done {
		bits = sh.findHas(a)
		if sh.has == nil {
			sh.has = map[*hasArg][]uint64{}
		}
		sh.has[a] = bits
	}
	return bits != nil && ord >= 0 && int(ord)/64 < len(bits) && bits[ord/64]&(1<<(ord%64)) != 0
}

// findHas returns which elements have the relative selector a, a bit an
// element, in one pass over them; nil where the work ran out.
func (sh *docShape) findHas(a *hasArg) []uint64 {
	n := int32(len(sh.subs))
	bits := make([]uint64, (n+63)/64)
	get := func(k int32) bool { return bits[k/64]&(1<<(k%64)) != 0 }
	set := func(k int32) { bits[k/64] |= 1 << (k % 64) }
	spent := false
	match := func(k int32) bool {
		if spent || !sh.cost(a.c.cost) {
			spent = true
			return false
		}
		return a.c.matches(sh.subs[k])
	}
	// the element right after k, -1 for none
	next := func(k int32) int32 {
		if nx := sh.end[k] + 1; nx < n && sh.parent[nx] == sh.parent[k] {
			return nx
		}
		return -1
	}

	switch a.comb {
	case '>':
		for k := range n {
			if p := sh.parent[k]; p >= 0 && match(k) {
				set(p)
			}
		}
	case '+':
		for k := range n {
			if nx := next(k); nx >= 0 && match(nx) {
				set(k)
			}
		}
	case '~':
		// from the last element back, so that what follows k is known
		for k := n - 1; k >= 0; k-- {
			if nx := next(k); nx >= 0 && (get(nx) || match(nx)) {
				set(k)
			}
		}
	default:
		// every element in k comes after it, so is done before it
		for k := n - 1; k >= 0; k-- {
			if p := sh.parent[k]; p >= 0 && (get(k) || match(k)) {
				set(p)
			}
		}
	}
	if spent {
		return nil
	}
	return bits
}
