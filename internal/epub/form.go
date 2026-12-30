package epub

import (
	"hash/maphash"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/harleypig/termreader/internal/fb2text"
)

// The normal form of a book's styles (#190; the types are fb2text's). Read
// only when it is asked for (ParseStyles, ParseBookContentsStyles): the
// reader reads it for the looks of stretches of text, and the boxes still
// come from style.go.
//
// Each element that holds text gets a look: the base's look of its tag
// (fb2text.BaseMarkLook, and below), with the rules of the document's
// stylesheets that match it on top, then its style attribute, following
// the cascade - !important first, then the style attribute over the rules,
// then specificity, then the order written, the stylesheets in the order
// the document links them or holds them in <style>. The book's rules win
// over the base property by property. Slant, weight, lines, small
// capitals, changed letters, colour, face and size pass from an element to
// those inside it; a block left out (display: none) leaves out what is in
// it, and visibility passes inward as CSS has it. Nothing else does.
//
// A line takes the look of its block, with the space and the side borders
// of every block around it: left and right space added up, the space above
// of the blocks the line begins (the largest margin, the paddings added
// up), and the space below of those it ends. A stretch is text under an
// inline element whose passing properties differ from the line's, or that
// says a property of its own (a background, raised).
//
// What is read is bounded as the boxes are, with a count of its own so
// that the form can never change a box: a stylesheet of more than 1 MiB is
// passed over, as are those past 16 MiB for the book, the <style> elements
// counted with them; the work of matching rules is counted against
// maxStyleWork, and past it no rule and no style attribute gives a look;
// an element nested deeper than maxStyleDepth takes the look of the one
// around it; past fb2text.MaxStyles looks the table takes no new one. What
// is passed over is noted in the table (fb2text.Styles.PassedOver). A
// stylesheet in UTF-16 is read where it begins with a byte order mark; one
// that holds a NUL byte otherwise is passed over as not UTF-8. Font
// files (@font-face) and pictures a stylesheet draws (url()) are not
// carried; a property outside the form is carried as name and value
// (fb2text.Style.Other).

// maxStyleDepth is how deep elements are followed for the looks that pass
// inward; one nested deeper takes the look of the element around it. An
// honest book nests a dozen deep, a few dozen at most.
const maxStyleDepth = 64

// maxElementOrigins is how many places an element's look is noted to come
// from: enough to tell a reader why, and no more, as a hostile stylesheet
// can match every rule.
const maxElementOrigins = 8

// declWork is what a declaration of a matching rule counts against
// maxStyleWork, for putting it in the order of the cascade and applying it.
// Counted as one look-up, 30,000 rules that all match every paragraph took
// 4.6 s to reach the bound; counted as 32, 0.4 s, which is what the bound
// of the boxes allows (measured 2026-12-04, without the race detector).
const declWork = 32

// maxFormWork is the bound of the work of the form: that of the boxes,
// counted apart. A variable for the tests.
var maxFormWork = maxStyleWork

// formBook is what the form of one book needs across its documents: the
// table, the stylesheets read (each once), and what reading and matching
// has cost.
type formBook struct {
	table *fb2text.Styles
	// sheets returns the stylesheets a link in a document of the directory
	// dir names: those it imports, then itself; nil for one not read.
	sheets func(dir, href string) []*cssSheet
	// size is what the stylesheets the form read unpacked to, and work what
	// matching has cost (maxStyleWork)
	size        int64
	work        int
	spent, deep bool
	// manyStretches is true once a line has held maxLineStretches
	manyStretches bool
	// unsureIn is the document a hidden block was last found unsure in
	// (Style.Unsure), so that it is noted once a document
	unsureIn string
	// doc and dir are the document being read and its directory
	doc, dir string
	// looks holds each distinct look an element or a line has had, once,
	// by its hash: they point into it rather than each holding a copy,
	// which on a long book cost more than the text. Keyed by the look
	// itself, the map held every look twice, a look being near a kilobyte.
	// A look in it is never changed; nLooks is how many it holds.
	looks     map[uint64][]*fb2text.Style
	nLooks    int
	seed      maphash.Seed
	looksFull bool
}

// maxFormLooks is how many distinct looks of elements and lines formBook
// keeps: an honest book has a few hundred, and a book whose every element
// has a style attribute of its own would otherwise keep one for each. Past
// it a new look says nothing (noLook), as past fb2text.MaxStyles in the
// table. A variable for the tests.
var maxFormLooks = 1 << 15

// maxLineStretches is how many stretches one line holds; the text of the
// line past them takes the look of its line. Every test book and the books
// the cost was measured on have at most 2 to a line, and a line whose
// every word of a long paragraph has a look of its own stays under it; a
// book made to cost holds thousands (#190). A variable for the tests.
var maxLineStretches = 1024

// noLook is the look that says nothing, never changed.
var noLook fb2text.Style

// look returns the one copy of s in fb.looks.
func (fb *formBook) look(s fb2text.Style) *fb2text.Style {
	if fb.looks == nil {
		fb.looks, fb.seed = map[uint64][]*fb2text.Style{}, maphash.MakeSeed()
	}
	h := maphash.Comparable(fb.seed, s)
	for _, p := range fb.looks[h] {
		if *p == s {
			return p
		}
	}
	if fb.nLooks >= maxFormLooks {
		if !fb.looksFull {
			fb.looksFull = true
			fb.table.PassOver("looks", "more than "+strconv.Itoa(maxFormLooks)+
				" distinct looks of elements and lines: those past the bound say nothing")
		}
		return &noLook
	}
	// a copy made here, as taking the address of s would put every s on
	// the heap, the many that are found as well
	p := new(fb2text.Style)
	*p = s
	fb.looks[h] = append(fb.looks[h], p)
	fb.nLooks++
	return p
}

