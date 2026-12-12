package fb2text

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// The books of the golden files, built when a test runs (#129). Each is the
// book the golden file of its name was made from, element for element: the
// golden file is what a reviewer reads, and the book says what it is about.
//
// english.fb2 and russian.fb2 are still kept in testdata, as the books the
// terminal tests of internal/termtest read by path; no test here reads
// them. Whatever changes in a book here does not change those files.

// goldenBooks are the books of the golden files, by name.
var goldenBooks = map[string]func() []byte{
	"english":     englishBook,
	"russian":     russianBook,
	"inline":      inlineBook,
	"description": descriptionBook,
}

// goldenBookNames returns the names of goldenBooks in the order of their
// names, the order the files of testdata were read in, so that the seeds of
// the fuzz tests keep their numbers.
func goldenBookNames() []string { return slices.Sorted(maps.Keys(goldenBooks)) }

// goldenFB2 writes the golden book name to a file of its own and returns
// its path.
func goldenFB2(t *testing.T, name string) string {
	t.Helper()
	book, ok := goldenBooks[name]
	if !ok {
		t.Fatalf("no golden book %q", name)
	}
	return testsupport.WriteFile(t, filepath.Join(t.TempDir(), name+".fb2"), book())
}

// Shorthands of the elements the golden books use most.
var elem = testsupport.Elem

func para(content ...string) string { return elem("p", content...) }

func fb2Title(paragraphs ...string) string { return elem("title", paragraphs...) }

func fullAuthor(first, middle, last string) string {
	var names []string
	for _, n := range [][2]string{{"first-name", first}, {"middle-name", middle}, {"last-name", last}} {
		if n[1] != "" {
			names = append(names, elem(n[0], n[1]))
		}
	}
	return elem("author", names...)
}

// englishBook is a book with something of every block: a title and an
// epigraph of the body, a chapter with its own epigraph, emphasis, a note,
// a line break in the source, an empty line, a word wider than any page, a
// subtitle, a poem and a quotation, then paragraphs with spaces at their
// ends and runs of spaces inside, and a body of notes.
func englishBook() []byte {
	return testsupport.FictionBook(
		elem("description",
			elem("title-info",
				elem("genre", "sf_history"),
				fullAuthor("Jane", "Q.", "Doe"),
				elem("book-title", "The Golden Sample"),
				elem("annotation", para("An annotation that is not part of the text.")),
				elem("lang", "en"),
				testsupport.Sequence("Samples", "3"),
			),
			elem("document-info",
				elem("author", elem("nickname", "somebody")),
				elem("program-used", "by hand"),
			),
		),
		testsupport.FB2Body("",
			fb2Title(para("Jane Doe"), para("The Golden Sample: a title that is rather longer than a narrow terminal is wide")),
			elem("epigraph", para("A short epigraph."), elem("text-author", "Its Author")),
			testsupport.FB2Section("",
				fb2Title(para("Chapter One")),
				elem("epigraph",
					para("An epigraph that is so long that it cannot fit into a single line of a narrow terminal and therefore has to be wrapped onto several lines."),
					elem("text-author", "A Very Talkative Author"),
				),
				para("The quick brown fox jumps over the lazy dog, and then keeps running through the forest until the paragraph is long enough to need wrapping at any sensible terminal width."),
				para("A second paragraph with ", elem("emphasis", "emphasised"), " and ", elem("strong", "strong"),
					" words, a link", testsupport.NoteLink("n1", "[1]"), " to a note, and\n      a line break in the source."),
				elem("empty-line"),
				para("Short."),
				para("Averyveryveryverylongwordwithoutanyspacesatallthatiswiderthananynarrowterminalcouldeverbe and then some more words after it."),
				elem("subtitle", "* * *"),
				elem("poem", elem("stanza", elem("v", "First line of a poem,"), elem("v", "second line of a poem."))),
				elem("cite", para("A quotation inside the text."), elem("text-author", "Quoted Person")),
			),
			testsupport.FB2Section("",
				fb2Title(para("Chapter Two")),
				para("   Leading and trailing spaces,   and   several   spaces   inside.   "),
				para("The last paragraph of the book."),
			),
		),
		testsupport.FB2Body("notes",
			fb2Title(para("Notes")),
			testsupport.FB2Section("n1", fb2Title(para("1")), para("The text of the note.")),
		),
	)
}

