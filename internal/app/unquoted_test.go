package app

import (
	"strings"
	"testing"

	cf "github.com/harleypig/termreader/internal/config"
)

// A quotation (<q>) whose styles put nothing in the place of a quotation
// mark is drawn without it (#292), with the layout part on; with it off,
// and where the styles put text there or give the marks back, the reader's
// own marks stay. The text and the places are the same either way.
//
// Goes red if the form's content does not reach the layout, if none is not
// told from a rule that is not there, if one side takes the other with it,
// or if a quotation takes the marks of the next one.
func TestQuotationMarksTheStylesTakeAway(t *testing.T) {
	css := `q.e::before, q.e::after { content: "" } q.n:before, q.n:after { content: ''; content: none }
q.b::before { content: "" } q.a::after { content: none } q.t::before { content: "« " }
q.r::before { content: ""; } q.r::before { content: open-quote; } q.u::before { color: red }`
	body := `<p>Empty <q class="e">one</q> here.</p><p>None <q class="n"><em>one</em> two</q> here.</p>` +
		`<p>Before <q class="b">one</q> here.</p><p>After <q class="a">one</q> here.</p>` +
		`<p>Text <q class="t">one</q> here.</p><p>Given <q class="r">back</q> here.</p>` +
		`<p>Unsaid <q class="u">one</q> here.</p><p>Two <i>x</i> <q>one</q> <q class="e">two</q> <q>three</q>.</p>` +
		`<p>Inside <q>one <q class="e">two</q> three</q>.</p><p>Broken <q class="e">one<br/>two</q>.</p>`
	book, err := ReadBookLooks(shortcutBook(t, css, shortcutDoc(`<link rel="stylesheet" href="s.css"/>`, body)), true)
	if err != nil {
		t.Fatal(err)
	}
	var on, off cf.Config
	if err := off.SetOption("readerBookStyles = boxes looks hidden"); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		conf cf.Config
		want []string
	}{
		{"on", on, []string{`Empty one here.`, `None one two here.`, `Before one" here.`, `After "one here.`,
			`Text "one" here.`, `Given "back" here.`, `Unsaid "one" here.`, `Two x "one" two "three".`,
			`Inside "one two three".`, `Broken one`, `two.`}},
		{"layout off", off, []string{`Empty "one" here.`, `None "one two" here.`, `Before "one" here.`, `After "one" here.`,
			`Text "one" here.`, `Given "back" here.`, `Unsaid "one" here.`, `Two x "one" "two" "three".`,
			`Inside "one "two" three".`, `Broken "one"`, `"two".`}},
	} {
		rows, _ := shownBook(t, tt.conf, book, 60)
		var got []string
		for _, r := range rows {
			if text := strings.TrimSpace(r.Text); text != "" {
				got = append(got, text)
			}
		}
		if strings.Join(got, "|") != strings.Join(tt.want, "|") {
			t.Errorf("%s: rows\n%q, want\n%q", tt.name, got, tt.want)
		}
		checkPlacesFound(t, tt.name, book.parsed, rows, nil)
	}
}
