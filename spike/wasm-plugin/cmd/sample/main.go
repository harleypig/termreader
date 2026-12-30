// sample writes the book the spike reads.
package main

import (
	"fmt"
	"os"

	"spike.invalid/wasmplugin/fb2meta"
)

func main() {
	if _, err := os.Stdout.Write(fb2meta.Sample(100_000)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
