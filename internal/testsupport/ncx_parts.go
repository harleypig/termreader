package testsupport

import (
	"fmt"
	"strings"
)

// Parts of an EPUB 2 table of contents written by hand (#129), for a test
// whose entries point where a Book's would not: into a document, at an
// element with an id, or at a document a Book has no section for. Like the
// FB2 parts, each part returns its markup and takes the markup inside it:
//
//	NCX("A Book",
//		NavPoint("n1", "Chapter One", "ch1.xhtml"),
//		NavPoint("n2", "The end of it", "ch1.xhtml#e"))
//
// PackageWithNCX names the NCX in the package file, as EPUB 2 asks.

// NCX returns an NCX file whose navMap holds points, each the markup of a
// navPoint, with the document title title.
func NCX(title string, points ...string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<ncx xmlns="http://www.daisy.org/z3986/2005/ncx/" version="2005-1">
  <docTitle><text>` + xmlEscaper.Replace(title) + `</text></docTitle>
  <navMap>
` + strings.Join(points, "\n") + `
  </navMap>
</ncx>
`
}

// NavPoint returns a navPoint with id that shows label and points at src,
// a document named relative to the NCX and an optional #fragment, with the
// points inner inside it.
func NavPoint(id, label, src string, inner ...string) string {
	return `<navPoint` + fb2Attr("id", id) + `><navLabel><text>` + xmlEscaper.Replace(label) +
		`</text></navLabel><content` + fb2Attr("src", src) + `/>` + strings.Join(inner, "") + `</navPoint>`
}

// PackageWithNCX returns PackageOf's package file with the NCX ncx, a file
// named relative to the package file, in its manifest as the item "ncx"
// and named by the spine's toc attribute.
func PackageWithNCX(metadata, ncx string, docs ...string) string {
	var manifest, spine strings.Builder
	fmt.Fprintf(&manifest, `    <item id="ncx" href="%s" media-type="application/x-dtbncx+xml"/>`+"\n", xmlEscaper.Replace(ncx))
	for i, doc := range docs {
		fmt.Fprintf(&manifest, `    <item id="doc%d" href="%s" media-type="application/xhtml+xml"/>`+"\n", i, doc)
		fmt.Fprintf(&spine, `    <itemref idref="doc%d"/>`+"\n", i)
	}
	return PackageFile(metadata+"\n", manifest.String(), ` toc="ncx"`, spine.String())
}