// russianBook is a book in Cyrillic: a title of the body, a chapter with an
// epigraph, a long paragraph, emphasis and strong words, and an empty line.
func russianBook() []byte {
	return testsupport.FictionBook(
		elem("description",
			elem("title-info",
				elem("genre", "prose_classic"),
				fullAuthor("Лев", "", "Толстой"),
				elem("book-title", "Образец текста"),
				elem("lang", "ru"),
				testsupport.Sequence("Образцы", "1"),
			),
		),
		testsupport.FB2Body("",
			fb2Title(para("Образец текста")),
			testsupport.FB2Section("",
				fb2Title(para("Глава первая")),
				elem("epigraph", para("Короткий эпиграф."), elem("text-author", "Автор эпиграфа")),
				para("Все счастливые семьи похожи друг на друга, каждая несчастливая семья несчастлива по-своему. Этот абзац достаточно длинный, чтобы его пришлось переносить при любой разумной ширине терминала."),
				para("Второй абзац с ", elem("emphasis", "выделенным"), " и ", elem("strong", "полужирным"), " словом."),
				elem("empty-line"),
				para("Коротко."),
			),
		),
	)
}

// inlineBook is a book of the tags inside a line: notes and links at the
// start, in the middle and at the end of a paragraph, in a title, an
// epigraph, a subtitle, a poem and a quotation; sub, sup, strikethrough,
// code and style, alone, inside emphasis and inside each other; tags with
// nothing but a space or a line break between them; and pictures between
// paragraphs and at every place in one. The description has a note in its
// annotation and a cover, neither of which is text of the book.
func inlineBook() []byte {
	n1 := testsupport.NoteLink("n1", "[1]")
	n2 := testsupport.NoteLink("n2", "[2]")
	site := func(content ...string) string { return testsupport.Link("http://example.com/", content...) }
	foreign := func(text string) string { return testsupport.Style("foreign lang", "la", text) }
	picture := testsupport.Image("picture.png")
	return testsupport.FictionBook(
		elem("description",
			elem("title-info",
				elem("genre", "reference"),
				fullAuthor("Ann", "", "Inline"),
				elem("book-title", "Tags Inside a Line"),
				elem("annotation", para("An annotation with a link", n1, " that is not part of the text.")),
				elem("coverpage", testsupport.Image("cover.png")),
				elem("lang", "en"),
				testsupport.Sequence("Inline", "1"),
			),
		),
		testsupport.FB2Body("",
			fb2Title(para("Tags Inside a Line", n1)),
			elem("epigraph",
				para("An epigraph with a note", n2, " in it."),
				elem("text-author", "Its Author", elem("sup", "3")),
			),
			testsupport.FB2Section("",
				fb2Title(para(n1, " Links")),
				para(site("A link"), " starts this paragraph."),
				para("In the middle of this paragraph there is a note", n1, " and the text goes on after it."),
				para("This paragraph ends with a note", n2),
				para("Two notes in one paragraph: the first", n1, " and the second", n2, ", and some text after them."),
				para(n1),
				para("A link ", elem("emphasis", "inside", n1, " emphasis"), ", and ", site("a link with ", elem("strong", "strong"), " words"), " in it."),
				picture,
				para("A paragraph after a picture that stands between paragraphs."),
			),
			testsupport.FB2Section("",
				fb2Title(para("Other tags")),
				para(elem("sub", "Sub"), " at the start, H", elem("sub", "2"), "O in the middle, and at the end x", elem("sub", "i")),
				para(elem("sup", "Sup"), " at the start, E = mc", elem("sup", "2"), " in the middle, and at the end x", elem("sup", "n")),
				para(elem("strikethrough", "Struck"), " at the start, a ", elem("strikethrough", "struck out"), " word in the middle, and at the end ", elem("strikethrough", "struck")),
				para(elem("code", "Code"), " at the start, a call of ", elem("code", "ParseBook(name, true)"), " in the middle, and at the end ", elem("code", "nil")),
				para(foreign("Style"), " at the start, a ", foreign("lorem ipsum"), " in the middle, and at the end ", foreign("finis")),
				para("All of them ", elem("emphasis", "inside emphasis: x", elem("sub", "1"), ", y", elem("sup", "2"), ", ",
					elem("strikethrough", "struck"), ", ", elem("code", "code"), ", ", testsupport.Style("s", "", "style")), " and after it."),
				para("Tags in tags: ", elem("code", "a", elem("sub", "i", elem("sup", "2"))), ", and that is all."),
				para(elem("emphasis", "Emphasis"), " ", elem("strong", "strong"), " ", n1, " ", n2, " ", elem("sub", "sub"), " ", elem("sup", "sup"), " ", elem("code", "code"), ": tags with nothing but a space between them."),
				para("A line break between two tags, ", elem("emphasis", "one"), "\n      ", elem("strong", "two"),
					", and a space between the last tag and the end: ", elem("strikethrough", "three"), " "),
				elem("empty-line"),
				para(picture, "A picture starts this paragraph."),
				para("A picture ", picture, " in the middle of a paragraph, and a picture", picture, ", right before a comma."),
				para("A picture ends this paragraph.", picture),
				elem("subtitle", "A subtitle with a note", n2),
				elem("poem",
					elem("stanza",
						elem("v", "A line of a poem with a note,", n1),
						elem("v", "and a ", elem("emphasis", "second"), " line with x", elem("sup", "2"), " in it."),
					),
					elem("text-author", "The Poet", n2),
				),
				elem("cite",
					para("A quotation", n1, " inside the text."),
					elem("text-author", "Quoted ", elem("strikethrough", "Person"), " Author"),
				),
				para("The last paragraph of the book."),
			),
		),
		testsupport.FB2Body("notes",
			fb2Title(para("Notes")),
			testsupport.FB2Section("n1", fb2Title(para("1")), para("The first note, with a ", site("link"), " in it.")),
			testsupport.FB2Section("n2", fb2Title(para("2")), para("The second note.")),
		),
		testsupport.PictureBinary("picture.png"),
	)
}

