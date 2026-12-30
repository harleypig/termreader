package epub

import (
	"slices"
	"strconv"
	"strings"
)

// What the form reads of a selector (#190, steps 5 and 6; the rest of a
// stylesheet is css.go's). Compounds joined as descendants (" "), as a
// child (">"), as the element right after another ("+") or as one after
// another of the same parent ("~"). In a compound: an element or "*",
// classes, an id, attributes - there, or with a value matched by =, ~=,
// |=, ^=, $= or *=, and the i flag - in a namespace written as a prefix
// ("epub|type" is the attribute epub:type, "*|type" one of any prefix),
// and the pseudo-classes :first-child, :first-of-type, :nth-child(),
// :nth-of-type(), :root and :not() of compounds, told as an element opens,
// and :last-child, :only-child, :last-of-type, :only-of-type,
// :nth-last-child(), :nth-last-of-type(), :empty and :has(), which need
// what follows the element: the form counts the document's elements ahead
// of reading it (shape.go). :has() reads relative selectors of one
// compound: a descendant, a child (">"), the element right after ("+") or
// one after ("~"). Passed over, and counted: a pseudo-class of a reader's
// act (:hover), :has() of more than one compound, :nth-child(... of ...),
// and a selector that ends in a pseudo-element other than ::before and
// ::after (::first-line), which styles no element. A selector that ends
// in ::before or ::after (or :before, :after) is read for what it adds
// before or after the element (selector.gen).

// attrTest is an attribute a compound names: a namespace prefix ("" for
// none, "*" for any), a name in lower case, and how its value is matched.
type attrTest struct {
	ns, name string
	// op is 0 for an attribute that is there, else '=', '~', '|', '^', '$'
	// or '*'; fold tells that the value is matched in any letter case
	op   byte
	val  string
	fold bool
}

// The pseudo-classes the form reads (see the notes above).
const (
	pseudoFirstChild = iota + 1
	pseudoFirstType
	pseudoNthChild
	pseudoNthType
	pseudoRoot
	pseudoNot
	pseudoLastChild
	pseudoOnlyChild
	pseudoLastType
	pseudoOnlyType
	pseudoNthLastChild
	pseudoNthLastType
	pseudoEmpty
	pseudoHas
)

// pseudoTest is a pseudo-class of a compound: for :nth-child() and the
// like its a and b (an+b), for :not() the compounds it names, for :has()
// its relative selectors.
type pseudoTest struct {
	kind int
	a, b int
	not  []compound
	has  []*hasArg
}

// hasArg is a relative selector of :has(): the combinator before its one
// compound (' ', '>', '+' or '~') and the compound. A document's shape
// keeps which elements have it (docShape.hasAt).
type hasArg struct {
	comb byte
	c    compound
}

// What a document's elements must carry for its selectors to be matched,
// and what the memo of looks must key them by (formOpen).
const (
	// needAttrs: ids or attributes are named
	needAttrs = 1 << iota
	// needPrev: "+" after a compound that says nothing of a position
	needPrev
	// needFirst: :first-child
	needFirst
	// needAll: positions the memo cannot key by the element before it:
	// :nth-child(), :first-of-type and the like, "+" after "+" or after a
	// position, "~"
	needAll
	// needLast: :last-child or :only-child
	needLast
	// needEmpty: :empty
	needEmpty
	// needHas: :has()
	needHas
	// needFollow: what follows an element, counted ahead (shape.go)
	needFollow
)

// maxNotDepth is how deep :not() inside :not() is read; deeper is passed
// over, as a stylesheet is content from anywhere.
const maxNotDepth = 4

// selector is a selector the form reads: its compounds, the combinator
// between each two (' ', '>' or '+'), its specificity, what it needs
// (needAttrs and the rest) and the attributes it names.
type selector struct {
	parts []compound
	comb  []byte
	spec  int
	need  int
	attrs []string
	has   []*hasArg
	gen   byte
}

// What a selector styles: the element, or what is added before or after
// it (::before, ::after).
const (
	genNone byte = iota
	genBefore
	genAfter
	genOther
)

