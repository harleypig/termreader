#!/usr/bin/env bash
# Checks fuzz.sh and fuzz-list.sh on a module made up here, whose fuzz tests
# pass and fail on purpose. It needs no network.
#
#   scripts/ci/fuzz-check.sh
#
# A hook of .pre-commit-config.yaml runs it when one of the scripts changes,
# and CI's pre-commit job on every pull request.

set -euo pipefail

scripts=$(cd "$(dirname "$0")" && pwd)

# run from a git hook, git would otherwise act on the repository of the hook
# shellcheck disable=SC2046 # one name per word
unset $(git rev-parse --local-env-vars)
unset GITHUB_STEP_SUMMARY

work=$(mktemp -d)
trap 'rm -rf "$work" "$(go env GOCACHE)/fuzz/fuzzcheck.invalid"' EXIT

mkdir "$work/module" "$work/module/pkg"
cd "$work/module"
git init --quiet

cat >go.mod <<'GO'
module fuzzcheck.invalid

go 1.26.0
GO

cat >pkg/fuzz_test.go <<'GO'
package pkg

import "testing"

func FuzzPasses(f *testing.F) {
	f.Add("seed")
	f.Fuzz(func(t *testing.T, s string) {})
}

func FuzzFails(f *testing.F) {
	f.Add("seed")
	f.Fuzz(func(t *testing.T, s string) {
		if s != "seed" {
			t.Errorf("not the seed: %q", s)
		}
	})
}

func FuzzCachedFails(f *testing.F) {
	f.Add("seed")
	f.Fuzz(func(t *testing.T, s string) {
		if s == "cached" {
			t.Error("the cached input")
		}
	})
}

func FuzzSeedFails(f *testing.F) {
	f.Add("seed")
	f.Fuzz(func(t *testing.T, s string) { t.Error("always") })
}
GO

failed=0

# check NAME CONDITION...: says whether the condition holds, and shows the
# output of the last run when it does not.
check() {
  local name=$1
  shift

  if "$@"; then
    echo "ok: $name"
  else
    echo "FAILED: $name:"
    cat "$work/out"
    failed=1
  fi
}

# fuzz TEST: runs it for 5 seconds; status has its exit status.
fuzz() {
  status=0
  "$scripts/fuzz.sh" ./pkg "$1" 5 >"$work/out" 2>&1 || status=$?
}

says() { [[ $status == "$1" ]] && grep -q "$2" "$work/out"; }

runs() { [[ $(grep -c '^FAIL$' "$work/out") == "$1" ]]; }

several_inputs() { (($(find pkg/testdata/fuzz/FuzzFails -type f | wc -l) >= 2)); }

fuzz FuzzPasses
check "a fuzz test that passes" says 0 '^ok'

fuzz FuzzGone
check "a name that matches nothing fails" says 1 'no fuzz test FuzzGone'

fuzz FuzzSeedFails
check "a seed that fails" says 1 'inputs found that fail: 0'
check "a seed that fails is run once" runs 1

fuzz FuzzFails
check "an input that fails" says 1 'not the seed'
check "it goes on after an input that fails, and keeps each" several_inputs

# an input of an earlier run, which passed then
cached=$(go env GOCACHE)/fuzz/fuzzcheck.invalid/pkg/FuzzCachedFails
mkdir -p "$cached"
printf 'go test fuzz v1\nstring("cached")\n' >"$work/input"
cp "$work/input" "$cached/$(sha256sum <"$work/input" | cut -c1-16)"
fuzz FuzzCachedFails
check "a cached input that fails" says 1 'inputs found that fail: 1'
check "a cached input that fails is met once" runs 1

"$scripts/fuzz-list.sh" >"$work/out" 2>&1 && status=0 || status=$?
check "no fuzz test git tracks is an error" test "$status" != 0

git add pkg
"$scripts/fuzz-list.sh" >"$work/out" 2>&1 || true
check "every fuzz test is listed" test "$(cat "$work/out")" == \
  '[{"package":"./pkg","test":"FuzzCachedFails"},{"package":"./pkg","test":"FuzzFails"},{"package":"./pkg","test":"FuzzPasses"},{"package":"./pkg","test":"FuzzSeedFails"}]'

exit "$failed"
