package app

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// Following a link of the book and going back (issue #289): which links are
// on the screen, where each kind leads, and the places a jump leaves.

// followBook writes the book of links of the tests as FB2 or EPUB and
// returns its path.
func followBook(t *testing.T, format string) string {
	t.Helper()
	if format == "epub" {
		return testsupport.TempFile(t, "links.epub", testsupport.LinksEPUB(t, 60))
	}
	return testsupport.TempFile(t, "links.fb2", testsupport.LinksFB2(60))
}

// startLinks starts a session with the book of links of the tests as FB2
// or EPUB, its styles read as the program reads them, in a reader width
// characters wide and 20 rows high, with the settings settings.
func startLinks(t *testing.T, format, settings string, width int) *Session {
	t.Helper()
	_, confDir := newTestSession(t)
	if settings != "" {
		writeSettings(t, confDir, settings)
	}
	s := sessionIn(t, confDir, false)
	book, err := ReadBookLooks(s.ChooseBook(followBook(t, format)), s.ReadsForm())
	if err != nil {
		t.Fatalf("ReadBookLooks: %v", err)
	}
	if _, err := s.Start(book, width, 20); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return s
}

// linkText returns the text of a link.
func (s *Session) linkText(ref LinkRef) string {
	l, ok := s.linkOf(ref)
	if !ok {
		return ""
	}
	return s.book.parsed[ref.line].Text[l.Start:l.End]
}

// screenLinkTexts returns the texts of the links on the screen, in order.
func (s *Session) screenLinkTexts(top, rows int) []string {
	var texts []string
	for _, ref := range s.ScreenLinks(top, rows) {
		texts = append(texts, s.linkText(ref))
	}
	return texts
}

// linkNamed returns the link on the first screen whose text is text.
func (s *Session) linkNamed(t *testing.T, text string) LinkRef {
	t.Helper()
	for _, ref := range s.ScreenLinks(0, 20) {
		if s.linkText(ref) == text {
			return ref
		}
	}
	t.Fatalf("no link %q on the first screen: %q", text, s.screenLinkTexts(0, 20))
	return LinkRef{}
}

// topText returns the text of the row at the top of the reader.
func (s *Session) topText() string {
	return strings.TrimSpace(s.BookLine(s.position))
}

// The links on the first screen are those of the book, in the order they
// are read, FB2 and EPUB, at a narrow width and a wide one; the screen
// below them has none, and the screen of the note has the link back.
//
// Goes red if a link is missed or counted twice where it wraps over two
// rows, if the order is not that of the text, or if a link below the
// screen is taken.
func TestScreenLinks(t *testing.T) {
	want := map[string][]string{
		"fb2": {testsupport.LinkNote, testsupport.LinkSite, testsupport.LinkChapter, testsupport.LinkNowhere},
		"epub": {
			testsupport.LinkNote, testsupport.LinkSite, testsupport.LinkChapter, testsupport.LinkLost,
			testsupport.LinkNowhere, testsupport.LinkHidden,
		},
	}
	for _, format := range []string{"fb2", "epub"} {
		for _, width := range []int{25, 78} {
			t.Run(fmt.Sprintf("%s/%d", format, width), func(t *testing.T) {
				s := startLinks(t, format, "", width)
				if got := s.screenLinkTexts(0, 20); !slices.Equal(got, want[format]) {
					t.Errorf("the links of the first screen are %q, want %q", got, want[format])
				}
				if got := s.ScreenLinks(20, 20); len(got) != 0 {
					t.Errorf("the second screen has the links %q, want none", s.screenLinkTexts(20, 20))
				}
				if got := s.ScreenLinks(len(s.lines)-5, 5); len(got) == 0 && format == "fb2" {
					t.Error("the last rows have no link; the note's link back is there")
				}
			})
		}
	}
}