// parseSelector reads one selector of a list. ok is false for one of a
// kind the form does not read; styles is false, of such a one, where it
// ends in a pseudo-element and so styles no element. One that ends in
// ::before or ::after has gen set, and styles false.
func parseSelector(text string) (sel selector, ok, styles bool) {
	text = strings.TrimSpace(text)
	gen, rest := pseudoElement(text)
	switch gen {
	case genOther:
		return selector{}, false, false
	case genBefore, genAfter:
		sel, ok, _ = parseSelector(rest)
		if !ok || sel.gen != genNone {
			return selector{}, false, false
		}
		// a pseudo-element counts as an element
		sel.gen, sel.spec = gen, sel.spec+1
		return sel, true, false
	}
	p := selScan{s: text}
	for {
		c, good := p.compound(&sel, 0)
		if !good {
			return selector{}, false, true
		}
		sel.parts = append(sel.parts, c)
		space := p.spaces()
		if p.i == len(p.s) {
			break
		}
		comb := byte(' ')
		switch p.s[p.i] {
		case '>', '+', '~':
			comb = p.s[p.i]
			p.i++
			p.spaces()
		default:
			if !space {
				return selector{}, false, true
			}
		}
		if p.i == len(p.s) {
			return selector{}, false, true
		}
		sel.comb = append(sel.comb, comb)
	}
	for k, comb := range sel.comb {
		if comb == '~' {
			sel.need |= needAll
			continue
		}
		if comb != '+' {
			continue
		}
		if len(sel.parts[k].pseudos) > 0 || k > 0 && sel.comb[k-1] == '+' {
			sel.need |= needAll
		} else {
			sel.need |= needPrev
		}
	}
	for _, c := range sel.parts {
		sel.spec += c.spec
	}
	return sel, true, true
}

// splitSelectors splits a list of selectors at its commas, those inside
// quotes or parentheses (":not(a, b)") aside.
func splitSelectors(list string) []string {
	var out []string
	depth, start := 0, 0
	var quote byte
	for i := 0; i < len(list); i++ {
		c := list[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(':
			depth++
		case c == ')':
			depth = max(depth-1, 0)
		case c == ',' && depth == 0:
			out = append(out, list[start:i])
			start = i + 1
		}
	}
	return append(out, list[start:])
}

// isSelector tells whether CSS could read text as a selector, of whatever
// kind: compounds of names, attributes and pseudo-classes joined as
// parseSelector joins them, the names free to hold escapes, and what stands
// in brackets not looked into. It tells a selector the form does not read
// from text that is none.
func isSelector(text string) bool {
	p := selScan{s: strings.TrimSpace(text)}
	for {
		if !p.anyCompound() {
			return false
		}
		space := p.spaces()
		if p.i == len(p.s) {
			return true
		}
		if strings.IndexByte(">+~", p.s[p.i]) >= 0 {
			p.i++
			p.spaces()
		} else if !space {
			return false
		}
	}
}

// anyCompound steps over a compound for isSelector, and tells whether there
// was one.
func (p *selScan) anyCompound() bool {
	start := p.i
	next := func(c byte) bool {
		if p.i < len(p.s) && p.s[p.i] == c {
			p.i++
			return true
		}
		return false
	}

	element := next('*') || p.ident()
	if next('|') && !next('*') && !p.ident() {
		return false
	}
	for p.i < len(p.s) {
		ok := false
		switch {
		case next('.'), next('#'):
			ok = p.ident()
		case next('['):
			p.spaces()
			ok = p.i < len(p.s) && p.s[p.i] != ']' && p.inside(']')
		case next(':'):
			next(':')
			ok = p.ident() && (!next('(') || p.inside(')'))
		default:
			return element || p.i > start
		}
		if !ok {
			return false
		}
	}
	return p.i > start
}

// ident steps over a name that may hold escapes and does not begin with a
// digit, and tells whether there was one.
func (p *selScan) ident() bool {
	start := p.i
	if p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
		return false
	}
	for {
		p.name()
		if p.i+1 >= len(p.s) || p.s[p.i] != '\\' {
			return p.i > start
		}
		p.i += 2
	}
}

// inside steps past the bracket end that closes one just stepped over, and
// tells whether there is one; those in quotes or in brackets of the same
// kind aside.
func (p *selScan) inside(end byte) bool {
	depth := 0
	var quote byte
	for ; p.i < len(p.s); p.i++ {
		switch c := p.s[p.i]; {
		case c == '\\':
			p.i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(' && end == ')':
			depth++
		case c == end && depth > 0:
			depth--
		case c == end:
			p.i++
			return true
		}
	}
	return false
}

