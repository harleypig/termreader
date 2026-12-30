package app

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/harleypig/termreader/internal/common"
	cf "github.com/harleypig/termreader/internal/config"
	fbutils "github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// What a book's styles add before and after a block, drawn by the layout
// part of readerBookStyles (#190): scenes.go.

// What a terminal draws of what ::before and ::after add, case by case.
//
// Falsifier: text added in the line drawn, or not told as not drawn;
// content "" with no border drawing anything; an escape not read, or the
// space that ends it kept; content the reader cannot read drawn as its
// words; a width not taken.
func TestSceneOf(t *testing.T) {
	solid := fbutils.Border{Style: "solid"}
	pct := func(n float64) fbutils.Length { return fbutils.Length{Num: n, Unit: "%", Said: true} }
	for _, c := range []struct {
		name    string
		g       fbutils.Generated
		scene   fbutils.Scene
		undrawn bool
	}{
		{"nothing", fbutils.Generated{}, fbutils.Scene{}, false},
		{"stars", fbutils.Generated{Content: `"* * *"`, Display: "block"}, fbutils.Scene{Text: "* * *"}, false},
		{"two strings, one quote each", fbutils.Generated{Content: `"* " '*'`, Display: "block"}, fbutils.Scene{Text: "* *"}, false},
		{"an escape and the space that ends it", fbutils.Generated{Content: `"\2042 \2042"`, Display: "block"}, fbutils.Scene{Text: "⁂⁂"}, false},
		{"a character escaped", fbutils.Generated{Content: `"a\"b"`, Display: "block"}, fbutils.Scene{Text: `a"b`}, false},
		{"a line break and tabs are spaces", fbutils.Generated{Content: "\"a\\A\tb\"", Display: "flex"}, fbutils.Scene{Text: "a b"}, false},
		{"a line, a quarter wide", fbutils.Generated{Content: `""`, Display: "block", Border: [4]fbutils.Border{solid}, Width: pct(25)},
			fbutils.Scene{Rule: true, Percent: 25}, false},
		{"a line below, 10em", fbutils.Generated{Content: `''`, Display: "block", Border: [4]fbutils.Border{2: solid},
			Width: fbutils.Length{Num: 10, Unit: "em", Said: true}}, fbutils.Scene{Rule: true, Cells: 20}, false},
		{"an empty block's borders", fbutils.Generated{Display: "block", Border: [4]fbutils.Border{2: solid}}, fbutils.Scene{Rule: true}, false},
		{"a border at the side alone", fbutils.Generated{Content: `""`, Display: "block", Border: [4]fbutils.Border{3: solid}}, fbutils.Scene{}, false},
		{"a border none", fbutils.Generated{Content: `""`, Display: "block", Border: [4]fbutils.Border{{Style: "none"}}}, fbutils.Scene{}, false},
		{"empty, as q::before", fbutils.Generated{Content: `""`}, fbutils.Scene{}, false},
		{"spaces only, a block", fbutils.Generated{Content: `"  "`, Display: "block"}, fbutils.Scene{}, false},
		{"in the line", fbutils.Generated{Content: `"Note: "`}, fbutils.Scene{}, true},
		{"inline-block", fbutils.Generated{Content: `"x"`, Display: "inline-block"}, fbutils.Scene{}, true},
		{"a counter", fbutils.Generated{Content: `counter(chapter) ". "`, Display: "block"}, fbutils.Scene{}, true},
		{"open-quote", fbutils.Generated{Content: `open-quote`}, fbutils.Scene{}, true},
		{"a string not closed", fbutils.Generated{Content: `"abc`, Display: "block"}, fbutils.Scene{}, true},
	} {
		sc, undrawn := sceneOf(c.g)
		if sc != c.scene || undrawn != c.undrawn {
			t.Errorf("%s: %+v, undrawn %v; want %+v, %v", c.name, sc, undrawn, c.scene, c.undrawn)
		}
	}
}

