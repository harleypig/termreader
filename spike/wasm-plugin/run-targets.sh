#!/usr/bin/env bash
# Runs the host, itself built as a WebAssembly program, wherever this
# machine can: run-targets.sh output-directory [wazero-program] [chrome-program]
#
# The output directory is the one build.sh filled.
set -uo pipefail

out=$(cd "${1:?usage: run-targets.sh output-directory [wazero] [chrome]}" && pwd)
wazero=${2:-}
chrome=${3:-}
here=$(cd "$(dirname "$0")" && pwd)
exec_dir=$(go env GOROOT)/lib/wasm

# env -i: Go's js/wasm start code refuses a large environment.
clean=(env -i "PATH=$PATH")

for engine in auto compiler; do
  echo "== js/wasm under Node, $engine"
  "${clean[@]}" node "$exec_dir/wasm_exec_node.js" "$out/hosted-js.wasm" \
    "$engine" "$out/fb2.wasm" "$out/book.fb2" 2>&1 | head -5

  echo "== wasip1/wasm under Node, $engine"
  "${clean[@]}" node --no-warnings "$here/wasi.mjs" "$out" "$out/hosted-wasip1.wasm" \
    "$engine" /fb2.wasm /book.fb2 2>&1 | head -5

  if [[ -n $wazero ]]; then
    echo "== wasip1/wasm under the runtime itself, $engine"
    "$wazero" run -mount "$out:/" "$out/hosted-wasip1.wasm" \
      "$engine" /fb2.wasm /book.fb2 2>&1 | head -5
  fi
done

if [[ -n $chrome ]]; then
  echo "== js/wasm in a browser, auto"
  node "$here/browser.mjs" "$chrome" "$exec_dir/wasm_exec.js" "$out"
fi
