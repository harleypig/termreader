package epub

import (
	"slices"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/fb2text"
)

// One selector passed over is told in the singular, more in the plural;
// -styles and the reader's notice both say it so. Falsifier: "1 selectors
// of kinds not read yet".
func TestPassedSelectorsCount(t *testing.T) {
	for n, want := range map[int]string{
		1: "1 selector of a kind not read yet (",
		2: "2 selectors of kinds not read yet (",
	} {
		if got := passedSelectors(n); !strings.HasPrefix(got, want) {
			t.Errorf("%d: %q, want it to begin %q", n, got, want)
		}
	}
}

// What stands in a selector's place and is none is told apart from a
// selector of a kind not read yet (#292).
//
// Falsifier: both counted as one, or a selector CSS has, of whatever kind,
// taken for none.
func TestUnparsedSelectorsAreToldApart(t *testing.T) {
	for _, valid := range []string{"a:hover", "p::first-line", `.a\:b`, "li:nth-child(2 of .x)", "a:not(:hover, [x=')'])",
		"div > p:lang(en)", "*|p:hover", "[a='b]']:hover", "::selection", "#a#b", "a:has(b c) ~ d"} {
		if !isSelector(valid) {
			t.Errorf("%q is taken for no selector", valid)
		}
	}
	for _, bad := range []string{"p..x", "###", "p >", "> p", "&", "50%", "p:", "p[", "p[]", "a:not(b", "p !x", ".1a:hover", "}p"} {
		if isSelector(bad) {
			t.Errorf("%q is taken for a selector", bad)
		}
	}

	_, table := styledForm(t, styledBook(t, "p..x, p:hover, ### { color: red }", "<p>X.</p>"))
	want := []fb2text.PassedOver{
		{What: "OEBPS/style.css", Why: passedSelectors(1)},
		{What: "OEBPS/style.css", Why: "2 selectors that cannot be read as CSS"},
	}
	if !slices.Equal(table.PassedOver, want) {
		t.Errorf("passed over %v, want %v", table.PassedOver, want)
	}
}
