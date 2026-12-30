// hosted reads a book's metadata through a WebAssembly module.
package main

import (
	"context"
	"fmt"
	"os"

	"spike.invalid/wasmplugin/plugin"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: hosted auto|compiler|interpreter plugin.wasm book.fb2")
		os.Exit(2)
	}

	if err := run(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(engine, module, file string) error {
	wasm, err := os.ReadFile(module)
	if err != nil {
		return err
	}

	book, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	return plugin.Report(context.Background(), os.Stdout, engine, wasm, book)
}