// elemForm is the look of an open element and what its text needs.
type elemForm struct {
	name string
	// style is its look, computed: its own with what passes inward from
	// the element around it; origins are where its own came from
	style   *fb2text.Style
	origins []string
	block   bool
	// blk is the innermost block it is in, itself for a block
	blk *elemForm
	// stretch is the look of the text right in it, and stretchNum its
	// number, -1 until a character needs it
	stretch    *fb2text.Style
	stretchNum int
	// before and after are the content of its ::before and ::after as
	// written, "" where no rule says it
	before, after string
	// For a block: its right and left space and border with those of the
	// blocks around it, and where they came from.
	sideM, sideP [2]fb2text.Length
	sideB        [2]fb2text.Border
	sideOrigins  []string
	// ctx numbers its chain of elements for formMemo, -1 for one not
	// remembered
	ctx int32
}

// formKey is what the look of an element depends on, as formMemo keeps
// it: the chain of elements around it (the ctx of the one around, 0 for
// none), its name, its class and style attributes as written, and what
// else of it the selectors of the document read (subject.key).
type formKey struct {
	parent                      int32
	name, classes, style, other string
}

// maxFormMemo is how many chains of elements a document remembers the look
// of. An honest book has a few hundred; one past it is matched each time,
// as every element was before the memo. A variable for the tests.
var maxFormMemo = 1 << 14

// formLine is the look of a line of the document, kept until the document
// ends because the space below it is known only when its blocks close.
type formLine struct {
	style     *fb2text.Style
	origins   []string
	stretches []fb2text.StyleSpan
	breaks    []int
	quotes    []fb2text.QuoteLook
	text      bool
	// rule is true for the empty line of an <hr>, whose look is the
	// element's
	rule bool
}

// formRule gives the <hr> opening its look, for the empty line it makes
// (formLine.rule).
func (c *converter) formRule(name string, sub *subject, attrs map[string]string) {
	var parent *fb2text.Style
	if n := len(c.stack); n > 0 && c.stack[n-1].form != nil {
		parent = c.stack[n-1].form.style
	}
	f := &elemForm{name: name, stretchNum: -1, ctx: -1}
	st := inheritStyle(c.cascade(f, sub, attrs, parent), parent)
	c.ruleLine = &formLine{style: c.form.look(st), origins: f.origins, rule: true}
}

// formLink takes the stylesheets of a <link> for the form.
func (c *converter) formLink(attrs map[string]string) {
	if !hasWord(attrs["rel"], "stylesheet") || hasWord(attrs["rel"], "alternate") || !mediaOK(attrs["media"]) {
		return
	}
	// the looks remembered were matched against the stylesheets before it
	c.formMemo = nil
	defer c.formSheetsChanged()
	for _, sheet := range c.form.sheets(c.form.dir, attrs["href"]) {
		// a stylesheet linked again counts once, at its last link
		for i, have := range c.formSheets {
			if have == sheet {
				c.formSheets = append(c.formSheets[:i], c.formSheets[i+1:]...)
				break
			}
		}
		c.formSheets = append(c.formSheets, sheet)
	}
}

// formStyleElement reads the text of a <style> element that ended.
func (c *converter) formStyleElement() {
	text := c.styleText.String()
	c.styleText = nil
	fb := c.form
	what := "a <style> element of " + fb.doc
	switch {
	case len(text) > maxStyleSize:
		fb.table.PassOver(what, "larger than 1 MiB")
		return
	case fb.size+int64(len(text)) > maxStyleTotal:
		fb.table.PassOver(what, "the stylesheets of the book are past 16 MiB")
		return
	}
	fb.size += int64(len(text))
	for _, mark := range []string{"<![CDATA[", "]]>", "<!--", "-->"} {
		text = strings.ReplaceAll(text, mark, " ")
	}
	sheet := parseFormSheet(text, "<style> of "+fb.doc)
	sheet.tellPassed(fb.table)
	c.formMemo = nil
	for _, imp := range sheet.imports {
		c.formSheets = append(c.formSheets, fb.sheets(fb.dir, imp.href)...)
	}
	c.formSheets = append(c.formSheets, sheet)
	c.formSheetsChanged()
}

// formSheetsChanged notes what the selectors of the document's stylesheets
// need of its elements (cssSheet.need, attrs, has). A count of the
// document's elements made ahead (shape.go) that did not keep an
// attribute they now name is made again when next needed.
func (c *converter) formSheetsChanged() {
	c.formNeed, c.formAttrs, c.formHas = 0, nil, nil
	for _, sheet := range c.formSheets {
		c.formNeed |= sheet.need
		c.formHas = append(c.formHas, sheet.has...)
		for a := range sheet.attrs {
			if c.formAttrs == nil {
				c.formAttrs = map[string]bool{}
			}
			c.formAttrs[a] = true
		}
	}
	if len(c.formHas) > maxMemoHas {
		c.formNeed |= needAll
	}
	if c.shape != nil {
		for a := range c.formAttrs {
			if !c.shape.keep[a] {
				c.shapeStale = true
			}
		}
	}
}

// formSubject makes the subject of an element opening, for the selectors
// (selector.go): its place among the elements of the one around it, or of
// the document. Where the selectors need what follows an element, it is
// the one counted ahead (shapeSubject).
func (c *converter) formSubject(name string, attrs map[string]string) *subject {
	in := &c.formTop
	if n := len(c.stack); n > 0 {
		in = &c.stack[n-1].kids
	}
	ord := c.formOrd
	c.formOrd++
	types := c.formNeed&needAll != 0
	if c.formNeed&needFollow != 0 {
		if s := c.shapeSubject(ord, name); s != nil {
			in.add(s, types)
			return s
		}
	}
	s := newSubject(name, attrs, in, len(c.stack) == 0, types)
	s.ord = ord
	return s
}