// A footnote mark goes to its note, a link to another chapter to its first
// line, and the note's link back to the mark; each is a jump, and going
// back retraces them, the last first, until there is nothing to go back
// to. Each move falls due to be saved.
//
// Goes red if a link inside the book does not move to its target, if a
// follow is not a move that is saved, or if GoBack does not go back to the
// place before, in the order of the jumps.
func TestFollowLinkAndGoBack(t *testing.T) {
	chapter := map[string]string{"fb2": testsupport.LinkedChapter, "epub": testsupport.LinkedNotes}
	for _, format := range []string{"fb2", "epub"} {
		t.Run(format, func(t *testing.T) {
			s := startLinks(t, format, "", 40)
			start := s.topText()

			got := s.FollowLink(s.linkNamed(t, testsupport.LinkNote))
			if !got.Moved || got.Notice != "" || !strings.HasPrefix(s.topText(), testsupport.LinkedNote) {
				t.Fatalf("the note mark: moved %v, notice %q, top %q; want the note at the top", got.Moved, got.Notice, s.topText())
			}
			if got.View.Position != s.position {
				t.Errorf("the view is at line %d, the session at %d", got.View.Position, s.position)
			}
			if !s.moved {
				t.Error("following a link is no move that falls due to be saved")
			}
			note := s.position

			var back LinkRef
			for _, ref := range s.ScreenLinks(s.position, 20) {
				if s.linkText(ref) == testsupport.LinkBack {
					back = ref
				}
			}
			if got := s.FollowLink(back); !got.Moved || !strings.HasPrefix(s.topText(), testsupport.LinkedMark) {
				t.Fatalf("the link back: moved %v, top %q; want the mark's paragraph", got.Moved, s.topText())
			}

			if got := s.FollowLink(s.linkNamed(t, testsupport.LinkChapter)); !got.Moved || !strings.HasPrefix(s.topText(), chapter[format]) {
				t.Fatalf("the chapter: moved %v, top %q; want %q", got.Moved, s.topText(), chapter[format])
			}

			for i, want := range []string{testsupport.LinkedMark, testsupport.LinkedNote, start} {
				if _, ok := s.GoBack(); !ok || !strings.HasPrefix(s.topText(), want) {
					t.Fatalf("going back %d: ok %v, top %q; want %q", i+1, ok, s.topText(), want)
				}
				if i == 1 && s.position != note {
					t.Errorf("back at the note on line %d, want %d", s.position, note)
				}
			}
			if _, ok := s.GoBack(); ok {
				t.Error("GoBack went back with no jump left")
			}
		})
	}
}

// A link out of the book, one to no place in it and one to a part its
// styles hide do not move, and say why; a link to a fragment that is in no
// element of its document goes to the start of the document and says so.
// With readerBookStyles off the hidden part is shown and the link goes to
// it.
//
// Goes red if any of the three moves or keeps a place to go back to, if
// the address of the link out is not in its notice, or if the lost
// fragment does not land at the document's start.
func TestFollowLinkThatDoesNotMove(t *testing.T) {
	for _, tt := range []struct {
		format, link, notice string
	}{
		{"fb2", testsupport.LinkSite, noticeOutward + testsupport.LinkSiteAddress},
		{"epub", testsupport.LinkSite, noticeOutward + testsupport.LinkSiteAddress},
		{"fb2", testsupport.LinkNowhere, noticeNowhere + "#nowhere"},
		{"epub", testsupport.LinkNowhere, noticeNowhere + "outside.xhtml#x"},
		{"epub", testsupport.LinkHidden, noticeHiddenTarget},
	} {
		t.Run(tt.format+"/"+tt.link, func(t *testing.T) {
			s := startLinks(t, tt.format, "", 40)
			before := s.place
			got := s.FollowLink(s.linkNamed(t, tt.link))
			if got.Moved || got.Notice != tt.notice || s.place != before || s.moved || len(s.back) != 0 {
				t.Errorf("moved %v, notice %q, place %v (was %v), back %v; want no move and %q",
					got.Moved, got.Notice, s.place, before, s.back, tt.notice)
			}
		})
	}

	t.Run("epub/lost fragment", func(t *testing.T) {
		s := startLinks(t, "epub", "", 40)
		got := s.FollowLink(s.linkNamed(t, testsupport.LinkLost))
		if !got.Moved || got.Notice != noticeFallback || !strings.HasPrefix(s.topText(), testsupport.LinkedNotes) {
			t.Errorf("moved %v, notice %q, top %q; want the start of the notes and %q", got.Moved, got.Notice, s.topText(), noticeFallback)
		}
	})

	t.Run("epub/hidden part shown", func(t *testing.T) {
		s := startLinks(t, "epub", "readerBookStyles = off\n", 40)
		got := s.FollowLink(s.linkNamed(t, testsupport.LinkHidden))
		if !got.Moved || !strings.HasPrefix(s.topText(), "Hidden text.") {
			t.Errorf("moved %v, notice %q, top %q; want the hidden paragraph shown at the top", got.Moved, got.Notice, s.topText())
		}
	})
}

