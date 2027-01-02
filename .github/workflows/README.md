# The workflows

What each workflow does, and when it runs, is said in the comment at the top of its file. This document holds what is decided for all of them.

# Actions are referenced by major-version tag, on purpose

Every `uses:` line here names an action by its major-version tag, such as `actions/checkout@v7`, and not by a commit. Such a tag moves: the action's owner points it at each new release of that major version, so what runs can change without a change in this repository. A linter that checks the security of workflows reports every one of these lines as an unpinned action. That is known and accepted; it is not work left to do.

The reason is that no workflow here has anything to take. Each declares `permissions: contents: read`, and none is given a secret. One job has more: `Already tested`, in `ci.yml` and `terminal.yml`, also reads the runs of the workflows and the pull requests (`actions: read`, `pull-requests: read`). That is still reading only, of what is public here. So an action that turned bad could not write to the repository or read a key from it. In return, fixes within a major version arrive by themselves. A new major version comes as a pull request from Dependabot, which looks once a month (`.github/dependabot.yml`).

**When this changes:** a workflow that gains write access or a secret pins the actions it uses to full commit hashes, in the same pull request. The other workflows keep their tags.

To see whether the reason still holds, from the root of the repository:

```sh
grep -nE 'uses:|permissions:|: write|write-all|secrets' .github/workflows/*.yml
```

It should list a `permissions:` line for every file, a second one for the `Already tested` job in `ci.yml` and `terminal.yml`, and no line with `write` or `secrets`.
