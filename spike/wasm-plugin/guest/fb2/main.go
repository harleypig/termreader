//go:build wasip1

// The plugin: a module that is handed the bytes of a book and hands back its
// metadata as JSON. It is a library (a "reactor"), so it stays loaded
// between calls.
package main

import (
	"bytes"
	"encoding/json"
	"unsafe"

	"spike.invalid/wasmplugin/fb2meta"
)

// in and out are package variables so that the garbage collector keeps them
// while the host reads and writes them.
var in, out []byte

func main() {}

//go:wasmexport alloc
func alloc(size uint32) unsafe.Pointer {
	if uint32(cap(in)) < size {
		in = make([]byte, size)
	}

	in = in[:size]

	return unsafe.Pointer(unsafe.SliceData(in))
}

//go:wasmexport read_meta
func readMeta() uint64 {
	m, err := fb2meta.Read(bytes.NewReader(in))
	return answer(m, err)
}

//go:wasmexport text_length
func textLength() uint64 {
	n, err := fb2meta.TextLength(bytes.NewReader(in))
	return answer(n, err)
}

// answer leaves the result as JSON in out and returns its address in the
// upper and its length in the lower 32 bits.
func answer(value any, err error) uint64 {
	reply := struct {
		Value any
		Error string
	}{Value: value}

	if err != nil {
		reply.Error = err.Error()
	}

	out, _ = json.Marshal(reply)

	return uint64(uintptr(unsafe.Pointer(unsafe.SliceData(out))))<<32 | uint64(len(out))
}
