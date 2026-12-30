#!/usr/bin/env bash
# Measures what linking the runtime adds to termreader itself, on a copy of
# the reader as committed: measure-size.sh output-directory [commit]
set -euo pipefail

out=${1:?usage: measure-size.sh output-directory [commit]}
commit=${2:-origin/master}
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$out"
out=$(cd "$out" && pwd)
copy=$(mktemp -d "$out/reader-XXXXXX")

git -C "$(git -C "$here" rev-parse --show-toplevel)" archive "$commit" | tar -x -C "$copy"
cd "$copy"

build() {
  go build -o "$out/$1" ./cmd/termreader
  go build -ldflags='-s -w' -o "$out/$1-stripped" ./cmd/termreader
}

build termreader

# A use the linker cannot drop: the program would load a module if this
# variable of the environment named one.
cat > cmd/termreader/spike.go <<'GO'
package main

import (
	"context"
	"os"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

func init() {
	wasm, err := os.ReadFile(os.Getenv("SPIKE_MODULE"))
	if err != nil {
		return
	}

	ctx := context.Background()
	r := wazero.NewRuntime(ctx)
	wasi_snapshot_preview1.MustInstantiate(ctx, r)

	if _, err := r.Instantiate(ctx, wasm); err != nil {
		panic(err)
	}
}
GO

go get github.com/tetratelabs/wazero@v1.12.0
go mod tidy
build termreader-with-runtime

stat -c '%s %n' "$out"/termreader*
