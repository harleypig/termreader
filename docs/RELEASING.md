# Releasing termreader

A release is a commit on `master`, a version tag on it, and a GitHub release for the tag. No workflow makes any of the three: each is made by hand, in the order below.

The tests on Linux, macOS and Windows must pass on that commit **before** it is tagged, because a release cannot be taken back. `go install …@latest` takes the newest version tag as soon as Go's module mirror has it, and the mirror can keep a version whose tag is deleted. Once the GitHub release is published, its tag can be neither moved nor deleted (*immutable releases* is on in this repository). A fault found after that needs a new version number.

The commands use `v0.15.0` as the example version, and need [gh](https://cli.github.com/), logged in with write access to the repository.

# 1. The changelog

In a pull request, put the lines under `## Unreleased` in `CHANGELOG.md` under a heading with the version and the date, such as `## 0.15.0 (2027-01-31)`, and leave `## Unreleased` empty above it. Read the lines as one list first: many pull requests wrote them. Merge it.

Nothing else names the version: `termreader -version` takes it from the tag.

# 2. Test on all three systems

Pull requests run the `Test` job on Linux only. Start the `Cross-platform` workflow on `master` by hand, from the Actions page or with:

```sh
gh workflow run cross-platform.yml --ref master
```

Find the run. It can take a few seconds to be listed:

```sh
gh run list --workflow cross-platform.yml --branch master --event workflow_dispatch --limit 1 --json databaseId,headSha,url
```

`headSha` is the commit the run tests, and so the one to tag. Check that it is the commit you mean to release, then wait for the run, giving its `databaseId`:

```sh
gh run watch RUN_ID --exit-status
```

Go on only when all three jobs, `Test (ubuntu-latest)`, `Test (macos-latest)` and `Test (windows-latest)`, have passed. If one fails, fix the fault in a pull request and do this step again on the new commit. If something else is merged meanwhile, either tag the commit that was tested or test the new one.

# 3. Tag the tested commit

Name the commit, so that the tag does not land on a later one:

```sh
git fetch origin
git tag -a v0.15.0 COMMIT -m "termreader v0.15.0 — what the release brings, in one line"
git push origin v0.15.0
```

Pushing the tag starts `Cross-platform` once more. That run is a second check, not the gate: it starts when the tag is already public. If it fails where the run of step 2 passed, find out why; a real fault is fixed in a new version.

# 4. Publish the GitHub release

Write the notes in a file: a short paragraph on what the release brings, the `go install` line with the version, what someone upgrading should know if there is anything, and the version's lines from `CHANGELOG.md` with the meaning of their marks. The [earlier releases](https://github.com/harleypig/termreader/releases) show the form. No built programs are attached. Then:

```sh
gh release create v0.15.0 --verify-tag --title "termreader v0.15.0" --notes-file NOTES.md
```

`--verify-tag` stops the command if the tag is not on GitHub; without it, `gh` would make a tag itself, on the newest commit of the default branch. The title and the notes can still be edited afterwards.