// The marks of a link cover the characters of its text and nothing else,
// over the rows it is broken across.
//
// Goes red if a character next to the link is marked, or one of its text
// is not.
func TestLinkMarks(t *testing.T) {
	s := startLinks(t, "epub", "", 25)
	for _, text := range []string{testsupport.LinkSite, testsupport.LinkChapter, testsupport.LinkHidden} {
		var marked strings.Builder
		for i, row := range s.LinkMarks(s.linkNamed(t, text), 0, 20) {
			marked.WriteByte(' ')
			chars := []rune(s.BookLine(i))
			for k, m := range row {
				if m {
					marked.WriteRune(chars[k])
				}
			}
		}
		if got := strings.Join(strings.Fields(marked.String()), " "); got != text {
			t.Errorf("the marks of %q cover %q", text, got)
		}
	}
	if got := s.LinkMarks(LinkRef{line: -1}, 0, 20); got != nil {
		t.Errorf("a link that is none has marks %v", got)
	}
}

// Every jump keeps the place it leaves: an entry of the table of contents,
// and a jump the display makes itself (JumpFrom, Jumped), but not one that
// did not move. A book that is set starts with nothing to go back to, and
// the oldest place is dropped past backLimit.
//
// Goes red if the table of contents keeps no place, if a jump that stays
// keeps one, if another book inherits the places, or if the list grows
// past its limit.
func TestJumpsKeepThePlaceLeft(t *testing.T) {
	s := startLinks(t, "fb2", "", 40)
	start := s.place

	if len(s.Contents()) < 2 {
		t.Fatalf("the book has %d entries; the test needs two", len(s.Contents()))
	}
	s.GoToEntry(1)
	if len(s.back) != 1 || s.back[0] != start {
		t.Fatalf("after the table of contents the places to go back to are %v, want [%v]", s.back, start)
	}

	from := s.JumpFrom()
	s.Jumped(from)
	if len(s.back) != 1 {
		t.Errorf("a jump that did not move kept a place: %v", s.back)
	}

	from = s.JumpFrom()
	s.ReaderMoved(5, len(s.lines))
	s.Jumped(from)
	if len(s.back) != 2 || s.back[1] != from.place {
		t.Errorf("a jump of the display kept %v, want %v last", s.back, from.place)
	}

	for i := range backLimit + 10 {
		from := s.JumpFrom()
		s.ReaderMoved(i%2, len(s.lines))
		s.Jumped(from)
	}
	if len(s.back) != backLimit {
		t.Errorf("%d places to go back to, want at most %d", len(s.back), backLimit)
	}

	other, err := ReadBook(testsupport.TempFile(t, "other.fb2", testsupport.LinksFB2(3)))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.setBook(other, 40); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.GoBack(); ok || len(s.back) != 0 {
		t.Errorf("another book can go back to %v", s.back)
	}
}