// scenesBook reads epub-scenes with the form of its styles.
func scenesBook(t *testing.T) (*Book, string) {
	t.Helper()
	built := testsupport.BuildKind(t, "epub-scenes")
	path := testsupport.TempFile(t, built.Name, built.Data)
	book, err := ReadBookLooks(path, true)
	if err != nil {
		t.Fatal(err)
	}
	return book, path
}

// sceneLineOf returns the index of the line of book whose text is text.
func sceneLineOf(t *testing.T, book *Book, text string) int {
	t.Helper()
	for i, l := range book.parsed {
		if l.Text == text {
			return i
		}
	}
	t.Fatalf("no line %q", text)
	return -1
}

// epub-scenes with the layout part on: the <hr>'s line in its own row, a
// quarter of the width; "* * *" in a row above the paragraph after the
// empty block; a line 10em wide above one paragraph and one across the
// width below another; nothing for the text added in a line or for
// q::before, and nothing after the last paragraph of the book. With the
// part off, none of it, and the <hr>'s row empty as before. Either way the
// copy key copies the same text.
//
// Falsifier: a scene drawn with the layout part off, a scene in a line's
// text (the copy differs), the text added in the line drawn, or the After
// of the last line drawn.
func TestScenesDrawn(t *testing.T) {
	book, path := scenesBook(t)
	var on, off cf.Config
	if err := off.SetOption("readerBookStyles = boxes looks hidden"); err != nil {
		t.Fatal(err)
	}
	rule := func(n int) string { return strings.Repeat(" ", (40-n)/2) + strings.Repeat(fbutils.RuleAcross, n) }

	rowsOn, _ := shownBook(t, on, book, 40)
	first := sceneLineOf(t, book, testsupport.ScenesFirst)
	type row struct {
		Text  string
		Frame fbutils.Frame
	}
	var got []row
	for _, r := range rowsOn {
		if r.Line >= first {
			got = append(got, row{strings.TrimRight(r.Text, " "), r.Frame})
		}
	}
	want := []row{
		{"  " + testsupport.ScenesFirst, fbutils.NoFrame},
		{rule(10), fbutils.NoFrame},
		{"  " + testsupport.ScenesAfterRule, fbutils.NoFrame},
		{strings.Repeat(" ", 17) + testsupport.ScenesMark, fbutils.SceneAbove},
		{"  " + testsupport.ScenesAfterMark, fbutils.NoFrame},
		{rule(20), fbutils.SceneAbove},
		{"  A paragraph with a short line above", fbutils.NoFrame},
		{"it.", fbutils.NoFrame},
		// q::before and q::after take the quotation marks of a <q> (#292)
		{`  A paragraph with a line under it.`, fbutils.NoFrame},
		{rule(40), fbutils.SceneBelow},
		{`  Said this, with a label before it.`, fbutils.NoFrame},
		{"  The last paragraph, whose line after", fbutils.NoFrame},
		{"it is not drawn.", fbutils.NoFrame},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rows with the layout part on:\n%+v\nwant\n%+v", got, want)
	}
	if book.scenesNote != "1 line with text added by ::before or ::after in the line, which is not drawn" {
		t.Errorf("note %q", book.scenesNote)
	}

	rowsOff, _ := shownBook(t, off, book, 40)
	for _, r := range rowsOff {
		if r.Frame == fbutils.SceneAbove || r.Frame == fbutils.SceneBelow || r.Line > 0 && book.parsed[r.Line].Kind == fbutils.EmptyLine && r.Text != "" {
			t.Errorf("with the layout part off: %+v", r)
		}
	}

	copied := func(conf cf.Config, rows []fbutils.Row) string {
		s := &Session{conf: conf, book: *book, lines: rows}
		return s.ScreenText(0, len(rows))
	}
	if a, b := copied(on, rowsOn), copied(off, rowsOff); a != b {
		t.Errorf("the copy differs with the part on:\n%q\n%q", a, b)
	}

	var out bytes.Buffer
	if err := WriteStyles(&out, path); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\nAdded before and after: drawn by 5 lines\n  1 line with text added") {
		t.Errorf("-styles says:\n%s", out.String())
	}
}

