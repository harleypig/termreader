#!/usr/bin/env bash
# Checks already-tested.sh: one merge that it must call tested, then the same
# merge with one thing wrong at a time, which it must refuse each time, for
# the reason of that case.
#
#   scripts/ci/already-tested-check.sh
#
# A gh made up here answers from files, so this needs no network and no
# token. Each case starts from answers that are right in every way, so a
# refusal can only come from the one thing that the case changed. A hook
# of .pre-commit-config.yaml runs it when one of the two scripts changes, and
# CI's pre-commit job on every pull request.

set -euo pipefail

script=$(cd "$(dirname "$0")" && pwd)/already-tested.sh

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

mkdir "$work/bin"
cat >"$work/bin/gh" <<'GH'
#!/usr/bin/env bash
# The last argument is the path; a path with no file is a failed request. As
# the real one does, it gives the pages after the first (FILE.later) only
# with --paginate. With a FILE.broken the request fails after its first page.
path=${*: -1}
file=$ANSWERS/${path//\//_}
cat "$file" 2>/dev/null || { echo '{"status":"404"}'; exit 1; }
[[ ! -e $file.broken ]] || exit 1
[[ " $* " != *" --paginate "* || ! -e $file.later ]] || cat "$file.later"
GH
chmod +x "$work/bin/gh"

id() { printf "%040d" "$1"; }
commit=$(id 1) parent=$(id 2) head=$(id 3) tree=$(id 4) other=$(id 5)

# The names of the answers, by what they say
commit_file=repos_o_r_commits_$commit
pulls_file=repos_o_r_commits_${commit}_pulls
events_file="repos_o_r_issues_7_events?per_page=100"
head_file=repos_o_r_commits_$head
compare_file=repos_o_r_compare_$parent...$head
runs_file="repos_o_r_actions_workflows_ci.yml_runs?event=pull_request&head_sha=$head"
terminal_file=${runs_file/ci.yml/terminal.yml}

# right: the answers for a merge that was tested
right() {
  rm -rf "$work/answers"
  mkdir "$work/answers"
  cd "$work/answers"

  echo "{\"commit\":{\"tree\":{\"sha\":\"$tree\"}},\"parents\":[{\"sha\":\"$parent\"}]}" >"$commit_file"
  echo "[{\"number\":7,\"merged_at\":\"2026-12-30\",\"merge_commit_sha\":\"$commit\",\"head\":{\"sha\":\"$head\"}}]" >"$pulls_file"
  echo '[{"event":"labeled"}] [{"event":"merged"}]' >"$events_file"
  echo "{\"commit\":{\"tree\":{\"sha\":\"$tree\"}}}" >"$head_file"
  echo '{"behind_by":0}' >"$compare_file"
  echo '{"workflow_runs":[{"conclusion":"success","created_at":"2026-12-30T02","html_url":"new"},{"conclusion":"failure","created_at":"2026-12-30T01","html_url":"old"}]}' >"$runs_file"
}

failed=0

# expect NAME true|false REASON [COMMIT [WORKFLOW]]: runs the script on the
# answers as they are now. REASON is part of the reason it must give.
expect() {
  local out status=0
  : >"$work/output"
  out=$(PATH="$work/bin:$PATH" ANSWERS=$work/answers GITHUB_REPOSITORY=o/r \
    GITHUB_OUTPUT=$work/output GITHUB_STEP_SUMMARY=/dev/null \
    "$script" "${4:-$commit}" "${5:-ci.yml}" 2>"$work/errors") || status=$?

  if ((status == 0)) && [[ $(cat "$work/output") == "tested=$2" && $out == "tested=$2"*"$3"* ]]; then
    echo "ok: $1"
  else
    echo "FAILED: $1: wanted tested=$2 ($3), exit status 0; got exit status $status:"
    echo "$out"
    cat "$work/errors"
    failed=1
  fi
}

right
expect "a merge that was tested" true "Already tested"

right
expect "not a commit id" false "not a full commit id" master

right
rm "$commit_file"
expect "the commit cannot be read" false "the tree of"

right
echo "{\"commit\":{\"tree\":{\"sha\":\"$tree\"}},\"parents\":[]}" >"$commit_file"
expect "a commit without a parent" false "the parent of"

right
echo '[]' >"$pulls_file"
expect "a direct push" false "no pull request was found"

right
echo "[{\"number\":7,\"merged_at\":\"2026-12-30\",\"merge_commit_sha\":\"$other\",\"head\":{\"sha\":\"$head\"}}]" >"$pulls_file"
expect "a commit of a pull request, but not its merge" false "no pull request was found"

right
echo "[{\"number\":7,\"merged_at\":null,\"merge_commit_sha\":\"$commit\",\"head\":{\"sha\":\"$head\"}}]" >"$pulls_file"
expect "a pull request that is not merged" false "no pull request was found"

right
rm "$pulls_file"
expect "the pull requests cannot be read" false "no pull request was found"

right
echo '[{"event":"labeled"}] [{"event":"base_ref_changed"}]' >"$events_file"
expect "the base was changed by hand" false "changed its base"

right
echo '[{"event":"automatic_base_change_succeeded"}]' >"$events_file"
expect "the base was changed by GitHub" false "changed its base"

right
rm "$events_file"
expect "the events cannot be read" false "events of #7 could not be read"

# the change is on the second page, so only a request for all pages sees it
right
echo '[{"event":"base_ref_changed"}]' >"$events_file.later"
expect "the base was changed, on a later page of events" false "changed its base"

right
touch "$events_file.broken"
expect "the events fail after their first page" false "events of #7 could not be read"

right
echo "{\"commit\":{\"tree\":{\"sha\":\"$other\"}}}" >"$head_file"
expect "the trees differ" false "differs from #7's head"

right
echo '{}' >"$head_file"
expect "the tree of the head is missing" false "could not be read"

right
echo '{"behind_by":2}' >"$compare_file"
expect "the branch was behind master" false "behind master by 2"

right
echo '{}' >"$compare_file"
expect "the comparison is missing" false "could not be compared"

right
echo '{"workflow_runs":[]}' >"$runs_file"
expect "no run" false "no run of ci.yml was found"

right
echo '{"workflow_runs":[{"conclusion":"success","created_at":"2026-12-30T01","html_url":"old"},{"conclusion":"failure","created_at":"2026-12-30T02","html_url":"new"}]}' >"$runs_file"
expect "the newest run failed, an older one passed" false "did not pass (failure): new"

right
echo '{"workflow_runs":[{"conclusion":null,"created_at":"2026-12-30T02","html_url":"new"}]}' >"$runs_file"
expect "the run is not finished" false "did not pass (null)"

right
rm "$runs_file"
expect "the runs cannot be read" false "no run of ci.yml was found"

# another workflow: its own runs count, and only those
right
mv "$runs_file" "$terminal_file"
expect "another workflow that passed" true "the run of terminal.yml" "$commit" terminal.yml

right
expect "another workflow without a run, where ci.yml passed" false "no run of terminal.yml was found" "$commit" terminal.yml

right
echo '{"workflow_runs":[{"conclusion":"failure","created_at":"2026-12-30T02","html_url":"new"}]}' >"$terminal_file"
expect "another workflow that failed, where ci.yml passed" false "run of terminal.yml for #7's head did not pass (failure)" "$commit" terminal.yml

right
expect "not the file name of a workflow" false "not the file name of a workflow" "$commit" ../ci.yml

# no workflow named: an error, and no answer, on which the tests run
right
: >"$work/output"
status=0
PATH="$work/bin:$PATH" ANSWERS=$work/answers GITHUB_REPOSITORY=o/r GITHUB_OUTPUT=$work/output \
  "$script" "$commit" >"$work/errors" 2>&1 || status=$?
if ((status == 2)) && [[ ! -s $work/output ]]; then
  echo "ok: no workflow given"
else
  echo "FAILED: no workflow given: wanted exit status 2 and no answer, got $status:"
  cat "$work/errors" "$work/output"
  failed=1
fi

exit "$failed"
