package plugin

import (
	"bytes"
	"os"
	"reflect"
	"testing"

	"github.com/tetratelabs/wazero"
	"spike.invalid/wasmplugin/fb2meta"
)

// module reads the module named by PLUGIN, built by build.sh.
func module(tb testing.TB) []byte {
	tb.Helper()

	wasm, err := os.ReadFile(os.Getenv("PLUGIN"))
	if err != nil {
		tb.Fatalf("set PLUGIN to the built fb2.wasm: %v", err)
	}

	return wasm
}

func start(tb testing.TB, engine string) (*Host, *Instance) {
	tb.Helper()

	h, err := Load(tb.Context(), engine, module(tb))
	if err != nil {
		tb.Fatal(err)
	}

	i, err := h.Start(tb.Context())
	if err != nil {
		tb.Fatal(err)
	}

	return h, i
}

var engines = []string{"compiler", "interpreter"}

func TestSameAnswer(t *testing.T) {
	book := fb2meta.Sample(100_000)

	for _, engine := range engines {
		t.Run(engine, func(t *testing.T) {
			h, i := start(t, engine)
			defer h.Close(t.Context())

			want, err := fb2meta.Read(bytes.NewReader(book))
			if err != nil {
				t.Fatal(err)
			}

			got, err := i.ReadMeta(t.Context(), book)
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}

			wantN, _ := fb2meta.TextLength(bytes.NewReader(book))

			gotN, err := i.TextLength(t.Context(), book)
			if err != nil || gotN != wantN {
				t.Errorf("text length %d (%v), want %d", gotN, err, wantN)
			}

			if _, err := i.ReadMeta(t.Context(), []byte("<FictionBook/>")); err == nil {
				t.Error("no error for a book without a description")
			}
		})
	}
}

// Metadata: the small job, on a book of 100 kB of which it reads the start.
func BenchmarkMetadata(b *testing.B) {
	book := fb2meta.Sample(100_000)

	b.Run("compiled-in", func(b *testing.B) {
		for b.Loop() {
			if _, err := fb2meta.Read(bytes.NewReader(book)); err != nil {
				b.Fatal(err)
			}
		}
	})

	for _, engine := range engines {
		b.Run(engine, func(b *testing.B) {
			h, i := start(b, engine)
			defer h.Close(b.Context())

			for b.Loop() {
				if _, err := i.ReadMeta(b.Context(), book); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// WholeBook: the heavier job, on a book of 1 MB of which it reads all.
func BenchmarkWholeBook(b *testing.B) {
	book := fb2meta.Sample(1_000_000)

	b.Run("compiled-in", func(b *testing.B) {
		for b.Loop() {
			if _, err := fb2meta.TextLength(bytes.NewReader(book)); err != nil {
				b.Fatal(err)
			}
		}
	})

	for _, engine := range engines {
		b.Run(engine, func(b *testing.B) {
			h, i := start(b, engine)
			defer h.Close(b.Context())

			for b.Loop() {
				if _, err := i.TextLength(b.Context(), book); err != nil {
					b.Fatal(err)
				}
			}

			b.ReportMetric(float64(i.MemorySize())/1e6, "module-MB")
		})
	}
}

// Load: from the module's bytes to a prepared module, once per run of the
// program.
func BenchmarkLoad(b *testing.B) {
	wasm := module(b)

	for _, engine := range engines {
		b.Run(engine, func(b *testing.B) {
			for b.Loop() {
				h, err := Load(b.Context(), engine, wasm)
				if err != nil {
					b.Fatal(err)
				}

				h.Close(b.Context())
			}
		})
	}
}

// LoadCached: Load with the compiler's machine code kept on disk from an
// earlier run. The cache is opened anew each time, as a new run would.
func BenchmarkLoadCached(b *testing.B) {
	wasm, dir := module(b), b.TempDir()

	load := func() {
		cache, err := wazero.NewCompilationCacheWithDir(dir)
		if err != nil {
			b.Fatal(err)
		}

		h, err := LoadWith(b.Context(), wazero.NewRuntimeConfigCompiler().WithCompilationCache(cache), wasm)
		if err != nil {
			b.Fatal(err)
		}

		h.Close(b.Context())
		cache.Close(b.Context())
	}

	load()

	for b.Loop() {
		load()
	}
}

// Start: a new instance of a prepared module, once per run, or once per book
// where each book gets a fresh one.
func BenchmarkStart(b *testing.B) {
	for _, engine := range engines {
		b.Run(engine, func(b *testing.B) {
			h, _ := start(b, engine)
			defer h.Close(b.Context())

			for b.Loop() {
				i, err := h.Start(b.Context())
				if err != nil {
					b.Fatal(err)
				}

				i.Close(b.Context())
			}
		})
	}
}
