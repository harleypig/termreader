//go:build wasip1

// probe tries one thing a plugin might try, named by its first argument, and
// prints what it got.
package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"time"
)

func main() {
	what, on := os.Args[1], os.Args[2]

	if err := try(what, on); err != nil {
		fmt.Printf("error: %v\n", err)
	}
}

func try(what, on string) error {
	switch what {
	case "read":
		b, err := os.ReadFile(on)
		if err != nil {
			return err
		}

		fmt.Printf("read %d bytes\n", len(b))

	case "read-raw":
		return readRaw(on)

	case "write":
		if err := os.WriteFile(on, []byte("written by the module\n"), 0o600); err != nil {
			return err
		}

		fmt.Println("written")

	case "dial":
		c, err := net.DialTimeout("tcp", on, time.Second)
		if err != nil {
			return err
		}
		defer c.Close()

		b, err := io.ReadAll(c)
		fmt.Printf("read %q from the network\n", b)

		return err

	case "run":
		return exec.Command(on).Run()

	case "environment":
		fmt.Printf("%d variables\n", len(os.Environ()))

	case "panic":
		panic("a fault in the module")

	case "loop":
		for {
		}
	}

	return nil
}