// pseudoElement tells which pseudo-element a selector ends in: genBefore
// or genAfter for ::before and ::after, genOther for another ("::name",
// or the two other CSS 2 wrote with one colon), genNone for none; rest is
// the selector without it.
func pseudoElement(text string) (gen byte, rest string) {
	start := strings.LastIndexAny(text, " >+~") + 1
	last := strings.ToLower(text[start:])
	for _, g := range []struct {
		name string
		gen  byte
	}{{"::before", genBefore}, {"::after", genAfter}, {":before", genBefore}, {":after", genAfter}} {
		if strings.HasSuffix(last, g.name) {
			return g.gen, text[:len(text)-len(g.name)]
		}
	}
	if strings.Contains(last, "::") || strings.HasSuffix(last, ":first-line") || strings.HasSuffix(last, ":first-letter") {
		return genOther, ""
	}
	return genNone, text
}

// selScan reads a selector from s, at i; inHas is true inside :has(),
// where :has() is not read, as CSS has it.
type selScan struct {
	s     string
	i     int
	inHas bool
}

// spaces steps over white space, and tells whether there was any.
func (p *selScan) spaces() bool {
	start := p.i
	for p.i < len(p.s) && strings.IndexByte(" \t\n\r\f", p.s[p.i]) >= 0 {
		p.i++
	}
	return p.i > start
}

// name reads a name: letters, digits, "-", "_" and anything not ASCII.
func (p *selScan) name() string {
	start := p.i
	for p.i < len(p.s) {
		r := p.s[p.i]
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r > 0x7f) {
			break
		}
		p.i++
	}
	return p.s[start:p.i]
}

// compound reads a compound, noting in sel what it needs and the
// attributes it names; depth is how deep in :not() it is.
func (p *selScan) compound(sel *selector, depth int) (compound, bool) {
	var c compound
	start := p.i
	if p.i < len(p.s) && p.s[p.i] == '*' {
		p.i++
	} else {
		c.element = strings.ToLower(p.name())
	}
	// a namespace prefix of an element is not matched: an element of an
	// XHTML document is in one namespace
	if p.i+1 < len(p.s) && p.s[p.i] == '|' && p.s[p.i+1] != '=' {
		p.i++
		if p.i < len(p.s) && p.s[p.i] == '*' {
			p.i++
			c.element = ""
		} else if c.element = strings.ToLower(p.name()); c.element == "" {
			return c, false
		}
	}
	if c.element != "" {
		c.spec = 1
	}
	c.cost = 1
loop:
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case '.':
			p.i++
			name := p.name()
			if name == "" {
				return c, false
			}
			c.classes = append(c.classes, name)
			c.spec += 256
		case '#':
			p.i++
			name := p.name()
			if name == "" || c.id != "" && c.id != name {
				return c, false
			}
			c.id = name
			c.spec += 1 << 16
			sel.need |= needAttrs
		case '[':
			p.i++
			t, ok := p.attr()
			if !ok {
				return c, false
			}
			c.attrs = append(c.attrs, t)
			c.spec += 256
			sel.need |= needAttrs
			if !slices.Contains(sel.attrs, t.name) {
				sel.attrs = append(sel.attrs, t.name)
			}
		case ':':
			p.i++
			t, ok := p.pseudo(sel, depth)
			if !ok {
				return c, false
			}
			c.pseudos = append(c.pseudos, t)
			switch t.kind {
			case pseudoNot:
				best := 0
				for _, n := range t.not {
					best = max(best, n.spec)
					c.cost += n.cost
				}
				c.spec += best
			case pseudoHas:
				best := 0
				for _, a := range t.has {
					best = max(best, a.c.spec)
				}
				c.spec += best
			default:
				c.spec += 256
			}
		default:
			break loop
		}
		c.cost++
	}
	return c, p.i > start
}

