#!/usr/bin/env bash
# Checks already-tested.sh: one merge that it must call tested, then the same
# merge with one thing wrong at a time, which it must refuse each time, for
# the reason of that case.
#
#   scripts/ci/already-tested-check.sh
#
# A gh made up here answers from files, so this needs no network and no
# token. Each case starts from answers that are right in every way, so a
# refusal can only come from the one thing that the case changed. Run it
# after a change to already-tested.sh; no workflow does.

set -euo pipefail

script=$(cd "$(dirname "$0")" && pwd)/already-tested.sh

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

mkdir "$work/bin"
cat >"$work/bin/gh" <<'GH'
#!/usr/bin/env bash
# the last argument is the path; a path with no file is a failed request
path=${*: -1}
cat "$ANSWERS/${path//\//_}" 2>/dev/null || { echo '{"status":"404"}'; exit 1; }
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

# expect NAME true|false REASON [COMMIT]: runs the script on the answers as
# they are now. REASON is part of the reason it must give.
expect() {
  local out status=0
  : >"$work/output"
  out=$(PATH="$work/bin:$PATH" ANSWERS=$work/answers GITHUB_REPOSITORY=o/r \
    GITHUB_OUTPUT=$work/output GITHUB_STEP_SUMMARY=/dev/null \
    "$script" "${4:-$commit}" 2>"$work/errors") || status=$?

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

exit "$failed"