// -show-passed-over says that text added in a line is not drawn, after
// what the form passed over, with the layout part on; not with it off.
//
// Falsifier: the note left out of the notice, or given with the part off.
func TestScenesNotice(t *testing.T) {
	book, _ := scenesBook(t)
	s := &Session{book: *book, tellPassedOver: true}
	if got := s.passedOverNotice(); !strings.Contains(got, "::before and ::after: 1 line with text added") {
		t.Errorf("notice %q", got)
	}
	if err := s.conf.SetOption("readerBookStyles = boxes looks hidden"); err != nil {
		t.Fatal(err)
	}
	if got := s.passedOverNotice(); strings.Contains(got, "::before") {
		t.Errorf("notice with the layout part off: %q", got)
	}
}

// sceneStart starts a session in dir on the book at path, or on the last
// one read for "", read with the form of its styles, with
// readerParagraphSpace at space and the library off, in a reader 60
// characters wide and 10 rows high.
func sceneStart(t *testing.T, dir, path string, space int) (*Session, BookView) {
	t.Helper()
	s := sessionIn(t, dir, false)
	s.conf.ParagraphSpace = space
	book, err := ReadBookLooks(s.ChooseBook(path), true)
	if err != nil {
		t.Fatalf("ReadBookLooks: %v", err)
	}
	view, err := s.Start(book, 60, 10)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	return s, view
}

// A row of a scene at the top of the reader stays at the top, as a row of
// space does (#160): after a resize and back, and when the book is opened
// again. Above a line (SceneAbove) and below one (SceneBelow), with and
// without space between paragraphs; a scene after a row of space is found
// at that row, the first of the run, as a second row of space is.
//
// Falsifier: a scene's row holding the place of the paragraph below it
// (isSpace without the scenes): the paragraph's first row then comes to
// the top.
func TestSceneRowStaysAtTheTop(t *testing.T) {
	_, path := scenesBook(t)
	for _, frame := range []fbutils.Frame{fbutils.SceneAbove, fbutils.SceneBelow} {
		for _, space := range []int{0, 1} {
			name := map[fbutils.Frame]string{fbutils.SceneAbove: "above", fbutils.SceneBelow: "below"}[frame]
			t.Run(name+map[int]string{0: "", 1: ", spaced"}[space], func(t *testing.T) {
				dir := t.TempDir()
				s, view := sceneStart(t, dir, path, space)
				top := slicesIndexFrame(s.lines, frame)
				// a later row of a run of rows without text is found at the
				// run's first, as a later row of space is (#160)
				first := top
				for first > 0 && isSpace(s.lines[first-1].Frame) {
					first--
				}
				if space == 0 && first != top {
					t.Fatalf("a run of rows without text before row %d without space", top)
				}
				want := s.lines[first]
				s.ReaderMoved(top, view.Lines)
				check := func(s *Session, position int, what string) {
					t.Helper()
					if position < 0 || position >= len(s.lines) || !reflect.DeepEqual(s.lines[position], want) {
						t.Errorf("%s: row %d at the top; want %+v", what, position, want)
					}
				}
				view = s.ReaderResized(44, 10)
				view = s.ReaderResized(60, 10)
				check(s, view.Position, "after a resize and back")
				if err := s.Finish(); err != nil {
					t.Fatal(err)
				}
				again, view := sceneStart(t, dir, "", space)
				check(again, view.Position, "opened again")
			})
		}
	}
}

// slicesIndexFrame returns the index of the first row of rows of the kind
// frame.
func slicesIndexFrame(rows []fbutils.Row, frame fbutils.Frame) int {
	for i, r := range rows {
		if r.Frame == frame {
			return i
		}
	}
	return -1
}

