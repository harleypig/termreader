// isolation shows what a module reaches when it is handed nothing, and what
// it reaches when it is handed one thing.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental/sysfs"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: isolation auto|compiler|interpreter probe.wasm fetch.wasm")
		os.Exit(2)
	}

	if err := run(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var configs = map[string]func() wazero.RuntimeConfig{
	"auto":        wazero.NewRuntimeConfig,
	"compiler":    wazero.NewRuntimeConfigCompiler,
	"interpreter": wazero.NewRuntimeConfigInterpreter,
}

func run(engine, probeFile, fetchFile string) error {
	ctx := context.Background()

	newConfig, ok := configs[engine]
	if !ok {
		return fmt.Errorf("no engine %q", engine)
	}

	r := wazero.NewRuntimeWithConfig(ctx, newConfig().WithCloseOnContextDone(true))
	defer r.Close(ctx)

	wasi_snapshot_preview1.MustInstantiate(ctx, r)

	probe, err := compile(ctx, r, probeFile)
	if err != nil {
		return err
	}

	fetch, err := compile(ctx, r, fetchFile)
	if err != nil {
		return err
	}

	fmt.Println("== every function the probe asks its host for")

	for _, f := range probe.ImportedFunctions() {
		module, name, _ := f.Import()
		fmt.Printf("   %s.%s\n", module, name)
	}

	// Two directories: one to hand over, and one beside it to keep.
	dir, err := os.MkdirTemp("", "isolation-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	handed, kept := filepath.Join(dir, "handed"), filepath.Join(dir, "kept")
	secret := filepath.Join(kept, "secret.txt")

	err = errors.Join(
		os.Mkdir(handed, 0o700),
		os.Mkdir(kept, 0o700),
		os.WriteFile(filepath.Join(handed, "book.txt"), []byte("a book"), 0o600),
		os.WriteFile(secret, []byte("a secret!"), 0o600),
		os.Symlink(secret, filepath.Join(handed, "link.txt")),
	)
	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()

	var connections atomic.Int32

	go func() {
		for {
			c, err := listener.Accept()
			if err != nil {
				return
			}

			connections.Add(1)
			io.WriteString(c, "hello")
			c.Close()
		}
	}()

	address := listener.Addr().String()

	try := func(files wazero.FSConfig, what, on string) {
		fmt.Printf("   %-11s %-22s ", what, shown(on, dir, address))

		config := wazero.NewModuleConfig().WithName("").
			WithArgs("probe", what, on).WithStdout(os.Stdout)

		if files != nil {
			config = config.WithFSConfig(files)
		}

		// WithTimeout ends a module that does not end.
		limited, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()

		if _, err := r.InstantiateModule(limited, probe, config); err != nil {
			fmt.Printf("ended by the host: %v\n", err)
		}
	}

	fmt.Println("== handed nothing")
	try(nil, "read", secret)
	try(nil, "read", "/etc/passwd")
	try(nil, "read-raw", "../kept/secret.txt")
	try(nil, "write", filepath.Join(handed, "new.txt"))
	try(nil, "dial", address)
	try(nil, "run", "/bin/true")
	try(nil, "environment", "")

	files := []struct {
		name   string
		config wazero.FSConfig
	}{
		{"read-only, WithReadOnlyDirMount", wazero.NewFSConfig().WithReadOnlyDirMount(handed, "/")},
		{"read-only, os.Root", nil},
	}

	root, err := os.OpenRoot(handed)
	if err != nil {
		return err
	}
	defer root.Close()

	files[1].config = wazero.NewFSConfig().(sysfs.FSConfig).
		WithSysFSMount(&sysfs.ReadFS{FS: &sysfs.AdaptFS{FS: root.FS()}}, "/")

	for _, f := range files {
		fmt.Printf("== handed one directory, %s\n", f.name)
		try(f.config, "read", "/book.txt")
		try(f.config, "write", "/new.txt")
		try(f.config, "read", "../kept/secret.txt")
		try(f.config, "read-raw", "book.txt")
		try(f.config, "read-raw", "../kept/secret.txt")
		try(f.config, "read", "/link.txt")
		try(f.config, "read", "/etc/passwd")
		try(f.config, "dial", address)
	}

	fmt.Printf("== connections the listener saw so far: %d\n", connections.Load())

	fmt.Println("== a module that asks for a function to reach the network")
	fmt.Print("   not handed it: ")

	config := wazero.NewModuleConfig().WithName("").WithStdout(os.Stdout)

	if _, err := r.InstantiateModule(ctx, fetch, config); err != nil {
		fmt.Printf("ended by the host: %v\n", err)
	}

	_, err = r.NewHostModuleBuilder("spike").NewFunctionBuilder().
		WithFunc(func(_ context.Context, m api.Module, at, size uint32) uint32 {
			c, err := net.Dial("tcp", address)
			if err != nil {
				return 0
			}
			defer c.Close()

			b, _ := io.ReadAll(io.LimitReader(c, int64(size)))
			m.Memory().Write(at, b)

			return uint32(len(b))
		}).Export("fetch").Instantiate(ctx)
	if err != nil {
		return err
	}

	fmt.Print("   handed it:     ")

	if _, err := r.InstantiateModule(ctx, fetch, config); err != nil {
		return err
	}

	fmt.Printf("== connections the listener saw in all: %d\n", connections.Load())

	fmt.Println("== a module that fails")
	try(nil, "panic", "")
	try(nil, "loop", "")
	fmt.Println("   the host is still running")

	return nil
}

func compile(ctx context.Context, r wazero.Runtime, file string) (wazero.CompiledModule, error) {
	wasm, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	return r.CompileModule(ctx, wasm)
}

// shown shortens the paths and the address that differ from run to run.
func shown(on, dir, address string) string {
	if on == address {
		return "ADDRESS"
	}

	if rest, err := filepath.Rel(dir, on); err == nil && filepath.IsLocal(rest) {
		return "DIR/" + rest
	}

	return on
}