// shapeSubject returns the subject counted ahead of the element numbered
// ord, counting the document first where it was not, or was with fewer
// attributes than its selectors now name; nil where it cannot be had.
// The count and the converter agree where every element has the name and
// the element around it they have in the count.
func (c *converter) shapeSubject(ord int32, name string) *subject {
	if c.shapeLost {
		return nil
	}
	if c.shape == nil || c.shapeStale {
		if c.shapeScans >= maxShapeScans {
			c.loseShape("its stylesheets named new attributes more than " +
				strconv.Itoa(maxShapeScans) + " times")
			return nil
		}
		c.shapeScans++
		c.shape, c.shapeStale = scanShape(c.data, c.formAttrs), false
		c.shape.cost = c.formCost
		c.shapeKnown()
	}
	parent := int32(-1)
	if n := len(c.stack); n > 0 && c.stack[n-1].sub != nil {
		parent = c.stack[n-1].sub.ord
	}
	if int(ord) >= len(c.shape.subs) || c.shape.subs[ord].name != name || c.shape.parent[ord] != parent {
		c.loseShape("its elements were counted otherwise ahead than as read")
		return nil
	}
	return c.shape.subs[ord]
}

// shapeKnown gives the subjects made before the document was counted, the
// open elements and those before each, what was counted of them.
func (c *converter) shapeKnown() {
	sh := c.shape
	for i := range c.stack {
		for s := c.stack[i].sub; s != nil && s.shape != sh; s = s.prev {
			if int(s.ord) < len(sh.subs) && sh.subs[s.ord].name == s.name {
				k := sh.subs[s.ord]
				s.fromEnd, s.typeFromEnd, s.empty, s.shape = k.fromEnd, k.typeFromEnd, k.empty, sh
			}
		}
	}
}

// loseShape notes that what follows an element is not known in the
// document, and why: the selectors that need it match nothing there.
func (c *converter) loseShape(why string) {
	c.shapeLost = true
	c.form.table.PassOver(c.form.doc, "what follows an element is not known: "+why+
		"; :last-child, :has() and the like match nothing here")
}

// tellPassed notes in the table the selectors of the stylesheet that were
// passed over: those of kinds not read, and what is no selector.
func (sheet *cssSheet) tellPassed(table *fb2text.Styles) {
	if sheet.passed > 0 {
		table.PassOver(sheet.name, passedSelectors(sheet.passed))
	}
	if sheet.unparsed > 0 {
		table.PassOver(sheet.name, unparsedSelectors(sheet.unparsed))
	}
}

// unparsedSelectors says why n of the parts of selector lists were passed
// over that are no selector.
func unparsedSelectors(n int) string {
	if n == 1 {
		return "1 selector that cannot be read as CSS"
	}
	return strconv.Itoa(n) + " selectors that cannot be read as CSS"
}

// passedSelectors says why n selectors were passed over.
func passedSelectors(n int) string {
	what := " selectors of kinds"
	if n == 1 {
		what = " selector of a kind"
	}
	return strconv.Itoa(n) + what + " not read yet (a pseudo-class of a reader's act, :has() of more than one compound, :nth-child() of a selector, or a pseudo-element)"
}

// formOpen gives the element just pushed its look.
func (c *converter) formOpen(name string, attrs map[string]string) {
	fb := c.form
	n := len(c.stack)
	e := &c.stack[n-1]
	var parent *elemForm
	if n >= 2 {
		parent = c.stack[n-2].form
	}
	if n > maxStyleDepth && parent != nil {
		if !fb.deep {
			fb.deep = true
			fb.table.PassOver(fb.doc, "elements nested more than "+strconv.Itoa(maxStyleDepth)+
				" deep: each deeper one takes the look of the one around it")
		}
		e.form = parent
		return
	}

	// an element whose chain of elements is one met before has the look it
	// had then (formMemo)
	sub := e.sub
	key := formKey{name: name, classes: attrs["form-class"], style: attrs["form-style"]}
	if parent != nil {
		key.parent = parent.ctx
	}
	// a look that depends on more of the element's place than the element
	// right before it is not remembered
	cacheable := key.parent >= 0 && !fb.spent && c.formNeed&needAll == 0
	if cacheable && c.formNeed != 0 {
		key.other = sub.key(c.formNeed, c.formHas)
	}
	e.formFirst = len(c.lines)
	if memo, ok := c.formMemo[key]; ok && cacheable && c.formCost(1) {
		// one look for every element of the chain, as nothing in it is the
		// element's own: where its lines begin is on the stack (formFirst)
		if memo.block {
			c.pendingTops = append(c.pendingTops, n-1)
		}
		e.form, e.formOwn = memo, true
		return
	}

	// the form matches a class as written, as CSS does (tagOf keeps it so)
	f := &elemForm{name: name, block: blockTags[name], stretchNum: -1, ctx: -1}
	var parentStyle *fb2text.Style
	if parent != nil {
		parentStyle = parent.style
	}
	own := c.cascade(f, sub, attrs, parentStyle)
	st := inheritStyle(own, parentStyle)
	if hiddenStyle(st) && !st.Unsure && c.couldShow(sub) {
		st.Unsure = true
		if fb.unsureIn != fb.doc {
			fb.unsureIn = fb.doc
			fb.table.PassOver(fb.doc, "a block its styles hide is shown: a rule the reader does not read "+
				"(inside an at-rule, or of a selector not read yet) could show it")
		}
	}
	f.style = fb.look(st)
	// remembered only while matching had its way, so that the look is the
	// one it would have been without the memo
	if cacheable && !fb.spent && len(c.formMemo) < maxFormMemo {
		if c.formMemo == nil {
			c.formMemo = map[formKey]*elemForm{}
		}
		c.formCtx++
		f.ctx = c.formCtx
		c.formMemo[key] = f
	}

	if f.block {
		f.blk = f
		f.stretch = fb.look(f.style.Run())
		f.sideM = [2]fb2text.Length{f.style.Margin[1], f.style.Margin[3]}
		f.sideP = [2]fb2text.Length{f.style.Padding[1], f.style.Padding[3]}
		f.sideB = [2]fb2text.Border{f.style.Border[1], f.style.Border[3]}
		says := f.sideM != [2]fb2text.Length{} || f.sideP != [2]fb2text.Length{} || f.sideB != [2]fb2text.Border{}
		if parent != nil && parent.blk != nil {
			outer := parent.blk
			for k := range 2 {
				f.sideM[k] = addLength(outer.sideM[k], f.sideM[k])
				f.sideP[k] = addLength(outer.sideP[k], f.sideP[k])
				if f.sideB[k] == (fb2text.Border{}) {
					f.sideB[k] = outer.sideB[k]
				}
			}
			f.sideOrigins = outer.sideOrigins
		}
		if says {
			f.sideOrigins = append(append([]string(nil), f.sideOrigins...), f.origins...)
		}
		c.pendingTops = append(c.pendingTops, n-1)
	} else {
		if parent != nil {
			f.blk = parent.blk
		}
		// what the inline elements up to the block say of their own
		var acc fb2text.Style
		if parent != nil && !parent.block {
			acc = notPassing(*parent.stretch)
			// what is added before and after the element around is its own
			acc.Before, acc.After = fb2text.Generated{}, fb2text.Generated{}
		}
		f.stretch = fb.look(fb2text.Overlay(f.style.Run(), fb2text.Overlay(acc, notPassing(own))))
	}
	e.form, e.formOwn = f, true
}

