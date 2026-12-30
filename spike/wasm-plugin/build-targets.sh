#!/usr/bin/env bash
# Asks, for every target of the installed Go, whether the host's package
# compiles, which compiles the runtime with it, and whether the host program
# links:
# build-targets.sh output-directory [os/arch...]
#
# Without cgo, so that no C compiler or SDK is needed.
set -uo pipefail

out=${1:?usage: build-targets.sh output-directory [os/arch...]}
shift
mkdir -p "$out/targets"
out=$(cd "$out" && pwd)
cd "$(dirname "$0")" || exit 1

export CGO_ENABLED=0

if (($# == 0)); then
  mapfile -t targets < <(go tool dist list)
else
  targets=("$@")
fi

for target in "${targets[@]}"; do
  export GOOS=${target%/*} GOARCH=${target#*/}
  log=$out/targets/$GOOS-$GOARCH

  compiles=no
  go build ./plugin > "$log.compile" 2>&1 && compiles=yes

  links=no
  go build -o "$log.program" ./cmd/hosted > "$log.link" 2>&1 && links=yes

  printf '%-18s compiles %-4s links %-4s' "$target" "$compiles" "$links"
  cat "$log.compile" "$log.link" | grep -v '^#' | tail -1 | grep . || echo
done
