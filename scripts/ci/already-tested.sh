#!/usr/bin/env bash
# Says whether a pull request's passing run of a workflow already tested the
# content of a commit on master (#309).
#
#   scripts/ci/already-tested.sh COMMIT WORKFLOW
#
# COMMIT is a full commit id, WORKFLOW the file name of a workflow that runs
# on pull requests, such as ci.yml: only its own runs count. The answer is "tested=true" or "tested=false",
# with the reason; both go to standard output and, in a workflow, the answer
# to the step's outputs and the reason to the job summary. It reads only the
# GitHub API (gh, with a token that can read), so it runs the same on a
# person's machine: GITHUB_REPOSITORY names another repository than this one.
#
# The run of a pull request tests the merge of its branch into master, not
# the branch itself, and the API does not say which master that was. So the
# answer is true only when all of these hold:
#
#   - the commit is the merge of a pull request;
#   - that pull request never changed its base: a run from before the change
#     tested a merge into another branch, and a change starts no new run;
#   - the commit has the same tree as the head of the pull request;
#   - the master it was merged into is part of that head. Every earlier
#     master is then too, and merging one of them changes nothing: the run
#     tested the tree of the head;
#   - the newest run of WORKFLOW for that head passed.
#
# Anything else, a failed request included, is "tested=false": a second run
# costs minutes, a run left out wrongly hides a fault. The exit status is 0
# for both answers.
#
# scripts/ci/already-tested-check.sh checks this script.

set -euo pipefail

if (($# != 2)); then
  echo "usage: $0 COMMIT WORKFLOW" >&2
  exit 2
fi

commit=$1
workflow=$2
repo=repos/${GITHUB_REPOSITORY:-harleypig/termreader}

# answer true|false REASON: writes the answer and ends the script.
answer() {
  echo "tested=$1"
  echo "$2"

  if [[ -n ${GITHUB_OUTPUT:-} ]]; then
    echo "tested=$1" >>"$GITHUB_OUTPUT"
  fi

  if [[ -n ${GITHUB_STEP_SUMMARY:-} ]]; then
    echo "$2" >>"$GITHUB_STEP_SUMMARY"
  fi

  exit 0
}

# ask PATH FILTER: what the jq filter finds in the API's answer. It fails
# when the request fails and, by jq -e, when the filter finds null or
# nothing, so that a field that is not there is never compared.
ask() {
  gh api "$repo/$1" | jq -er "$2"
}

[[ $commit =~ ^[0-9a-f]{40}$ ]] ||
  answer false "Testing: '$commit' is not a full commit id."
[[ $workflow =~ ^[a-z0-9-]+\.yml$ ]] ||
  answer false "Testing: '$workflow' is not the file name of a workflow."

tree=$(ask "commits/$commit" .commit.tree.sha) ||
  answer false "Testing: the tree of $commit could not be read."
parent=$(ask "commits/$commit" '.parents[0].sha') ||
  answer false "Testing: the parent of $commit could not be read."

pull=$(ask "commits/$commit/pulls" \
  "map(select(.merged_at and .merge_commit_sha == \"$commit\"))[0] | \"\(.number // empty) \(.head.sha)\"") ||
  answer false "Testing: no pull request was found that $commit is the merge of."
read -r number head <<<"$pull"

# --paginate writes one array per page
changes=$(gh api --paginate "$repo/issues/$number/events?per_page=100" |
  jq -ers 'add | map(select(.event == "base_ref_changed" or .event == "automatic_base_change_succeeded")) | length') ||
  answer false "Testing: the events of #$number could not be read."
[[ $changes == 0 ]] ||
  answer false "Testing: #$number changed its base, so its run may have tested a merge into another branch."

head_tree=$(ask "commits/$head" .commit.tree.sha) ||
  answer false "Testing: the tree of #$number's head $head could not be read."
[[ $tree == "$head_tree" ]] ||
  answer false "Testing: the content of $commit differs from #$number's head $head."

behind=$(ask "compare/$parent...$head" .behind_by) ||
  answer false "Testing: #$number's head $head could not be compared with $parent."
[[ $behind == 0 ]] ||
  answer false "Testing: #$number was behind master by $behind commit(s) when it was merged."

run=$(ask "actions/workflows/$workflow/runs?event=pull_request&head_sha=$head" \
  '.workflow_runs | max_by(.created_at) | select(.) | "\(.conclusion) \(.html_url)"') ||
  answer false "Testing: no run of $workflow was found for #$number's head $head."
read -r conclusion url <<<"$run"
[[ $conclusion == success ]] ||
  answer false "Testing: the newest run of $workflow for #$number's head did not pass ($conclusion): $url"

answer true "Already tested: $commit has the content that the run of $workflow for #$number passed with: $url"
