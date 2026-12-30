// native reads a book's metadata with the code compiled in.
package main

import (
	"bytes"
	"fmt"
	"os"

	"spike.invalid/wasmplugin/fb2meta"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: native book.fb2")
		os.Exit(2)
	}

	book, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	m, err := fb2meta.Read(bytes.NewReader(book))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("%+v\n", m)
}
