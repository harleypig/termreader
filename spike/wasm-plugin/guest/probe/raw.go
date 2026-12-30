//go:build wasip1

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

//go:wasmimport wasi_snapshot_preview1 path_open
func pathOpen(dir int32, lookup uint32, path *byte, length uint32, oflags uint32,
	rights, inherited uint64, fdflags uint32, fd *int32) uint32

// readRaw asks the host to open a path exactly as it is given. os.ReadFile
// does not: Go's library tidies "../" away inside the module first, so it
// says nothing of what the host would have allowed. 3 is the first directory
// a module is handed; follow is the flag to follow symbolic links.
func readRaw(path string) error {
	const (
		firstDir = 3
		follow   = 1
		readable = 1 << 1
	)

	var fd int32

	errno := pathOpen(firstDir, follow, unsafe.StringData(path), uint32(len(path)), 0, readable, 0, 0, &fd)
	if errno != 0 {
		return syscall.Errno(errno)
	}
	defer syscall.Close(int(fd))

	b := make([]byte, 100)

	n, err := syscall.Read(int(fd), b)
	if err != nil {
		return err
	}

	fmt.Printf("read %d bytes\n", n)

	return nil
}
