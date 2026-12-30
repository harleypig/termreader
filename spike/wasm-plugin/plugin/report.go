package plugin

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"runtime"
	"time"

	"spike.invalid/wasmplugin/fb2meta"
)

// Report loads a module, reads one book with it and writes what happened.
func Report(ctx context.Context, w io.Writer, engine string, wasm, book []byte) error {
	fmt.Fprintf(w, "host %s/%s, engine %s\n", runtime.GOOS, runtime.GOARCH, engine)

	began := time.Now()

	h, err := Load(ctx, engine, wasm)
	if err != nil {
		return err
	}
	defer h.Close(ctx)

	loaded := time.Now()

	i, err := h.Start(ctx)
	if err != nil {
		return err
	}

	started := time.Now()

	m, err := i.ReadMeta(ctx, book)
	if err != nil {
		return err
	}

	fmt.Fprintf(w, "%+v\n", m)
	fmt.Fprintf(w, "load %v, start %v, first call %v\n",
		loaded.Sub(began), started.Sub(loaded), time.Since(started))

	began = time.Now()

	if _, err := i.TextLength(ctx, book); err != nil {
		return err
	}

	module := time.Since(began)
	began = time.Now()

	if _, err := fb2meta.TextLength(bytes.NewReader(book)); err != nil {
		return err
	}

	fmt.Fprintf(w, "whole book, %d bytes: module %v, compiled in %v\n",
		len(book), module, time.Since(began))

	return nil
}
