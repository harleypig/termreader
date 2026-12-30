// Package fb2meta is the small job the spike puts behind an interface:
// reading the title and the authors of an FB2 book. The same code is
// compiled into the host program and into the WebAssembly module, so the
// two can be timed against each other.
package fb2meta

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Meta is what the job returns.
type Meta struct {
	Title   string
	Authors []string
}

// Read returns the title and the authors of an FB2 book. It stops at the end
// of the title-info element, so the length of the book does not matter.
// UTF-8 only.
func Read(r io.Reader) (Meta, error) {
	d := xml.NewDecoder(r)

	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return Meta{}, errors.New("no title-info element")
		}

		if err != nil {
			return Meta{}, fmt.Errorf("reading the description: %w", err)
		}

		start, ok := tok.(xml.StartElement)
		if !ok || start.Name.Local != "title-info" {
			continue
		}

		var info struct {
			Title   string `xml:"book-title"`
			Authors []struct {
				First  string `xml:"first-name"`
				Middle string `xml:"middle-name"`
				Last   string `xml:"last-name"`
			} `xml:"author"`
		}

		if err := d.DecodeElement(&info, &start); err != nil {
			return Meta{}, fmt.Errorf("reading title-info: %w", err)
		}

		m := Meta{Title: strings.TrimSpace(info.Title)}

		for _, a := range info.Authors {
			name := strings.Join(strings.Fields(a.First+" "+a.Middle+" "+a.Last), " ")
			m.Authors = append(m.Authors, name)
		}

		return m, nil
	}
}

// TextLength walks the whole book and returns how many bytes of text it
// holds. It stands in for the heavier job of a plugin that reads a format.
func TextLength(r io.Reader) (int, error) {
	d := xml.NewDecoder(r)
	n := 0

	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return n, nil
		}

		if err != nil {
			return 0, err
		}

		if text, ok := tok.(xml.CharData); ok {
			n += len(text)
		}
	}
}
