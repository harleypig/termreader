package epub

import (
	"fmt"
	"strings"
	"testing"

	"github.com/harleypig/termreader/internal/testsupport"
)

// What the printout says of a stylesheet passed over is true. Falsifiers:
// the stylesheet that crosses the bound of the book said to be too large
// or not readable; a loop of imports through another stylesheet said to
// be a stylesheet importing itself.
func TestFormPassedOverSays(t *testing.T) {
	t.Run("past 16 MiB", func(t *testing.T) {
		// the linked stylesheet and sixteen it imports come to 100 bytes
		// under the bound of the book, so the seventeenth crosses it with
		// room left, rather than finding none
		var imports strings.Builder
		for i := range 17 {
			fmt.Fprintf(&imports, "@import \"s%d.css\";\n", i)
		}
		const rule = "*/ p { color: red }"
		each := (int(maxStyleTotal) - 100 - imports.Len()) / 16
		files := []testsupport.File{
			testsupport.Text("ch1.xhtml", testsupport.Stylesheet(testsupport.XHTML("", `<p>X.</p>`), "style.css")),
			testsupport.Text("style.css", imports.String()),
		}
		for i := range 17 {
			pad := each - len("/*") - len(rule)
			if i == 0 {
				pad += (int(maxStyleTotal) - 100 - imports.Len()) % 16
			}
			files = append(files, testsupport.Text(fmt.Sprintf("s%d.css", i), "/*"+strings.Repeat("x", pad)+rule))
		}
		_, table := styledForm(t, testsupport.OEBPS(t, testsupport.PackageOf(plainMetadata, "ch1.xhtml"), files...))
		var got string
		for _, p := range table.PassedOver {
			if p.What == "OEBPS/s16.css" {
				got = p.Why
			}
		}
		if got != "the stylesheets of the book are past 16 MiB" {
			t.Errorf("s16.css: %q; passed over %v", got, table.PassedOver)
		}
	})

	t.Run("loop through another", func(t *testing.T) {
		_, table := styledForm(t, testsupport.OEBPS(t, testsupport.PackageOf(plainMetadata, "ch1.xhtml"),
			testsupport.Text("ch1.xhtml", testsupport.Stylesheet(testsupport.XHTML("", `<p>X.</p>`), "style.css")),
			testsupport.Text("style.css", `@import "a.css"; p { color: red }`),
			testsupport.Text("a.css", `@import "b.css"; p { font-style: italic }`),
			testsupport.Text("b.css", `@import "a.css"; p { font-weight: bold }`)))
		passed := fmt.Sprint(table.PassedOver)
		if strings.Contains(passed, "imports itself") || !strings.Contains(passed, "OEBPS/a.css imported again by OEBPS/b.css, a loop of @import") {
			t.Errorf("passed over %s", passed)
		}
	})

	t.Run("itself", func(t *testing.T) {
		_, table := styledForm(t, styledBook(t, `@import "style.css"; p { color: red }`, `<p>X.</p>`))
		if passed := fmt.Sprint(table.PassedOver); !strings.Contains(passed, "OEBPS/style.css imports itself") {
			t.Errorf("passed over %s", passed)
		}
	})
}