// A place saved before scenes were drawn - by 0.13.0, without a mark, or
// by the version before this one, with one - in a book that now draws a
// scene above a paragraph opens at that paragraph's first row of text, as
// it did, not at the scene above it. A place past the end of the line
// before a scene below it, which a row of space held, opens at that scene:
// the first row after the line that holds no text, as a row of space was.
//
// Falsifier: a scene's row read as a row of text (fbutils.Frame.IsRule
// without the scenes), or a place past the end of a line opening at the
// text after the scene (isSpace without them).
func TestScenePlaceOfAnEarlierVersion(t *testing.T) {
	_, path := scenesBook(t)
	dir := t.TempDir()
	s, view := sceneStart(t, dir, path, 1)
	above := slicesIndexFrame(s.lines, fbutils.SceneAbove)
	below := slicesIndexFrame(s.lines, fbutils.SceneBelow)
	text := s.lines[above+1]
	ended := s.lines[below-1].Line
	length := utf8.RuneCountInString(s.book.parsed[ended].Text)

	cases := []struct {
		name  string
		place common.Place
		want  int
	}{
		{
			"the paragraph below a scene, with its mark",
			common.Place{Paragraph: text.Line, Offset: text.Offset, Mark: placeMark(s.book.parsed, text.Line)},
			above + 1,
		},
		{"the paragraph below a scene, without a mark", common.Place{Paragraph: text.Line, Offset: text.Offset}, above + 1},
		{
			"past the end of a line with a scene below it, with its mark",
			common.Place{Paragraph: ended, Offset: length + 1, Mark: placeMark(s.book.parsed, ended)},
			below,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			place := tt.place
			if err := s.conf.SaveLastFileInfo(cf.LastFileInfo{File: path, Position: 0, Length: view.Lines, Place: &place}); err != nil {
				t.Fatal(err)
			}
			_, got := sceneStart(t, dir, "", 1)
			if got.Position != tt.want {
				t.Errorf("opened at row %d, want %d", got.Position, tt.want)
			}
			if got.PlaceNotice != "" {
				t.Errorf("opened with the notice %q", got.PlaceNotice)
			}
		})
	}
}

// A search and a chosen link mark no character of a scene's row, though
// its text is the beginning of the paragraph below it, a link's text: a
// scene is no text of the book.
//
// Falsifier: rowChars reading a scene's row (its guard on IsRule taken
// out): "Once" is then marked in the scene as well.
func TestSceneNotSearched(t *testing.T) {
	const css = `p.s::before { content: "Once"; display: block; }`
	doc := testsupport.Stylesheet(testsupport.XHTML("", `<p class="s"><a href="https://example.org/">Once</a> upon a time.</p>`), "style.css")
	opf := testsupport.PackageOf(testsupport.OPFMetadata(testsupport.SampleBook(t, testsupport.Latin)), "ch1.xhtml")
	path := testsupport.TempFile(t, "once.epub", testsupport.OEBPS(t, opf, testsupport.Text("ch1.xhtml", doc), testsupport.Text("style.css", css)))

	s, _ := sceneStart(t, t.TempDir(), path, 0)
	scene := slicesIndexFrame(s.lines, fbutils.SceneAbove)
	if scene < 0 || strings.TrimSpace(s.lines[scene].Text) != "Once" {
		t.Fatalf("no scene \"Once\": %+v", s.lines)
	}
	if r := s.Search("Once", false, 0); r.Outcome != SearchFound || r.Line != scene+1 {
		t.Fatalf("search: %+v, want found at row %d", r, scene+1)
	}
	marks := s.SearchMarks(scene, 2)
	if marks[0] != nil {
		t.Errorf("the scene is marked: %v", marks[0])
	}
	if marks[1] == nil {
		t.Error("the paragraph is not marked")
	}

	links := s.ScreenLinks(scene, 2)
	if len(links) != 1 {
		t.Fatalf("links on the screen: %v, want the one", links)
	}
	if lm := s.LinkMarks(links[0], scene, 2); lm[0] != nil || lm[1] == nil {
		t.Errorf("link marks %v, want on the paragraph alone", lm)
	}
}
