package app

import (
	"reflect"
	"strings"
	"testing"

	cf "github.com/harleypig/termreader/internal/config"
	"github.com/harleypig/termreader/internal/testsupport"
)

// A block its style attribute hides is read and shown as one a class hides
// (#195, #292): the same lines, the same rows, and a link to it finds it
// hidden rather than gone.
//
// Falsifier: the parser leaving out the block with the style attribute (its
// line is gone from the parsed book, and with readerBookStyles off it is not
// shown), or the reader showing it with the hidden part on.
func TestInlineHiddenBlockAsByClass(t *testing.T) {
	bookWith := func(hidden string) []byte {
		body := `<p>Shown. See <a href="#hid">the hidden text</a>.</p><p id="hid" ` + hidden + `>Hidden text.</p>` +
			`<ul><li ` + hidden + `>Hidden item.</li><li>An item.</li></ul>`
		files := testsupport.BodiesFiles(testsupport.OPFMetadata(testsupport.Book{Title: "Hidden"}), body)
		for i := range files {
			if files[i].Name == "OEBPS/ch1.xhtml" {
				files[i].Content = []byte(testsupport.Stylesheet(string(files[i].Content), "hidden.css"))
			}
		}
		return testsupport.ZipFiles(t, append(files, testsupport.Text("OEBPS/hidden.css", ".gone { display: none; }\n")))
	}
	byClass, inline := bookWith(`class="gone"`), bookWith(`style="display: none"`)

	read := func(data []byte) *Book {
		book, err := ReadBookLooks(testsupport.TempFile(t, "links.epub", data), true)
		if err != nil {
			t.Fatal(err)
		}
		return book
	}
	want, got := read(byClass), read(inline)
	if !reflect.DeepEqual(got.parsed, want.parsed) {
		t.Errorf("the lines differ:\n%v\nwant:\n%v", got.parsed, want.parsed)
	}

	for _, c := range []struct {
		value string
		shown bool
	}{{"on", false}, {"looks", true}, {"off", true}} {
		var conf cf.Config
		if err := conf.SetOption("readerBookStyles = " + c.value); err != nil {
			t.Fatal(err)
		}
		rows, _ := shownBook(t, conf, got, 60)
		wantRows, _ := shownBook(t, conf, want, 60)
		if !reflect.DeepEqual(rows, wantRows) {
			t.Errorf("%s: rows %v, want %v", c.value, rows, wantRows)
		}
		shown := false
		for _, r := range rows {
			shown = shown || strings.Contains(r.Text, "Hidden text.")
		}
		if shown != c.shown {
			t.Errorf("%s: the hidden block shown %v, want %v", c.value, shown, c.shown)
		}
	}
}
