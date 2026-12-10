# ADR-0083: The release commit and its tag go in one atomic push

- **Status**: Accepted
- **Date**: 2026-12-10
- **Deciders**: bchatard

---

## Context

`heraut release` and `heraut changelog --tag` pushed twice. The changelog commit step committed and
then pushed the branch. The tag was created after it, and a second `git push` sent the tag.

On 2026-12-10 a GitHub Actions release (heraut 1.2.0) had its tag push refused with
`! [remote rejected] 0.31.0 -> 0.31.0 (failed)`, one second after the branch push succeeded. GitHub
gave no reason. The refusal was GitHub's, but heraut's two pushes turned it into a half release:

- `main` on the remote had the `chore(release)` commit, but there was no tag and no release.
- The step said only that the tag push failed. Nothing said `main` already had the release commit.
- A CI re-run starts from the run's original commit. It made a second changelog commit on the old
  base, and that push was refused as non-fast-forward. From there no heraut run could finish the
  release: the owner had to tag and publish by hand.

The same split happens locally: a failed tag push left a local tag. A second run then stops with
"no commits since", because the newest tag is already at `HEAD` (exit 5).

git can push several refs as one transaction: `git push --atomic` asks the server to update every ref
or none. On 2026-12-10, github.com and gitlab.com both advertised the `atomic` capability, next to
`push-options` (checked with a `--dry-run` push against the e2e sandboxes, which sends nothing).
Self-hosted servers and other forges may not.

### Options

1. **Keep two pushes, and say clearly what is done when the second one fails.** The message gets
   better, but the remote can still be left half released.
2. **Tag first, then push the tag before the branch.** The tag would point at a commit that is on no
   remote branch, which is worse.
3. **Create the commit and the tag locally, then push the branch and the tag in one
   `git push --atomic`.** Either both refs land or neither does. Chosen, with the fallbacks below.

## Decision

**The changelog commit and the tag are created locally. Then one step pushes both refs with
`git push --atomic origin <branch refspec> refs/tags/<tag>`.**

- **Order of steps.** Generate changelog, Commit changelog (local only), `pre_tag` hooks, Create tag,
  then one push step. `post_tag` runs after that push, as before ("after the tag is pushed"). The
  documented order of hook points does not change. A `pre_tag` hook now runs before the commit has
  reached the remote. Nothing documented a pushed commit at that point, so the guarantee does not
  change.
- **The branch refspec** is the existing one: `HEAD`, or `HEAD:refs/heads/<branch>` from a detached
  CI checkout.
- **Only the refs that need pushing are sent.** The branch is pushed when this run committed, or when
  `HEAD` is already ahead of its upstream (a retry, T360). Otherwise only the tag is pushed, as it
  is with the changelog off or for a SemVer pre-release. `heraut changelog --commit` without `--tag`
  pushes only the branch. A push of a single ref has nothing to make atomic, so it goes without
  `--atomic`, and a server that lacks the capability never sees the flag there.
- **Push options (ADR-0079).** One push carries one set of `--push-option`s, and the server applies
  them to every ref of the push. The two lists exist so that they *can* differ. `ci.skip` on the
  commit push only is GitLab's way to skip the release commit's pipeline and keep the tag's. If
  both refs went in one push, either the tag pipeline would be skipped as well, or the commit's
  pipeline would run again. So:
  - When `git.push_options.commit` and `.tag` are equal, which includes the default of both empty,
    the push is atomic and carries that list.
  - When they differ, heraut makes two pushes as before, the branch first and then the tag, each
    with its own list, and the dry run says so. This is a decision of the config, not a fault, so
    it does not warn. A project that wants atomicity there can make the lists equal (`[skip ci]` in
    `versioning.commit_message` skips the commit's pipeline on GitHub).
- **A server without atomic push.** git refuses before it sends anything ("the receiving end does not
  support --atomic push"). heraut then makes the same two pushes and shows that the push was not
  atomic under the step.
- **When a push fails, heraut deletes the local tag it created in this run, and says what is where.**
  The remote is left as it was (atomic), or with the branch only (two pushes). Without the local tag,
  running the same command again finishes the release in both cases:
  - If nothing was pushed, the identical changelog commits nothing, `HEAD` is ahead of its upstream,
    and the retry pushes the branch and the new tag atomically.
  - If the branch was pushed, the retry pushes the tag only.

  The message names the release commit and the branch, says what reached `origin` and what did
  not, and gives the next command. When the run is a CI re-run of the original commit, it starts
  from that commit again: after an atomic failure that works, because the remote did not move.
  Deleting a tag that heraut created a moment earlier and never pushed is not a rollback of anything
  the user made. If the deletion itself fails, the message gives the `git tag -d` command instead.
- **Plan and dry run.** The `--json` plan keeps its actions and fields (ADR-0080). `push_tag` stays
  the push step: its `target` is still the tag, and `push_options` are still the options of the push
  that sends the tag. It gains two fields, which is an additive change: `refs`, the refspecs it
  pushes (the branch refspec, then `refs/tags/<tag>`), and `atomic`, true when they go in one atomic
  push. `commit_changelog.push_options` keeps its meaning: the options the commit is pushed with.
  The dry-run lines name both refs and the options.

## Consequences

- A refused tag (or branch) leaves the remote unchanged, and the same run can be repeated. The
  nabtatia case would have ended with nothing pushed, and its CI re-run would have released.
- The two-push fallbacks (different push options, a server without atomic push) keep the old risk,
  but no longer the old dead end. The local tag is removed, the message says what is on `origin`,
  and a re-run from the branch tip finishes.
- Running `heraut release` again after a failed push no longer stops on its own local tag. The
  failure-recovery guide's "local tag only" state no longer comes from a failed push.
- The step list changes: "Push tag" follows "Create tag" as "Push commit and tag" when a changelog
  commit is pushed with it. Step labels are not a stable surface (ADR-0080).
- Out of scope: resuming a release whose commit is on the remote while its tag is not (the 1.2.0
  state). heraut cannot tell its own `chore(release)` commit from a hand-written one without a
  marker, and that needs its own decision.