// attr reads an attribute test after its "[".
func (p *selScan) attr() (attrTest, bool) {
	var t attrTest
	p.spaces()
	switch {
	case strings.HasPrefix(p.s[p.i:], "*|"):
		t.ns = "*"
		p.i += 2
	case strings.HasPrefix(p.s[p.i:], "|") && !strings.HasPrefix(p.s[p.i:], "|="):
		p.i++
	}
	t.name = strings.ToLower(p.name())
	if p.i+1 < len(p.s) && p.s[p.i] == '|' && p.s[p.i+1] != '=' && t.ns == "" {
		p.i++
		t.ns, t.name = t.name, strings.ToLower(p.name())
	}
	if t.name == "" {
		return t, false
	}
	p.spaces()
	if p.i < len(p.s) && p.s[p.i] == ']' {
		p.i++
		return t, true
	}
	switch {
	case p.i < len(p.s) && p.s[p.i] == '=':
		t.op = '='
		p.i++
	case p.i+1 < len(p.s) && strings.IndexByte("~|^$*", p.s[p.i]) >= 0 && p.s[p.i+1] == '=':
		t.op = p.s[p.i]
		p.i += 2
	default:
		return t, false
	}
	p.spaces()
	if p.i >= len(p.s) {
		return t, false
	}
	if q := p.s[p.i]; q == '"' || q == '\'' {
		end := strings.IndexByte(p.s[p.i+1:], q)
		if end < 0 {
			return t, false
		}
		t.val = p.s[p.i+1 : p.i+1+end]
		p.i += end + 2
	} else if t.val = p.name(); t.val == "" {
		return t, false
	}
	p.spaces()
	if p.i < len(p.s) && (p.s[p.i] == 'i' || p.s[p.i] == 'I' || p.s[p.i] == 's' || p.s[p.i] == 'S') {
		t.fold = p.s[p.i] == 'i' || p.s[p.i] == 'I'
		p.i++
		p.spaces()
	}
	if p.i >= len(p.s) || p.s[p.i] != ']' {
		return t, false
	}
	p.i++
	if t.fold {
		t.val = strings.ToLower(t.val)
	}
	return t, true
}

// pseudo reads a pseudo-class after its ":".
func (p *selScan) pseudo(sel *selector, depth int) (pseudoTest, bool) {
	name := strings.ToLower(p.name())
	switch name {
	case "first-child":
		sel.need |= needFirst
		return pseudoTest{kind: pseudoFirstChild}, true
	case "first-of-type":
		sel.need |= needAll
		return pseudoTest{kind: pseudoFirstType}, true
	case "root":
		return pseudoTest{kind: pseudoRoot}, true
	case "last-child":
		sel.need |= needLast | needFollow
		return pseudoTest{kind: pseudoLastChild}, true
	case "only-child":
		sel.need |= needFirst | needLast | needFollow
		return pseudoTest{kind: pseudoOnlyChild}, true
	case "last-of-type", "only-of-type":
		sel.need |= needAll | needFollow
		if name == "last-of-type" {
			return pseudoTest{kind: pseudoLastType}, true
		}
		return pseudoTest{kind: pseudoOnlyType}, true
	case "empty":
		sel.need |= needEmpty | needFollow
		return pseudoTest{kind: pseudoEmpty}, true
	case "nth-child", "nth-of-type", "nth-last-child", "nth-last-of-type", "not":
	case "has":
		if p.inHas {
			return pseudoTest{}, false
		}
	default:
		return pseudoTest{}, false
	}
	arg, ok := p.argument()
	if !ok {
		return pseudoTest{}, false
	}
	switch name {
	case "not":
		if depth >= maxNotDepth {
			return pseudoTest{}, false
		}
		t := pseudoTest{kind: pseudoNot}
		for _, part := range splitSelectors(arg) {
			q := selScan{s: strings.TrimSpace(part), inHas: p.inHas}
			c, good := q.compound(sel, depth+1)
			if !good || q.i != len(q.s) {
				return pseudoTest{}, false
			}
			t.not = append(t.not, c)
		}
		return t, true
	case "has":
		return p.hasArgs(sel, arg, depth)
	}
	a, b, good := parseNth(arg)
	if !good {
		return pseudoTest{}, false
	}
	sel.need |= needAll
	kind := map[string]int{"nth-child": pseudoNthChild, "nth-of-type": pseudoNthType,
		"nth-last-child": pseudoNthLastChild, "nth-last-of-type": pseudoNthLastType}[name]
	if kind == pseudoNthLastChild || kind == pseudoNthLastType {
		sel.need |= needFollow
	}
	return pseudoTest{kind: kind, a: a, b: b}, true
}

// hasArgs reads the relative selectors of :has(): each one compound, with
// a combinator before it or none (a descendant). One of more compounds
// makes the whole selector one not read.
func (p *selScan) hasArgs(sel *selector, arg string, depth int) (pseudoTest, bool) {
	t := pseudoTest{kind: pseudoHas}
	for _, part := range splitSelectors(arg) {
		q := selScan{s: strings.TrimSpace(part), inHas: true}
		a := &hasArg{comb: ' '}
		if q.i < len(q.s) && strings.IndexByte(">+~", q.s[q.i]) >= 0 {
			a.comb = q.s[q.i]
			q.i++
			q.spaces()
		}
		c, good := q.compound(sel, depth+1)
		if !good || q.i != len(q.s) {
			return pseudoTest{}, false
		}
		a.c = c
		t.has = append(t.has, a)
		sel.has = append(sel.has, a)
	}
	sel.need |= needHas | needFollow
	return t, true
}

