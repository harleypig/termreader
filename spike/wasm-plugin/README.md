# Spike: a plugin as a WebAssembly module

Throwaway code for #294 - run a plugin as a WebAssembly module. Nothing here is part of termreader, and nothing here is meant to be merged. What it found is in question 2 of `docs/GOAL.md` on the default branch. It is a Go module of its own, so the reader's `go.mod` does not know of it.

The job is small on purpose: read the title and the authors of an FB2 book (`fb2meta`). The same code is compiled into the host program and into a module (`guest/fb2`), which the host (`plugin`) runs with [wazero](https://github.com/tetratelabs/wazero) v1.12.0. `TextLength` walks a whole book and stands in for a plugin that reads a format.

## Run it

Go 1.26 is all that the first four steps need. `OUT` is any directory outside the repository; everything built goes there.

```bash
cd spike/wasm-plugin
export OUT=/some/directory

# 1. Build the modules and the programs.
./build.sh "$OUT"

# 2. Size: the host with the runtime (hosted) and without (native), the
#    module (fb2.wasm), and termreader itself with and without the runtime.
stat -c '%s %n' "$OUT"/native* "$OUT"/hosted "$OUT"/hosted-stripped "$OUT"/fb2*.wasm
./measure-size.sh "$OUT"

# 3. Time, about 80 seconds.
PLUGIN="$OUT/fb2.wasm" go test ./plugin -run '^$' -bench . -benchtime 0.4s -count 5

# 4. Isolation. Use interpreter in place of compiler for the other engine.
"$OUT/isolation" compiler "$OUT/probe.wasm" "$OUT/fetch.wasm"

# 5. Which targets compile and link. Without the names, all of Go's (minutes).
./build-targets.sh "$OUT" android/386 android/amd64 android/arm android/arm64 \
  ios/amd64 ios/arm64 js/wasm wasip1/wasm

# 6. The host running as a WebAssembly program itself. Needs Node. The runtime's
#    own command and a Chrome or Chromium program are optional.
GOBIN="$OUT/bin" go install github.com/tetratelabs/wazero/cmd/wazero@v1.12.0
./run-targets.sh "$OUT" "$OUT/bin/wazero" /path/to/chrome

# The tests: the module gives the same answers as the code compiled in.
PLUGIN="$OUT/fb2.wasm" go test ./...
```

## What to look for

* **Isolation.** Handed nothing, every `read`, `write`, `dial` and `run` is an error and the listener saw 0 connections. Handed a directory with `WithReadOnlyDirMount`, `/link.txt` (a symbolic link that leads out of the directory) **is** read; handed the same directory through Go's `os.Root`, it is not. The module that asks for a `fetch` function does not start until the host supplies one.
* **`dial`** is refused by Go's own library inside the module, which has no real network code for `wasip1`. The proof that nothing else could dial is the list of functions the probe asks its host for: none opens a connection.
* **`read-raw`** asks the host for a path without Go's library tidying it first.
* **Targets.** The `compiler` engine panics with `unsupported architecture` on `js/wasm` and `wasip1/wasm`, so `auto` there is the interpreter.