// descriptionBook is a book whose description has everything FB2 allows
// and a reader must pass over: two genres, an author with a nickname only
// before the one a reader gives, a middle name, an annotation, the
// languages of the book and of its original, a translator, a series in the
// series, a second series, the description of the original, of the file
// and of the printed book. Its text has paragraphs of a non-breaking space,
// emphasis with its spaces inside, and CDATA, empty and not.
func descriptionBook() []byte {
	const nbsp = "&#160;"
	return testsupport.FictionBook(
		elem("description",
			elem("title-info",
				elem("genre", "sf_space"),
				elem("genre", "adventure"),
				elem("author", elem("nickname", "anon")),
				fullAuthor("Ann", "B.", "First"),
				fullAuthor("Carl", "", "Second"),
				elem("book-title", "A Full Description"),
				elem("annotation", para("The annotation is not text of the book."), para(nbsp)),
				elem("lang", "en"),
				elem("src-lang", "ru"),
				elem("translator", elem("first-name", "Dora"), elem("last-name", "Translator")),
				testsupport.Sequence("  The Book's Own   Series ", "2", testsupport.Sequence("Part Two", "1")),
				testsupport.Sequence("Another Series", "7"),
			),
			elem("src-title-info",
				elem("genre", "prose"),
				fullAuthor("Анна", "", "Первая"),
				elem("book-title", "Полное описание"),
				elem("lang", "ru"),
				testsupport.Sequence("Серия оригинала", "2"),
			),
			elem("document-info",
				fullAuthor("File", "", "Maker"),
				elem("program-used", "hand"),
				elem("date", "2026-11-30"),
				elem("id", "description-sample"),
				elem("version", "1.0"),
			),
			elem("publish-info",
				elem("book-name", "A Full Description, Paperback"),
				elem("publisher", "Publisher"),
				elem("year", "2026"),
				testsupport.Sequence("The Publisher's Library", "40"),
			),
		),
		testsupport.FB2Body("",
			fb2Title(para("A Full Description"), para(nbsp), para("A book in two series, by two authors")),
			testsupport.FB2Section("",
				fb2Title(para("Empty lines")),
				para("This paragraph is followed by one that holds nothing but a non-breaking space."),
				para(nbsp),
				para("That was an empty line, like the next one, which is asked for with a tag."),
				elem("empty-line"),
				para("A non-breaking space between a number and its unit stays: 10"+nbsp+"km."),
			),
			testsupport.FB2Section("",
				fb2Title(para("Emphasis and its spaces")),
				para("Here", elem("emphasis", " the emphasis "), "has its spaces inside, and ", elem("strong", " here "), " on both sides."),
			),
			testsupport.FB2Section("",
				fb2Title(para("Character data")),
				para("An empty section of character data adds noth", testsupport.CDATA(""), "ing, and one with text is text: ",
					testsupport.CDATA("if a < b && b > c"), "."),
			),
		),
	)
}