// argument reads what is inside the parentheses after a pseudo-class's
// name, to the one that closes it.
func (p *selScan) argument() (string, bool) {
	if p.i >= len(p.s) || p.s[p.i] != '(' {
		return "", false
	}
	depth := 0
	var quote byte
	for j := p.i; j < len(p.s); j++ {
		c := p.s[j]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				arg := p.s[p.i+1 : j]
				p.i = j + 1
				return arg, true
			}
		}
	}
	return "", false
}

// parseNth reads the an+b of :nth-child(): odd, even, a number, or a
// number of n and a number after it. "of" a selector is not read.
func parseNth(s string) (a, b int, ok bool) {
	s = strings.ToLower(strings.Join(strings.Fields(s), ""))
	switch s {
	case "odd":
		return 2, 1, true
	case "even":
		return 2, 0, true
	}
	n := strings.IndexByte(s, 'n')
	if n < 0 {
		b, err := strconv.Atoi(s)
		return 0, b, err == nil
	}
	switch s[:n] {
	case "", "+":
		a = 1
	case "-":
		a = -1
	default:
		var err error
		if a, err = strconv.Atoi(s[:n]); err != nil {
			return 0, 0, false
		}
	}
	if rest := s[n+1:]; rest != "" {
		if rest[0] != '+' && rest[0] != '-' {
			return 0, 0, false
		}
		var err error
		if b, err = strconv.Atoi(rest); err != nil {
			return 0, 0, false
		}
	}
	return a, b, true
}

// nthMatches tells whether the place n, counted from 1, is one of an+b
// for some n of 0 or more.
func nthMatches(a, b, n int) bool {
	if a == 0 {
		return n == b
	}
	d := n - b
	return d%a == 0 && d/a >= 0
}

// subject is an element as selectors see it: its name, classes, id and the
// attributes the document's selectors name, as written; its place among
// the elements of its parent, counted from 1, and among those of its
// name; and the element right before it. Where the document's selectors
// need what follows an element (shape.go), it knows its place counted
// from the last element of its parent (fromEnd) and from the last of its
// name (typeFromEnd), 0 where that was not counted, and whether it holds
// nothing (empty); ord is its number in the document, and shape what was
// counted of the document, nil where nothing was.
type subject struct {
	name        string
	classes     classSet
	rawClass    string
	id          string
	attrs       []attrValue
	index       int32
	ofType      int32
	prev        *subject
	root        bool
	fromEnd     int32
	typeFromEnd int32
	empty       bool
	ord         int32
	shape       *docShape
}

// attrValue is an attribute of an element: its name as the document
// writes it ("epub:type") and its value.
type attrValue struct {
	key, val string
}

// sibling is what an open element, or the document, knows of the elements
// in it so far: how many, the last, and how many of each name where the
// selectors ask.
type sibling struct {
	count  int32
	last   *subject
	ofType map[string]int32
}

// formAttr is the prefix of the attributes tagOf keeps as written for the
// selectors of the form.
const formAttr = "form@"

// newSubject makes the subject of an element opening in an element that
// has had in so far, its attributes as tagOf gives them.
func newSubject(name string, attrs map[string]string, in *sibling, root, types bool) *subject {
	s := &subject{name: name, rawClass: attrs["form-class"], id: attrs["id"], root: root}
	s.classes = newClassSet(s.rawClass)
	for k, v := range attrs {
		if strings.HasPrefix(k, formAttr) {
			s.attrs = append(s.attrs, attrValue{key: k[len(formAttr):], val: v})
		}
	}
	slices.SortFunc(s.attrs, func(a, b attrValue) int { return strings.Compare(a.key, b.key) })
	s.prev = in.last
	s.index, s.ofType = in.add(s, types)
	return s
}

// add counts an element in the one around it, or in the document, and
// returns its place among the elements there and among those of its name
// (0 without types).
func (in *sibling) add(s *subject, types bool) (index, ofType int32) {
	in.count++
	in.last = s
	if !types {
		return in.count, 0
	}
	if in.ofType == nil {
		in.ofType = map[string]int32{}
	}
	in.ofType[s.name]++
	return in.count, in.ofType[s.name]
}