// notPassing returns s without the properties that pass inward.
func notPassing(s fb2text.Style) fb2text.Style {
	s.Slant, s.Weight, s.Lines, s.SmallCaps, s.Transform, s.Color, s.Face = "", 0, "", "", "", "", ""
	s.Size = fb2text.Length{}
	return s
}

// inheritStyle returns the look of an element whose own look is own, in
// one whose look is parent (nil for none): the properties CSS inherits
// pass inward where the element says nothing of them, lines add up, and a
// hidden element hides what is in it (see fb2text's normal form).
func inheritStyle(own fb2text.Style, parent *fb2text.Style) fb2text.Style {
	if parent == nil {
		return own
	}
	out := own
	pick := func(dst *string, from string) {
		if *dst == "" {
			*dst = from
		}
	}
	pick(&out.Slant, parent.Slant)
	if out.Weight == 0 {
		out.Weight = parent.Weight
	}
	out.Lines = fb2text.AddLines(parent.Lines, out.Lines)
	pick(&out.SmallCaps, parent.SmallCaps)
	pick(&out.Transform, parent.Transform)
	pick(&out.Color, parent.Color)
	pick(&out.Face, parent.Face)
	if !out.Size.Said {
		out.Size = parent.Size
	}
	pick(&out.Align, parent.Align)
	if !out.Indent.Said {
		out.Indent = parent.Indent
	}
	pick(&out.WhiteSpace, parent.WhiteSpace)
	pick(&out.ListStyle, parent.ListStyle)
	pick(&out.Visibility, parent.Visibility)
	if parent.Display == "none" {
		out.Display = "none"
	}
	// what is in a block off the page is off it too
	if parent.OffPage() && out.Position == "" {
		out.Position, out.Left = parent.Position, parent.Left
	}
	out.Unsure = parent.Unsure && hiddenStyle(out)
	return out
}

// hiddenStyle tells whether a look leaves its text out, makes it
// invisible or puts it off the page (fb2text.Style.Hidden).
func hiddenStyle(s fb2text.Style) bool {
	return s.Hidden()
}

// couldShow tells whether a rule the form does not read could show the
// element s, whose look hides it: one inside an at-rule not read that
// matches it, or one of a selector not read that says display,
// visibility, position or left (cssSheet.undo). Past the bound of the
// work it could.
func (c *converter) couldShow(s *subject) bool {
	for _, sheet := range c.formSheets {
		if sheet.undoAny || c.shapeLost && sheet.need&needFollow != 0 && sheet.showsFollowing {
			return true
		}
		for i := range sheet.undo {
			ok, within := c.formMatches(&sheet.undo[i], s, len(c.stack)-2)
			if ok || !within {
				return true
			}
		}
	}
	return false
}

// baseLook is the look the base gives an element: that of its mark
// (fb2text.BaseMarkLook), a heading centred and preformatted text kept as
// written as fb2text.BaseLineLook has them, and the classes the common
// tools give an author's note a border, as the boxes do.
func baseLook(name string, classes *classSet) (fb2text.Style, string) {
	s := fb2text.BaseMarkLook(markTags[name])
	kind := fb2text.Paragraph
	if len(name) == 2 && name[0] == 'h' && name[1] >= '1' && name[1] <= '6' {
		kind = fb2text.Title
	}
	s = fb2text.Overlay(s, fb2text.BaseLineLook(kind, blockKinds[name]))
	origin := ""
	if s != (fb2text.Style{}) {
		origin = "base: " + name
	}
	// in any letter case, as the boxes find them: a tool's classes, not a
	// stylesheet's
	for _, note := range noteClasses {
		if slices.ContainsFunc(classes.list, func(c string) bool { return strings.EqualFold(c, note) }) {
			for k := range 4 {
				s.Border[k].Style = "solid"
			}
			origin = "base: ." + note
		}
	}
	return s, origin
}

// matched is a declaration of a rule that matches an element, and where it
// stands in the cascade.
type matched struct {
	d                      decl
	rank, spec, sheet, row int
}

