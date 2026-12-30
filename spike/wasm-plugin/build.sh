#!/usr/bin/env bash
# Builds everything of the spike into the directory given.
set -euo pipefail

out=${1:?usage: build.sh output-directory}
mkdir -p "$out"
out=$(cd "$out" && pwd)
cd "$(dirname "$0")"

# The modules. go is the only tool they need.
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o "$out/fb2.wasm" ./guest/fb2
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -ldflags='-s -w' -o "$out/fb2-stripped.wasm" ./guest/fb2
GOOS=wasip1 GOARCH=wasm go build -o "$out/probe.wasm" ./guest/probe
GOOS=wasip1 GOARCH=wasm go build -o "$out/fetch.wasm" ./guest/fetch

# The host programs, for this machine, whole and stripped.
for name in native hosted; do
  go build -o "$out/$name" "./cmd/$name"
  go build -ldflags='-s -w' -o "$out/$name-stripped" "./cmd/$name"
done

go build -o "$out/isolation" ./cmd/isolation

# The host again, as a WebAssembly program itself.
GOOS=wasip1 GOARCH=wasm go build -o "$out/hosted-wasip1.wasm" ./cmd/hosted
GOOS=js GOARCH=wasm go build -o "$out/hosted-js.wasm" ./cmd/hosted
GOOS=js GOARCH=wasm go build -o "$out/browser.wasm" ./cmd/browser

# A book to read.
go run ./cmd/sample > "$out/book.fb2"