// key returns what of the subject its look can depend on beside its
// name, classes and style attribute, as the memo of looks keys it (see
// the need constants); has are the relative selectors of :has() the
// document's selectors name.
func (s *subject) key(need int, has []*hasArg) string {
	var b strings.Builder
	if need&needAttrs != 0 {
		s.writeOwn(&b)
	}
	if need&needPrev != 0 {
		b.WriteByte(1)
		if s.prev != nil {
			b.WriteString(s.prev.name)
			b.WriteByte(0)
			b.WriteString(s.prev.rawClass)
			b.WriteByte(0)
			s.prev.writeOwn(&b)
		}
	}
	if need&needFirst != 0 && s.index == 1 {
		b.WriteByte(2)
	}
	if need&needLast != 0 && s.fromEnd == 1 {
		b.WriteByte(3)
	}
	if need&needEmpty != 0 && s.empty {
		b.WriteByte(4)
	}
	if need&needHas != 0 {
		b.WriteByte(5)
		for _, a := range has {
			if s.shape != nil && s.shape.hasAt(a, s.ord) {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
	}
	return b.String()
}

// writeOwn writes the id and the attributes of the subject.
func (s *subject) writeOwn(b *strings.Builder) {
	b.WriteString(s.id)
	for _, a := range s.attrs {
		b.WriteByte(0)
		b.WriteString(a.key)
		b.WriteByte('=')
		b.WriteString(a.val)
	}
}

// matches tells whether the attribute test holds for the subject.
func (t *attrTest) matches(s *subject) bool {
	for _, a := range s.attrs {
		prefix, local, found := strings.Cut(a.key, ":")
		if !found {
			prefix, local = "", a.key
		}
		if local != t.name || t.ns != "*" && t.ns != prefix {
			continue
		}
		if t.value(a.val) {
			return true
		}
	}
	return false
}

// value tells whether an attribute's value is one the test matches.
func (t *attrTest) value(v string) bool {
	if t.fold {
		v = strings.ToLower(v)
	}
	switch t.op {
	case 0:
		return true
	case '=':
		return v == t.val
	case '~':
		return t.val != "" && !strings.ContainsAny(t.val, " \t\n") && slices.Contains(strings.Fields(v), t.val)
	case '|':
		return v == t.val || strings.HasPrefix(v, t.val+"-")
	case '^':
		return t.val != "" && strings.HasPrefix(v, t.val)
	case '$':
		return t.val != "" && strings.HasSuffix(v, t.val)
	case '*':
		return t.val != "" && strings.Contains(v, t.val)
	}
	return false
}

// matches tells whether the subject is an element the compound names.
func (p *compound) matches(s *subject) bool {
	if p.element != "" && p.element != s.name || p.id != "" && p.id != s.id {
		return false
	}
	for _, want := range p.classes {
		if !s.classes.has(want) {
			return false
		}
	}
	for i := range p.attrs {
		if !p.attrs[i].matches(s) {
			return false
		}
	}
	for i := range p.pseudos {
		t := &p.pseudos[i]
		var ok bool
		switch t.kind {
		case pseudoFirstChild:
			ok = s.index == 1
		case pseudoFirstType:
			ok = s.ofType == 1
		case pseudoNthChild:
			ok = nthMatches(t.a, t.b, int(s.index))
		case pseudoNthType:
			ok = nthMatches(t.a, t.b, int(s.ofType))
		case pseudoRoot:
			ok = s.root
		case pseudoNot:
			ok = !slices.ContainsFunc(t.not, func(n compound) bool { return n.matches(s) })
		case pseudoLastChild:
			ok = s.fromEnd == 1
		case pseudoOnlyChild:
			ok = s.index == 1 && s.fromEnd == 1
		case pseudoLastType:
			ok = s.typeFromEnd == 1
		case pseudoOnlyType:
			ok = s.ofType == 1 && s.typeFromEnd == 1
		case pseudoNthLastChild:
			ok = s.fromEnd > 0 && nthMatches(t.a, t.b, int(s.fromEnd))
		case pseudoNthLastType:
			ok = s.typeFromEnd > 0 && nthMatches(t.a, t.b, int(s.typeFromEnd))
		case pseudoEmpty:
			ok = s.empty
		case pseudoHas:
			ok = s.shape != nil && slices.ContainsFunc(t.has, func(a *hasArg) bool { return s.shape.hasAt(a, s.ord) })
		}
		if !ok {
			return false
		}
	}
	return true
}