// The ranks of the cascade, lowest first.
const (
	rankRule = iota + 1
	rankAttribute
	rankImportantRule
	rankImportantAttribute
)

// cascade returns the element's own look: the base's, and the declarations
// of the rules and the style attribute in the order of the cascade. It
// notes where it came from in f.origins.
func (c *converter) cascade(f *elemForm, s *subject, attrs map[string]string, parent *fb2text.Style) fb2text.Style {
	fb := c.form
	own, origin := baseLook(f.name, &s.classes)
	if origin != "" {
		f.origins = append(f.origins, origin)
	}

	var found, before, after []matched
	for si, sheet := range c.formSheets {
		if fb.spent {
			break
		}
		try := func(rows []int) {
			for _, ri := range rows {
				r := &sheet.rules[ri]
				ok, within := c.formMatches(r, s, len(c.stack)-2)
				if !within {
					c.formSpent()
					return
				}
				// what a matching rule costs to put in order and apply is
				// counted too, each declaration as declWork look-ups
				if !ok || !c.formCost(declWork*len(r.decls)) {
					continue
				}
				into := &found
				switch r.gen {
				case genBefore:
					into = &before
				case genAfter:
					into = &after
				}
				for _, d := range r.decls {
					rank := rankRule
					if d.important {
						rank = rankImportantRule
					}
					*into = append(*into, matched{d: d, rank: rank, spec: r.specificity, sheet: si, row: ri})
				}
				if len(f.origins) < maxElementOrigins {
					f.origins = append(f.origins, r.text+" ("+sheet.name+")")
				}
			}
		}
		if s.id != "" && c.formCost(1) {
			try(sheet.byID[s.id])
		}
		for _, cl := range s.classes.list {
			if fb.spent || !c.formCost(1) {
				break
			}
			try(sheet.byClass[cl])
		}
		var tried []string
		for _, a := range s.attrs {
			_, local, found := strings.Cut(a.key, ":")
			if !found {
				local = a.key
			}
			// a name with two prefixes is tried once
			if fb.spent || slices.Contains(tried, local) || !c.formCost(1) {
				continue
			}
			tried = append(tried, local)
			try(sheet.byAttr[local])
		}
		if !fb.spent && c.formCost(1) {
			try(sheet.byElement[f.name])
		}
		if !fb.spent {
			try(sheet.any)
		}
	}
	if style := attrs["form-style"]; style != "" && c.formCost(1+strings.Count(style, ";")) {
		for _, d := range parseDecls(style) {
			rank := rankAttribute
			if d.important {
				rank = rankImportantAttribute
			}
			found = append(found, matched{d: d, rank: rank})
		}
		f.origins = append(f.origins, "style attribute")
	}

	sortCascade(found)
	var other map[string]string
	for _, m := range found {
		if strings.HasPrefix(m.d.key, "other:") {
			if other == nil {
				other = map[string]string{}
			}
			name := m.d.key[len("other:"):]
			other[name] = name + ": " + m.d.val
			continue
		}
		applyDecl(&own, m.d, parent)
	}
	if other != nil {
		own.Other = fb2text.JoinOther(other)
	}
	own.Before, f.before = generated(before)
	own.After, f.after = generated(after)
	return own
}

// sortCascade puts matched declarations in the order of the cascade, the
// one that wins last.
func sortCascade(found []matched) {
	sort.SliceStable(found, func(i, j int) bool {
		a, b := found[i], found[j]
		if a.rank != b.rank {
			return a.rank < b.rank
		}
		if a.spec != b.spec {
			return a.spec < b.spec
		}
		if a.sheet != b.sheet {
			return a.sheet < b.sheet
		}
		return a.row < b.row
	})
}

// generated returns what the declarations of the rules of ::before or
// ::after that match an element add, in the order of the cascade: its
// content as written, its display, borders and width. Without content, or
// with none or normal, CSS adds nothing, and so does the form.
//
// content is that of the rules, none and normal too, "" where none says it.
func generated(found []matched) (g fb2text.Generated, content string) {
	if len(found) == 0 {
		return fb2text.Generated{}, ""
	}
	sortCascade(found)
	var s fb2text.Style
	for _, m := range found {
		switch {
		case m.d.key == "other:content":
			g.Content = m.d.val
		case m.d.key == "other:width":
			g.Width = lengthAsWritten(m.d.val)
		case !strings.HasPrefix(m.d.key, "other:"):
			applyDecl(&s, m.d, nil)
		}
	}
	switch strings.ToLower(g.Content) {
	case "", "none", "normal", "initial", "unset", "inherit", "revert":
		return fb2text.Generated{}, g.Content
	}
	g.Display, g.Border = s.Display, s.Border
	return g, g.Content
}

// lengthAsWritten returns a length a book writes, its word as the unit
// where it is none.
func lengthAsWritten(v string) fb2text.Length {
	if l, ok := parseLength(v); ok {
		return l
	}
	return fb2text.Length{Unit: v, Said: true}
}

// formCost adds n to the work of matching, and tells whether that stays
// within maxStyleWork; past it the work is spent.
func (c *converter) formCost(n int) bool {
	if c.form.spent {
		return false
	}
	if c.form.work+n > maxFormWork {
		c.formSpent()
		return false
	}
	c.form.work += n
	return true
}

// formSpent notes that the work of matching is spent.
func (c *converter) formSpent() {
	if !c.form.spent {
		c.form.spent = true
		c.form.table.PassOver(c.form.doc, "the work of matching the rules reached its bound here: "+
			"from here on only the base gives looks")
	}
}

// formMatches tells whether the rule matches the element s, whose parent
// is the element open at up in the stack (-1 for none), and within false
// when the work ran out first.
func (c *converter) formMatches(r *cssRule, s *subject, up int) (ok, within bool) {
	return c.matchFrom(r, len(r.sel)-1, s, up)
}

