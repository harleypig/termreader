package testsupport

import (
	"strings"
)

// Parts of an FB2 book written element by element (#129), for a test whose
// book has more than a Book describes: epigraphs, poems, quotations,
// subtitles, the inline tags, links to a given note, a cover and every part
// of the description. Each part returns its markup, and a part takes the
// markup inside it, so a book reads as the tree of its elements:
//
//	FictionBook(
//		Elem("description", Elem("title-info", Elem("book-title", "A Book"))),
//		FB2Body("", FB2Section("", Elem("p", "Some ", Elem("strong", "strong"), " words."))),
//	)
//
// Content is markup and is written as it is given: text with &, < or > in
// it is escaped by whoever writes it, or put in CDATA. An attribute value
// is escaped by the part that writes it. No part adds white space, so the
// text of a paragraph is exactly what its parts give.

// FictionBook returns an FB2 book in UTF-8 made of description, the markup
// of its <description>, and bodies, each the markup of a <body> and of
// anything after the bodies (a <binary>).
func FictionBook(description string, bodies ...string) []byte {
	var w strings.Builder
	w.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	w.WriteString(`<FictionBook xmlns="http://www.gribuser.ru/xml/fictionbook/2.0" xmlns:l="http://www.w3.org/1999/xlink">` + "\n")
	w.WriteString(description + "\n")
	for _, b := range bodies {
		w.WriteString(b + "\n")
	}
	w.WriteString("</FictionBook>\n")
	return []byte(w.String())
}

// Elem returns the element name with content inside it and no attribute:
// <name>content</name>, or <name/> with no content.
func Elem(name string, content ...string) string {
	return element(name, "", content)
}

// FB2Section returns a <section> with content, and the id a link lands on
// unless id is empty.
func FB2Section(id string, content ...string) string {
	return element("section", fb2Attr("id", id), content)
}

// FB2Body returns a <body> with content: the body of the text with an empty
// name, a body of notes with name "notes".
func FB2Body(name string, content ...string) string {
	return element("body", fb2Attr("name", name), content)
}

// Sequence returns a <sequence> of the description: a series by name, the
// number of the book in it unless number is empty, and a series inside it
// in inner, as FB2 allows.
func Sequence(name, number string, inner ...string) string {
	return element("sequence", fb2Attr("name", name)+fb2Attr("number", number), inner)
}

// NoteLink returns content as a link to the note with id: an <a> of type
// note, as a footnote mark is.
func NoteLink(id string, content ...string) string {
	return element("a", fb2Attr("l:href", "#"+id)+fb2Attr("type", "note"), content)
}

// Link returns content as a link to href, a place outside the book.
func Link(href string, content ...string) string {
	return element("a", fb2Attr("l:href", href), content)
}

// Image returns the picture with id: inside a paragraph, between blocks,
// or in a <coverpage>. A book that shows it carries it in PictureBinary,
// unless the test is about a picture that is not there.
func Image(id string) string {
	return element("image", fb2Attr("l:href", "#"+id), nil)
}

// PictureBinary returns the <binary> of the picture with id: an image/png
// of one pixel.
func PictureBinary(id string) string {
	return element("binary", fb2Attr("id", id)+fb2Attr("content-type", "image/png"), []string{pictureBase64})
}

// Style returns content in a <style> with name, and with xml:lang unless
// lang is empty.
func Style(name, lang string, content ...string) string {
	return element("style", fb2Attr("name", name)+fb2Attr("xml:lang", lang), content)
}

// CDATA returns text as a CDATA section: character data that is not
// markup, whatever it holds but "]]>". An empty one adds no text, and
// still splits the character data around it in two.
func CDATA(text string) string {
	return "<![CDATA[" + text + "]]>"
}

// fb2Attr returns the attribute name with value, escaped, after a space, or
// nothing if value is empty.
func fb2Attr(name, value string) string {
	if value == "" {
		return ""
	}
	return " " + name + `="` + xmlEscaper.Replace(value) + `"`
}

func element(name, attrs string, content []string) string {
	if len(content) == 0 {
		return "<" + name + attrs + "/>"
	}
	return "<" + name + attrs + ">" + strings.Join(content, "") + "</" + name + ">"
}
