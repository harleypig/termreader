// Package plugin is the host's side: it loads a module and calls it.
package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"spike.invalid/wasmplugin/fb2meta"
)

// Config returns the runtime's configuration for an engine: "auto",
// "compiler" or "interpreter".
func Config(engine string) (wazero.RuntimeConfig, error) {
	switch engine {
	case "auto":
		return wazero.NewRuntimeConfig(), nil

	case "compiler":
		return wazero.NewRuntimeConfigCompiler(), nil

	case "interpreter":
		return wazero.NewRuntimeConfigInterpreter(), nil

	default:
		return nil, fmt.Errorf("no engine %q", engine)
	}
}

// Host holds one compiled module.
type Host struct {
	runtime  wazero.Runtime
	compiled wazero.CompiledModule
}

// Load prepares a module. Nothing of it has run yet.
func Load(ctx context.Context, engine string, wasm []byte) (*Host, error) {
	config, err := Config(engine)
	if err != nil {
		return nil, err
	}

	return LoadWith(ctx, config, wasm)
}

// LoadWith is Load with a configuration of the caller's.
func LoadWith(ctx context.Context, config wazero.RuntimeConfig, wasm []byte) (*Host, error) {
	r := wazero.NewRuntimeWithConfig(ctx, config)

	if _, err := wasi_snapshot_preview1.Instantiate(ctx, r); err != nil {
		return nil, errors.Join(err, r.Close(ctx))
	}

	compiled, err := r.CompileModule(ctx, wasm)
	if err != nil {
		return nil, errors.Join(err, r.Close(ctx))
	}

	return &Host{runtime: r, compiled: compiled}, nil
}

// Close frees everything the host holds.
func (h *Host) Close(ctx context.Context) error { return h.runtime.Close(ctx) }

// Instance is one running copy of the module, with a memory of its own.
type Instance struct{ module api.Module }

// Start makes an instance and runs the module's start-up code. The module is
// handed nothing: no directory, no environment, no output.
func (h *Host) Start(ctx context.Context) (*Instance, error) {
	config := wazero.NewModuleConfig().WithName("").WithStartFunctions("_initialize")

	m, err := h.runtime.InstantiateModule(ctx, h.compiled, config)
	if err != nil {
		return nil, err
	}

	return &Instance{m}, nil
}

// Close ends the instance.
func (i *Instance) Close(ctx context.Context) error { return i.module.Close(ctx) }

// MemorySize returns the size of the instance's memory in bytes.
func (i *Instance) MemorySize() uint32 { return i.module.Memory().Size() }

// ReadMeta is fb2meta.Read, done by the module.
func (i *Instance) ReadMeta(ctx context.Context, book []byte) (fb2meta.Meta, error) {
	var m fb2meta.Meta
	err := i.call(ctx, "read_meta", book, &m)

	return m, err
}

// TextLength is fb2meta.TextLength, done by the module.
func (i *Instance) TextLength(ctx context.Context, book []byte) (int, error) {
	var n int
	err := i.call(ctx, "text_length", book, &n)

	return n, err
}

func (i *Instance) call(ctx context.Context, name string, book []byte, value any) error {
	at, err := i.module.ExportedFunction("alloc").Call(ctx, uint64(len(book)))
	if err != nil {
		return err
	}

	if !i.module.Memory().Write(uint32(at[0]), book) {
		return errors.New("the module's buffer lies outside its memory")
	}

	packed, err := i.module.ExportedFunction(name).Call(ctx)
	if err != nil {
		return err
	}

	answer, ok := i.module.Memory().Read(uint32(packed[0]>>32), uint32(packed[0]))
	if !ok {
		return errors.New("the module's answer lies outside its memory")
	}

	reply := struct {
		Value any
		Error string
	}{Value: value}

	if err := json.Unmarshal(answer, &reply); err != nil {
		return err
	}

	if reply.Error != "" {
		return errors.New(reply.Error)
	}

	return nil
}