// matchFrom tells whether the compounds of the rule up to k match with the
// k-th at s, whose parent is at up in the stack. A descendant is tried
// at each element around that its compound matches, nearest first, so
// that a match is found where there is one; every compound tried counts
// as work, which bounds a selector made to try them all.
func (c *converter) matchFrom(r *cssRule, k int, s *subject, up int) (ok, within bool) {
	p := &r.sel[k]
	if !c.formCost(p.cost) {
		return false, false
	}
	if !p.matches(s) {
		return false, true
	}
	if k == 0 {
		return true, true
	}
	switch r.comb[k-1] {
	case '>':
		if up < 0 || c.stack[up].sub == nil || !c.stack[up].formOwn {
			return false, true
		}
		return c.matchFrom(r, k-1, c.stack[up].sub, up-1)
	case '+':
		if s.prev == nil {
			return false, true
		}
		return c.matchFrom(r, k-1, s.prev, up)
	case '~':
		for p := s.prev; p != nil; p = p.prev {
			ok, within := c.matchFrom(r, k-1, p, up)
			if ok || !within {
				return ok, within
			}
		}
		return false, true
	}
	for j := up; j >= 0; j-- {
		a := &c.stack[j]
		if a.sub == nil || !a.formOwn {
			continue
		}
		ok, within := c.matchFrom(r, k-1, a.sub, j-1)
		if ok || !within {
			return ok, within
		}
	}
	return false, true
}

// formClose ends what an own block needs when it closes, at stack index
// at, whose lines begin at the line first: the space below of the block goes
// to its last line; a block without a line leaves nothing.
func (c *converter) formClose(f *elemForm, at, first int) {
	if last := len(c.pendingTops) - 1; last >= 0 && c.pendingTops[last] == at {
		c.pendingTops = c.pendingTops[:last]
		// a block with no text stands, as one, before the next line
		if g := emptyBlock(f.style); !g.IsZero() && c.pendingGen.IsZero() {
			c.pendingGen = g
		}
		return
	}
	space := f.style.Margin[2].Said || f.style.Padding[2].Said || f.style.Border[2] != (fb2text.Border{})
	if !space && f.style.After.IsZero() {
		return
	}
	for i := len(c.lineForm) - 1; i >= first && i >= 0; i-- {
		if !c.lineForm[i].text {
			continue
		}
		l := &c.lineForm[i]
		st := *l.style
		st.Margin[2] = maxLength(st.Margin[2], f.style.Margin[2])
		st.Padding[2] = addLength(st.Padding[2], f.style.Padding[2])
		if st.Border[2] == (fb2text.Border{}) {
			st.Border[2] = f.style.Border[2]
		}
		// the innermost block's ::after, which closes first
		if st.After.IsZero() {
			st.After = f.style.After
		}
		l.style = c.form.look(st)
		if space || !f.style.After.IsZero() {
			l.origins = append(l.origins, f.origins...)
		}
		return
	}
}

// emptyBlock returns what a block that holds no text adds before the next
// line (fb2text.Style.Before): its ::before or ::after, or its borders
// above and below with its width, where it says any and is not hidden.
func emptyBlock(s *fb2text.Style) fb2text.Generated {
	switch {
	case s.Hidden():
		return fb2text.Generated{}
	case !s.Before.IsZero():
		return s.Before
	case !s.After.IsZero():
		return s.After
	case s.Border[0].Style == "" && s.Border[2].Style == "":
		return fb2text.Generated{}
	}
	g := fb2text.Generated{Display: "block", Border: s.Border}
	if w := fb2text.OtherValue(s.Other, "width"); w != "" {
		g.Width = lengthAsWritten(w)
	}
	return g
}

// formLineBegin works out the look of the line whose first character is
// being put.
func (c *converter) formLineBegin() {
	c.lastForm, c.curStretch, c.stretches, c.stretchesFull = nil, 0, nil, false
	n := len(c.stack)
	if n == 0 || c.stack[n-1].form == nil || c.stack[n-1].form.blk == nil {
		c.curLine, c.curRun, c.curLineOrigins = fb2text.Style{}, fb2text.Style{}, nil
		return
	}
	b := c.stack[n-1].form.blk
	st := *b.style
	st.Margin[1], st.Margin[3] = b.sideM[0], b.sideM[1]
	st.Padding[1], st.Padding[3] = b.sideP[0], b.sideP[1]
	st.Border[1], st.Border[3] = b.sideB[0], b.sideB[1]
	for _, k := range []int{0, 2} {
		st.Margin[k], st.Padding[k], st.Border[k] = fb2text.Length{}, fb2text.Length{}, fb2text.Border{}
	}
	origins := append(append([]string(nil), b.origins...), b.sideOrigins...)
	// what is added before the line: that of the outermost block it begins
	// that adds any, else a block with no text right before it
	st.Before, st.After = fb2text.Generated{}, fb2text.Generated{}
	for _, k := range c.pendingTops {
		if a := c.stack[k].form; st.Before.IsZero() && !a.style.Before.IsZero() {
			st.Before = a.style.Before
			if a != b {
				origins = append(origins, a.origins...)
			}
		}
	}
	if st.Before.IsZero() {
		st.Before = c.pendingGen
	}
	c.pendingGen = fb2text.Generated{}
	for k := len(c.pendingTops) - 1; k >= 0; k-- {
		a := c.stack[c.pendingTops[k]].form
		st.Margin[0] = maxLength(st.Margin[0], a.style.Margin[0])
		st.Padding[0] = addLength(st.Padding[0], a.style.Padding[0])
		if st.Border[0] == (fb2text.Border{}) {
			st.Border[0] = a.style.Border[0]
		}
		if a != b && (a.style.Margin[0].Said || a.style.Padding[0].Said || a.style.Border[0] != (fb2text.Border{})) {
			origins = append(origins, a.origins...)
		}
	}
	c.pendingTops = c.pendingTops[:0]
	c.curLine, c.curRun, c.curLineOrigins = st, st.Run(), origins
	c.putDepth = 0
}

