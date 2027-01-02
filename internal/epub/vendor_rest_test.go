package epub

import (
	"slices"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/fb2text"
	"github.com/harleypig/termreader/internal/testsupport"
)

// The prefixes of Internet Explorer and of Opera are taken off a property
// as the others are (#292; TestVendorForms has the rest).
//
// Falsifier: -ms- or -o- not among the prefixes, so that the look says
// nothing and the property is carried under its own name.
func TestVendorFormsMsAndO(t *testing.T) {
	for _, prefix := range []string{"-ms-", "-o-"} {
		t.Run(prefix, func(t *testing.T) {
			looks := blockLooks(t, "p { "+prefix+"text-transform: uppercase }", "<p>X.</p>")
			if s := lookOf(t, looks, "X."); s.Transform != "uppercase" || s.Other != "" {
				t.Errorf("%q, want capitals and nothing carried", s.Describe())
			}
		})
	}
}

// What is no selector is told apart from a selector of a kind not read yet
// in a <style> element of a page too, each under the name of that element
// (#292; TestUnparsedSelectorsAreToldApart has the linked stylesheet).
//
// Falsifier: a <style> element telling only the one kind, or neither.
func TestUnparsedSelectorsInAStyleElement(t *testing.T) {
	doc := testsupport.XHTML("", "<p>X.</p>")
	withStyle := strings.Replace(doc, "</head>", "<style>p..x, p:hover, p { color: red }</style></head>", 1)
	if withStyle == doc {
		t.Fatal("no end of a head in the document")
	}
	lines, table := styledForm(t, testsupport.OEBPS(t, testsupport.PackageOf(plainMetadata, "ch1.xhtml"),
		testsupport.Text("ch1.xhtml", withStyle)))
	want := []fb2text.PassedOver{
		{What: "<style> of OEBPS/ch1.xhtml", Why: passedSelectors(1)},
		{What: "<style> of OEBPS/ch1.xhtml", Why: "1 selector that cannot be read as CSS"},
	}
	if !slices.Equal(table.PassedOver, want) {
		t.Errorf("passed over %v, want %v", table.PassedOver, want)
	}
	// the rest of the list stays
	if s, _ := lineLook(t, lines, table, "X."); s.Color != "#ff0000" {
		t.Errorf("the look is %q, want red", s.Describe())
	}
}
