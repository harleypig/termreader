package fb2meta

import (
	"bytes"
	"strings"
)

// Sample makes a book with at least size bytes of paragraphs.
func Sample(size int) []byte {
	var b bytes.Buffer

	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<FictionBook xmlns="http://www.gribuser.ru/xml/fictionbook/2.0">
<description><title-info>
<genre>sf</genre>
<author><first-name>Ada</first-name><middle-name>B.</middle-name><last-name>Example</last-name></author>
<author><first-name>Карл</first-name><last-name>Пример</last-name></author>
<book-title>A Book for the Spike</book-title>
<annotation><p>` + strings.Repeat("What the book is about. ", 20) + `</p></annotation>
<lang>en</lang>
<sequence name="Spikes" number="2"/>
</title-info></description>
<body><section>
`)

	paragraph := "<p>" + strings.Repeat("Some <emphasis>plain</emphasis> words of a paragraph. ", 8) + "</p>\n"

	for written := 0; written < size; written += len(paragraph) {
		b.WriteString(paragraph)
	}

	b.WriteString("</section></body></FictionBook>\n")

	return b.Bytes()
}