// keepsLines tells whether the text right in the innermost element open
// keeps its lines as written (white-space pre and the like).
func (c *converter) keepsLines() bool {
	n := len(c.stack)
	if n == 0 || c.stack[n-1].form == nil {
		return false
	}
	switch c.stack[n-1].form.style.WhiteSpace {
	case "pre", "pre-wrap", "pre-line", "break-spaces":
		return true
	}
	return false
}

// formChar notes the look of the character put writes next, at the
// current end of the line: a stretch begins or ends where it changes.
func (c *converter) formChar() {
	var top *elemForm
	if n := len(c.stack); n > 0 {
		top = c.stack[n-1].form
	}
	c.formCharOf(top)
}

// formSpace notes the look of the spaces put writes before the next
// character: that of the innermost element open both at the character
// before them and at the next, as the marks have it, so that a space
// between two elements of one look is in neither ("<u>a</u> <u>b</u>").
// The spaces a line begins with are in none.
func (c *converter) formSpace() {
	var e *elemForm
	if d := min(c.putDepth, len(c.stack)); d > 0 {
		e = c.stack[d-1].form
	}
	c.formCharOf(e)
}

// formCharOf is formChar for text right in top, nil for none.
func (c *converter) formCharOf(top *elemForm) {
	if c.stretchesFull {
		return
	}
	if top != c.lastForm || top == nil {
		c.lastForm = top
		c.wantStretch = 0
		if top != nil && *top.stretch != c.curRun {
			if top.stretchNum < 0 {
				top.stretchNum = c.form.table.Intern(*top.stretch, top.origins...)
			}
			c.wantStretch = top.stretchNum
		}
	}
	if c.wantStretch != c.curStretch {
		if c.curStretch != 0 {
			c.stretches = append(c.stretches, fb2text.StyleSpan{Span: fb2text.Span{Start: c.stretchStart, End: c.stretchEnd}, Style: c.curStretch})
		}
		c.curStretch = c.wantStretch
		c.stretchStart = c.cur.Len()
		if c.curStretch != 0 && len(c.stretches) >= maxLineStretches {
			c.curStretch, c.stretchesFull = 0, true
			if fb := c.form; !fb.manyStretches {
				fb.manyStretches = true
				fb.table.PassOver(fb.doc, "a line with more than "+strconv.Itoa(maxLineStretches)+
					" stretches of a look of their own: the text past them takes the look of its line")
			}
		}
	}
}

// takeStretches returns the stretches of the line that ends, and forgets
// them.
func (c *converter) takeStretches() []fb2text.StyleSpan {
	if c.form == nil {
		return nil
	}
	if c.curStretch != 0 {
		c.stretches = append(c.stretches, fb2text.StyleSpan{Span: fb2text.Span{Start: c.stretchStart, End: c.stretchEnd}, Style: c.curStretch})
	}
	out := c.stretches
	c.stretches, c.curStretch, c.lastForm, c.stretchesFull = nil, 0, nil, false
	return out
}

// formFinish makes the form of the lines of the document, numbering their
// looks, and forgets the looks.
func (c *converter) formFinish() {
	c.forms = make([]fb2text.LineLook, len(c.lines))
	for i := range c.forms {
		if i < len(c.lineForm) && (c.lineForm[i].text || c.lineForm[i].rule) {
			f := &c.lineForm[i]
			c.forms[i] = fb2text.LineLook{Style: c.form.table.Intern(*f.style, f.origins...), Styles: f.stretches, Breaks: f.breaks, Quotes: f.quotes}
		}
	}
	c.lineForm = nil
}

// emLength returns a length in em, for adding two of different units: a
// px is a sixteenth, a pt a twelfth; ok is false for a unit that has no
// such measure (%, a keyword).
func emLength(l fb2text.Length) (float64, bool) {
	switch l.Unit {
	case "em", "rem":
		return l.Num, true
	case "px":
		return l.Num / 16, true
	case "pt":
		return l.Num / 12, true
	case "":
		return 0, l.Num == 0
	}
	return 0, false
}

// addLength adds two lengths: one not said or 0 adds nothing; of two in
// the same unit a length in that unit; else, where both have a measure in
// em, its em in em and its percentages in Length.Percent, or in percent
// where neither has a part in em; else the first stands.
func addLength(a, b fb2text.Length) fb2text.Length {
	switch {
	case !b.Said || b.Said && b.Num == 0 && b.Unit == "" && b.Percent == 0:
		if !a.Said {
			return b
		}
		return a
	case !a.Said || a.Num == 0 && a.Unit == "" && a.Percent == 0:
		return b
	case a.Unit == b.Unit:
		return fb2text.Length{Num: a.Num + b.Num, Unit: a.Unit, Said: true, Percent: a.Percent + b.Percent}
	}
	x, px, okA := emPercent(a)
	y, py, okB := emPercent(b)
	switch {
	case !okA || !okB:
		return a
	case x == 0 && y == 0:
		return fb2text.Length{Num: px + py, Unit: "%", Said: true}
	}
	return fb2text.Length{Num: x + y, Unit: "em", Said: true, Percent: px + py}
}

// emPercent returns a length as its part in em and its part in percent; ok
// is false for one that has neither measure (a keyword, the viewport's
// units).
func emPercent(l fb2text.Length) (em, percent float64, ok bool) {
	if l.Unit == "%" {
		return 0, l.Num + l.Percent, true
	}
	em, ok = emLength(l)
	return em, l.Percent, ok
}

