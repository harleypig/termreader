//go:build js

// browser is hosted for a web page, where there are no files: the page puts
// the module and the book in two variables and shows what comes back.
package main

import (
	"context"
	"strings"
	"syscall/js"

	"spike.invalid/wasmplugin/plugin"
)

func main() {
	var out strings.Builder

	if err := plugin.Report(context.Background(), &out, "auto", bytesOf("module"), bytesOf("book")); err != nil {
		out.WriteString("error: " + err.Error())
	}

	js.Global().Get("document").Get("body").Set("textContent", out.String())
}

func bytesOf(name string) []byte {
	v := js.Global().Get(name)
	b := make([]byte, v.Length())
	js.CopyBytesToGo(b, v)

	return b
}
