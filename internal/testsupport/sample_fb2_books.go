package testsupport

// The two sample books of the golden files of internal/fb2text, built with
// the FB2 parts (#129). They live here, not in the tests of fb2text, because
// the terminal tests of internal/termtest read them too: as the book a
// screen is checked against, and in Russian as the text of another
// alphabet. Change one and the golden file of its name changes with it, as
// do the rows the terminal tests pin.
//
// The Russian book opens with the first sentence of Anna Karenina, which is
// in the public domain: the one text of a real book in the tests. It stays,
// because the golden file and the terminal tests pin its rows.

// FB2Author returns an <author> with the names that are not empty, in the
// order of the description: first, middle and last.
func FB2Author(first, middle, last string) string {
	var names []string
	for _, n := range [][2]string{{"first-name", first}, {"middle-name", middle}, {"last-name", last}} {
		if n[1] != "" {
			names = append(names, Elem(n[0], n[1]))
		}
	}
	return Elem("author", names...)
}

// samplePara and sampleTitle shorten the elements the two books use most.
func samplePara(content ...string) string { return Elem("p", content...) }

func sampleTitle(paragraphs ...string) string { return Elem("title", paragraphs...) }

// EnglishBook is a book with something of every block: a title and an
// epigraph of the body, a chapter with its own epigraph, emphasis, a note,
// a line break in the source, an empty line, a word wider than any page, a
// subtitle, a poem and a quotation, then paragraphs with spaces at their
// ends and runs of spaces inside, and a body of notes.
func EnglishBook() []byte {
	return FictionBook(
		Elem("description",
			Elem("title-info",
				Elem("genre", "sf_history"),
				FB2Author("Jane", "Q.", "Doe"),
				Elem("book-title", "The Golden Sample"),
				Elem("annotation", samplePara("An annotation that is not part of the text.")),
				Elem("lang", "en"),
				Sequence("Samples", "3"),
			),
			Elem("document-info",
				Elem("author", Elem("nickname", "somebody")),
				Elem("program-used", "by hand"),
			),
		),
		FB2Body("",
			sampleTitle(samplePara("Jane Doe"), samplePara("The Golden Sample: a title that is rather longer than a narrow terminal is wide")),
			Elem("epigraph", samplePara("A short epigraph."), Elem("text-author", "Its Author")),
			FB2Section("",
				sampleTitle(samplePara("Chapter One")),
				Elem("epigraph",
					samplePara("An epigraph that is so long that it cannot fit into a single line of a narrow terminal and therefore has to be wrapped onto several lines."),
					Elem("text-author", "A Very Talkative Author"),
				),
				samplePara("The quick brown fox jumps over the lazy dog, and then keeps running through the forest until the paragraph is long enough to need wrapping at any sensible terminal width."),
				samplePara("A second paragraph with ", Elem("emphasis", "emphasised"), " and ", Elem("strong", "strong"),
					" words, a link", NoteLink("n1", "[1]"), " to a note, and\n      a line break in the source."),
				Elem("empty-line"),
				samplePara("Short."),
				samplePara("Averyveryveryverylongwordwithoutanyspacesatallthatiswiderthananynarrowterminalcouldeverbe and then some more words after it."),
				Elem("subtitle", "* * *"),
				Elem("poem", Elem("stanza", Elem("v", "First line of a poem,"), Elem("v", "second line of a poem."))),
				Elem("cite", samplePara("A quotation inside the text."), Elem("text-author", "Quoted Person")),
			),
			FB2Section("",
				sampleTitle(samplePara("Chapter Two")),
				samplePara("   Leading and trailing spaces,   and   several   spaces   inside.   "),
				samplePara("The last paragraph of the book."),
			),
		),
		FB2Body("notes",
			sampleTitle(samplePara("Notes")),
			FB2Section("n1", sampleTitle(samplePara("1")), samplePara("The text of the note.")),
		),
	)
}

// RussianBook is a book in Cyrillic: a title of the body, a chapter with an
// epigraph, a long paragraph, emphasis and strong words, and an empty line.
func RussianBook() []byte {
	return FictionBook(
		Elem("description",
			Elem("title-info",
				Elem("genre", "prose_classic"),
				FB2Author("Лев", "", "Толстой"),
				Elem("book-title", "Образец текста"),
				Elem("lang", "ru"),
				Sequence("Образцы", "1"),
			),
		),
		FB2Body("",
			sampleTitle(samplePara("Образец текста")),
			FB2Section("",
				sampleTitle(samplePara("Глава первая")),
				Elem("epigraph", samplePara("Короткий эпиграф."), Elem("text-author", "Автор эпиграфа")),
				samplePara("Все счастливые семьи похожи друг на друга, каждая несчастливая семья несчастлива по-своему. Этот абзац достаточно длинный, чтобы его пришлось переносить при любой разумной ширине терминала."),
				samplePara("Второй абзац с ", Elem("emphasis", "выделенным"), " и ", Elem("strong", "полужирным"), " словом."),
				Elem("empty-line"),
				samplePara("Коротко."),
			),
		),
	)
}
