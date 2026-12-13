package app

import (
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// Edges of the current entry and of going to an entry (issue #166) that
// contents_test.go leaves out.

// afterNestedBook writes an FB2 book whose Chapter A has text, then a
// section A.1, then more text of its own after A.1; then Chapter B.
func afterNestedBook(t *testing.T) string {
	t.Helper()
	e := testsupport.Elem
	paras := func(name string, n int) string {
		var b strings.Builder
		for _, p := range numberedParagraphs(name, n) {
			b.WriteString(e("p", p))
		}
		return b.String()
	}
	return testsupport.TempFile(t, "nested.fb2", testsupport.FictionBook(
		e("description", e("title-info", e("author", e("last-name", "Doe")), e("book-title", "Nested"))),
		testsupport.FB2Body("",
			testsupport.FB2Section("", e("title", e("p", "Chapter A")), paras("A before", 10),
				testsupport.FB2Section("", e("title", e("p", "Section A.1")), paras("A.1", 10)),
				paras("A after", 10)),
			testsupport.FB2Section("", e("title", e("p", "Chapter B")), paras("B", 10))),
	))
}

// Text of a section after a section nested in it is still in the nested
// one: a place has one entry, the last that begins at or before it, and the
// table says nothing of where an entry ends. The issue records this as
// rare and accepted; the test pins what the top line then says, so that a
// change to it is a decision rather than an accident.
//
// Red if the current entry is worked out from where entries end (it would
// be Chapter A) or if the entry after it leaks back (Chapter B early).
func TestCurrentEntryAfterANestedSection(t *testing.T) {
	_, confDir := newTestSession(t)
	writeSettings(t, confDir, "readerPages = one\nreaderTopLine = %{title}%( / %{chapter}%)\n")
	s, view := startAt(t, confDir, afterNestedBook(t), false, 100)

	for _, c := range []struct {
		text, want string
	}{
		{"A before, paragraph 5.", "Nested / Chapter A"},
		{"A.1, paragraph 5.", "Nested / Section A.1"},
		{"A after, paragraph 5.", "Nested / Section A.1"},
		{"B, paragraph 1.", "Nested / Chapter B"},
	} {
		if got := s.ReaderMoved(rowWith(t, s, c.text), view.Lines); got != c.want {
			t.Errorf("at %q the top line is %q, want %q", c.text, got, c.want)
		}
	}
}

// Going to the last entry, on the last screen of a short book, puts its
// title at the top and selects it; going back to the first entry ends the
// read-to-the-end state, as a key that moved back would; and the saved
// place is the first entry's.
//
// Red if going to an entry clamps the top to the last full screen (the
// title would not be at the top and CurrentEntry would be another), or if
// the read-to-the-end state sticks after the move back.
func TestGoToEntryLastThenFirst(t *testing.T) {
	_, confDir := newTestSession(t)
	writeSettings(t, confDir, "readerPages = one\n")
	s, _ := startAt(t, confDir, chaptersBook(t), false, 100)

	last := len(s.Contents()) - 1
	view := s.GoToEntry(last)
	if !strings.Contains(s.BookLine(view.Position), "%{title} 100%") || s.CurrentEntry() != last {
		t.Errorf("at the last entry the top line is %q and CurrentEntry %d", s.BookLine(view.Position), s.CurrentEntry())
	}
	if !s.completed() {
		t.Error("the last entry's screen does not complete the book")
	}

	view = s.GoToEntry(0)
	if strings.TrimSpace(s.BookLine(view.Position)) != "Chapter 1" || s.CurrentEntry() != 0 {
		t.Errorf("at the first entry the top line is %q and CurrentEntry %d", s.BookLine(view.Position), s.CurrentEntry())
	}
	if s.completed() || strings.HasPrefix(view.Title, "[100%]") {
		t.Errorf("back at the first entry the book is still read to its end: %q", view.Title)
	}
	saved := s.LastFileInfo()
	// the place of the entry, with the mark of its text (#173) as after
	// any move
	if want := s.book.toc.entries[0].place; saved.Place == nil || saved.Place.Paragraph != want.Paragraph ||
		saved.Place.Offset != want.Offset || saved.Place.Mark == "" {
		t.Errorf("the saved place is %+v, want the first entry's %+v", saved.Place, s.book.toc.entries[0].place)
	}
}
