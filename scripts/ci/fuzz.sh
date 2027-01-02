#!/usr/bin/env bash
# Runs one fuzz test for a time, and goes on after an input that fails.
#
#   scripts/ci/fuzz.sh PACKAGE TEST SECONDS
#
# go test -fuzz ends at the first input that fails, and from then on fails on
# that input at once, so a second fault stays hidden until the first is fixed
# (#292). Here each failing input is put aside and the fuzzer started again,
# until the time is up. Many inputs can be of one fault: the last lines say
# how often a test failed at which line of its file.
#
# At the end the inputs are in testdata/fuzz/TEST/ of the package, where go
# test leaves them and runs them as seeds, and in a workflow they are in the
# job summary, the first 20 of them. The exit status is 1 when anything
# failed, also when PACKAGE has no fuzz test of that name: go test passes
# then, having run nothing.
#
# scripts/ci/fuzz-check.sh checks this script.

set -euo pipefail

if (($# != 3)); then
  echo "usage: $0 PACKAGE TEST SECONDS" >&2
  exit 2
fi

package=$1
name=$2
end=$((SECONDS + $3))

listed=$(go test -list "^$name\$" "$package") || {
  echo "$listed"
  exit 1
}

if ! grep -qxF "$name" <<<"$listed"; then
  echo "There is no fuzz test $name in $package." >&2
  exit 1
fi

inputs=$(go list -f '{{.Dir}}' "$package")/testdata/fuzz/$name
cached=$(go env GOCACHE)/fuzz/$(go list "$package")/$name

aside=$(mktemp -d)
mkdir "$aside/inputs"

put_back() {
  if [[ -n $(ls "$aside/inputs") ]]; then
    mkdir -p "$inputs"
    mv "$aside/inputs"/* "$inputs"
  fi

  rm -rf "$aside"
}
trap put_back EXIT

seeds=$(ls "$inputs" 2>/dev/null || true)
shown=0
status=0

# the time left is read once a round: -fuzztime 0s would be no limit at all
while left=$((end - SECONDS)) && ((left > 0)); do
  if go test -run '^$' -fuzz "^$name\$" -fuzztime "${left}s" -fuzzminimizetime 0 "$package" | tee -a "$aside/log"; then
    break
  fi

  status=1

  new=$(comm -13 <(sort <<<"$seeds") <(ls "$inputs" 2>/dev/null | sort))

  # a seed failed, or the package does not build: it would fail again
  [[ -n $new ]] || break

  while read -r input; do
    if [[ -n ${GITHUB_STEP_SUMMARY:-} ]] && ((++shown <= 20)); then
      {
        echo "### $package/testdata/fuzz/$name/$input"
        echo '```'
        cat "$inputs/$input"
        echo '```'
      } >>"$GITHUB_STEP_SUMMARY"
    fi

    mv "$inputs/$input" "$aside/inputs"

    # Go's cache of inputs worth trying again can hold it too, from a run on
    # code that passed it: the next run would begin with it and end there.
    rm -f "$cached/$input"
  done <<<"$new"
done

if ((status)); then
  echo "$name failed; inputs found that fail: $(ls "$aside/inputs" | wc -l)"
  echo "Where it failed, and how often:"
  grep -oE '[A-Za-z0-9_]+_test\.go:[0-9]+' "$aside/log" | sort | uniq -c || true
fi

exit "$status"
