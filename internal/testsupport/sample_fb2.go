package testsupport

// SampleFB2 is the sample book of the tests of internal/app and
// cmd/termreader (#129): Jane Doe's Sample Book, sf, in English, number 1
// of the series Samples, and one section, Chapter One, of a paragraph that
// wraps at any width, a paragraph with an emphasised and a strong word, an
// empty line and a last paragraph. Tests in both packages pin what a
// reader gives of it, its description and its rows, so a change here is a
// change to all of them.
//
// Each element begins a line of its own, so the file has the lines of the
// kept book it replaces: the tests that cut it name the line a cut is on
// (internal/app's TestAddBooksNoBookOrDamaged).
func SampleFB2() []byte {
	nl := "\n"
	return FictionBook(
		Elem("description", nl, Elem("title-info", nl,
			Elem("genre", "sf"), nl,
			Elem("author", nl, Elem("first-name", "Jane"), nl, Elem("last-name", "Doe"), nl), nl,
			Elem("book-title", "Sample Book"), nl,
			Elem("lang", "en"), nl,
			Sequence("Samples", "1"), nl), nl),
		FB2Body("", nl, FB2Section("", nl,
			Elem("title", nl, Elem("p", "Chapter One"), nl), nl,
			Elem("p", "The quick brown fox jumps over the lazy dog, and then keeps running through the forest until the paragraph is long enough to need wrapping at any sensible terminal width."), nl,
			Elem("p", "A second paragraph with ", Elem("emphasis", "emphasised"), " and ", Elem("strong", "strong"), " words."), nl,
			Elem("empty-line"), nl,
			Elem("p", "Final paragraph."), nl), nl),
	)
}
