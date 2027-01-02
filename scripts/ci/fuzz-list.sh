#!/usr/bin/env bash
# Lists every fuzz test of the repository, for the jobs of fuzz.yml.
#
#   scripts/ci/fuzz-list.sh
#
# The answer is one line of JSON, [{"package":"./internal/epub","test":
# "FuzzParse"}, ...]. It is read from the text of the files git tracks, not
# asked of go test: a fuzz test behind a build tag is listed too, and its job
# fails (fuzz.sh), where go test would leave it out without a word. No fuzz
# test at all is an error.

set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

git grep -E '^func Fuzz[A-Za-z0-9_]*\(' -- '*_test.go' |
  sed -E 's#^(.*)/[^/]*:func (Fuzz[A-Za-z0-9_]*).*#./\1 \2#' | sort |
  jq -cRn '[inputs | split(" ") | {package: .[0], test: .[1]}]'
