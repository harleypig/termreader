//go:build wasip1

// fetch reaches the network in the only way a module can: by a function it
// asks its host for.
package main

import "fmt"

//go:wasmimport spike fetch
func fetch(buf *byte, size uint32) uint32

func main() {
	buf := make([]byte, 100)
	n := fetch(&buf[0], uint32(len(buf)))
	fmt.Printf("read %q from the network\n", buf[:n])
}