// maxLength returns the larger of two lengths, as margins that meet give
// the larger; of two that cannot be compared, the second.
func maxLength(a, b fb2text.Length) fb2text.Length {
	if !a.Said {
		return b
	}
	if !b.Said {
		return a
	}
	if a.Unit == b.Unit {
		if a.Num >= b.Num {
			return a
		}
		return b
	}
	x, okA := emLength(a)
	y, okB := emLength(b)
	if okA && okB && x > y {
		return a
	}
	return b
}

// applyDecl puts a declaration of the form on the look s of an element in
// one whose look is parent (nil for none).
func applyDecl(s *fb2text.Style, d decl, parent *fb2text.Style) {
	str, length := styleField(s, d.key)
	switch d.val {
	case "":
		switch {
		case str != nil:
			*str = ""
		case length != nil:
			*length = fb2text.Length{}
		}
		return
	case "inherit":
		if parent == nil {
			applyDecl(s, decl{key: d.key, val: "unset"}, nil)
			return
		}
		if d.key == "weight" {
			s.Weight = parent.Weight
			return
		}
		pstr, plength := styleField(parent, d.key)
		switch {
		case str != nil:
			*str = *pstr
		case length != nil:
			*length = *plength
		}
		return
	case "unset", "revert":
		switch {
		case d.key == "weight":
			s.Weight = 0
		case str != nil:
			*str = ""
		case length != nil:
			*length = fb2text.Length{}
		}
		return
	case "initial":
		switch {
		case d.key == "weight":
			s.Weight = 400
		case str != nil:
			*str = initialWords[d.key]
		case length != nil:
			*length = fb2text.Length{}
			if initialZero[d.key] {
				*length = fb2text.Length{Said: true}
			}
		}
		return
	}

	switch {
	case d.key == "weight":
		pw := 400
		if parent != nil && parent.Weight != 0 {
			pw = parent.Weight
		}
		switch d.val {
		case "bolder":
			s.Weight = 700
			if pw >= 600 {
				s.Weight = 900
			}
		case "lighter":
			s.Weight = 400
			if pw < 600 {
				s.Weight = 100
			}
		default:
			s.Weight, _ = strconv.Atoi(d.val)
		}
	case str != nil:
		*str = d.val
	case length != nil:
		l, ok := parseLength(d.val)
		switch {
		case !ok:
			l = fb2text.Length{Unit: d.val, Said: true}
		case d.key == "size" && parent != nil:
			l = compoundSize(l, parent.Size)
		}
		*length = l
	}
}

// compoundSize returns a font size in em or percent as a size in the unit
// of the size around it, as CSS computes it: 0.5em in 2em is 1em, 50% in
// 12px is 6px. A size around that is not said, a word or of two units
// leaves it as written.
func compoundSize(l, around fb2text.Length) fb2text.Length {
	factor := l.Num
	switch {
	case l.Unit == "%":
		factor /= 100
	case l.Unit != "em":
		return l
	}
	if !around.Said || around.Percent != 0 || !lengthUnits[around.Unit] {
		return l
	}
	return fb2text.Length{Num: around.Num * factor, Unit: around.Unit, Said: true}
}

// initialWords are the initial values of the properties held as words,
// where the form has one to say; initialZero the lengths whose initial
// value is 0.
var (
	initialWords = map[string]string{
		"slant": "upright", "lines": "none", "caps": "normal", "transform": "none",
		"display": "inline", "visibility": "visible", "position": "static",
		"white-space": "normal", "raise": "baseline",
	}
	initialZero = map[string]bool{
		"indent": true, "margin-top": true, "margin-right": true, "margin-bottom": true,
		"margin-left": true, "padding-top": true, "padding-right": true,
		"padding-bottom": true, "padding-left": true,
	}
)

// styleField returns the field of s a key of the form sets: a word or a
// length; both nil for the weight, which is a number.
func styleField(s *fb2text.Style, key string) (*string, *fb2text.Length) {
	switch key {
	case "slant":
		return &s.Slant, nil
	case "lines":
		return &s.Lines, nil
	case "caps":
		return &s.SmallCaps, nil
	case "transform":
		return &s.Transform, nil
	case "color":
		return &s.Color, nil
	case "face":
		return &s.Face, nil
	case "background":
		return &s.Background, nil
	case "raise":
		return &s.Raise, nil
	case "align":
		return &s.Align, nil
	case "display":
		return &s.Display, nil
	case "visibility":
		return &s.Visibility, nil
	case "position":
		return &s.Position, nil
	case "white-space":
		return &s.WhiteSpace, nil
	case "break-before":
		return &s.BreakBefore, nil
	case "break-after":
		return &s.BreakAfter, nil
	case "list-style":
		return &s.ListStyle, nil
	case "size":
		return nil, &s.Size
	case "indent":
		return nil, &s.Indent
	case "left":
		return nil, &s.Left
	}
	if k, ok := sideIndex[key]; ok {
		switch {
		case strings.HasPrefix(key, "margin"):
			return nil, &s.Margin[k]
		case strings.HasPrefix(key, "padding"):
			return nil, &s.Padding[k]
		case strings.HasSuffix(key, "-style"):
			return &s.Border[k].Style, nil
		case strings.HasSuffix(key, "-color"):
			return &s.Border[k].Color, nil
		default:
			return nil, &s.Border[k].Width
		}
	}
	return nil, nil
}

// sideIndex is the side, top first, of each key of a box property.
var sideIndex = func() map[string]int {
	m := map[string]int{}
	for k, side := range []string{"top", "right", "bottom", "left"} {
		for _, key := range []string{"margin-" + side, "padding-" + side, "border-" + side + "-style",
			"border-" + side + "-color", "border-" + side + "-width"} {
			m[key] = k
		}
	}
	return m
}()
