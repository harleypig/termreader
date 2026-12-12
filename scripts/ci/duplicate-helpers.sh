#!/usr/bin/env bash
# Fails if a helper of the tests is defined in more than one package, or if
# a package imports internal/testsupport outside its tests (#52).
#
#   scripts/ci/duplicate-helpers.sh
#
# A helper is a function, not a method, in a _test.go file whose name does
# not start with Test, Benchmark, Fuzz or Example. One name in two files of
# one package is fine (a file per system, behind build tags). A name that
# two packages define on purpose is in duplicate-helpers.allow, with why.
# The check goes by name: two helpers that do one job under two names are
# not found by it. A row of the allow file whose name is no longer defined
# in two packages fails too, so the file cannot keep a reason for a
# duplicate that is gone.
#
# The helpers are read from the files git tracks, as CI sees them: a new
# test file counts once it is added. The import check lists the packages
# with go list, which reads the working tree, untracked files included.

set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

allow=$(awk '!/^[[:space:]]*#/ && NF { print $1 ":" }' scripts/ci/duplicate-helpers.allow)

# Every helper name that more than one package defines, allowed or not.
shared=$(
  git ls-files --cached '*_test.go' | while read -r file; do
    sed -nE 's/^func ([A-Za-z_][A-Za-z0-9_]*)[[(].*/\1/p' "$file" |
      grep -vE '^(Test|Benchmark|Fuzz|Example)' |
      sed "s#\$# $(dirname "$file")#" || true
  done | sort -u | awk '{ n[$1]++; d[$1] = d[$1] " " $2 } END { for (f in n) if (n[f] > 1) print f ":" d[f] }' |
    sort
)

# An empty pattern matches every line, so an allow file with no rows must
# give grep no pattern at all, not one empty one: that would drop every
# duplicate.
twice=$(grep -vwFf <(grep -v "^$" <<<"$allow" || true) <<<"$shared" || true)

# Allow rows matching no shared name: each row ends in ":" as a shared line
# does, so a whole-word fixed match on the row's own form finds it or not.
stale=$(grep -vwFf <(echo "$shared" | cut -d: -f1 | sed 's/$/:/') <<<"$allow" | tr -d : || true)

status=0

if [[ -n $twice ]]; then
  echo "Helpers defined in more than one package; move each to internal/testsupport,"
  echo "or add it to scripts/ci/duplicate-helpers.allow with why:"
  echo "$twice"
  status=1
fi

if [[ -n $stale ]]; then
  echo "Rows of scripts/ci/duplicate-helpers.allow whose helper is no longer"
  echo "defined in more than one package; remove each row:"
  echo "$stale"
  status=1
fi

importers=$(go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... |
  grep -E ' github.com/harleypig/termreader/internal/testsupport( |$)' || true)

if [[ -n $importers ]]; then
  echo "Only tests may import internal/testsupport:"
  echo "$importers"
  status=1
fi

exit "$status"
