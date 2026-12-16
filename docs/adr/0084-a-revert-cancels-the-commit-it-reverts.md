# ADR-0084: A revert and the commit it reverts cancel out within one release

- **Status**: Proposed
- **Date**: 2026-12-16
- **Deciders**: bchatard

---

## Context

A feature reverted before its release shows up twice in that release's changelog: once under
Features, once under `◀️ Revert`. The reverted `feat` also still sets the bump, so a release that
ships no new feature is a minor one. ADR-0075's second addendum taught the parser the subjects
`git revert` writes, and left this case out of scope.

A revert reaches heraut in three shapes:

1. **`git revert`**: subject `Revert "<header>"`, body line `This reverts commit <sha>.` The revert
   of a revert is `Reapply "<header>"` (git ≥ 2.43) with the same body line, naming the revert it
   undoes.
2. **What heraut's agent skill asks for**: `git revert --no-commit <commit>`, then a commit
   `revert: <reverted subject>` with a `Refs: <commit>` footer.
3. **By hand**: `revert: <reverted header>`, with nothing else.

The changelog and the bump read history differently. The changelog reads each commit's hash, subject
and body (`internal/generators/native/commits.go`). The resolvers read only full messages
(`git log --format=%B%x00`, in `semver` and `perenv`), and CalVer counts commits with
`git rev-list --count`. No resolver knows a commit's hash.

ADR-0075 removed the last rule that read a commit's body to decide how it renders, because that rule
matched prose and no spec described it. Pairing reverts needs the body again, so it has to be
precise and documented.

### Options

1. **Match on subjects only.** A revert's description must equal an earlier subject. No hash
   needed, but two commits can share a subject, and the git and skill forms already carry a hash.
2. **Link by hash first, subject last.** git's body line and the `Refs:` footer name the reverted
   commit exactly; the subject covers the hand-written form. Chosen.
3. **Keep both and mark the reverted commit.** The changelog would still list a feature that does
   not ship, and the bump still needs the same pairing.
4. **Option 2 behind a config key.** A key is part of ADR-0080's stable surface for good. Nobody
   has asked to keep reverted pairs, so it is not added (YAGNI).

## Decision

**Within the commits of one release, a revert and the commit it reverts are both dropped, before
grouping, rendering and the bump.**

- **Which commits are reverts.** A commit whose body has a line starting `This reverts commit
  <sha>` (git's form, any type, so `Reapply` counts), or whose parsed type is `revert` (`revert:`
  or `Revert "<header>"`). The `Refs:` and subject links below apply only to the second kind, so a
  `fix` with `Refs: <sha>` cancels nothing.
- **How the reverted commit is found**, the first link that resolves wins:
  1. git's body line `This reverts commit <sha>.`, a full hash.
  2. a `Refs:` footer value of 7 to 40 hex characters that is the prefix of exactly one commit in
     the release. Ticket refs such as `Refs: #12` are not hashes and are ignored.
  3. the revert's description equals, byte for byte, the subject of an earlier commit in the
     release. The nearest such commit is chosen.
- **Same release only.** The reverted commit must be among the commits being rendered or bumped. A
  revert of a commit from an earlier release stays visible under Revert, as today.
- **Newest first.** Reverts are resolved from the newest commit back, and a link to a commit already
  dropped is ignored. A, `Revert A`, `Reapply A`: the reapply cancels the revert and A stays. A
  revert chain of even length cancels out completely.
- **Merge reverts stay.** git writes `This reverts commit <sha>, reversing changes made to <sha>.`
  for `git revert -m`. Dropping the merge commit would leave the commits it brought in, so such a
  revert is never paired.
- **Commit type does not matter.** Pairing reads hashes and parsed types, not the allow-list: it
  still applies when a config removes `revert` from `commits.types`.
- **One implementation.** A pure function in `internal/conventionalcommit` takes the release's
  commits (hash and message) and returns those to keep. The native generator calls it before
  `rendering.excludes` and grouping, so dropped commits also leave the contributors and the ticket
  links. `DetermineBump`'s callers call it too, so the changelog and the bump always agree.
- **Resolvers read hashes.** Every resolver that reads commits since a tag reads
  `%H%x01%B%x00` through one shared helper. CalVer reads the same log instead of `rev-list --count`.
- **When everything cancels, there is nothing to release.** A release whose commits all cancel out
  exits 5 (`nothing_to_release`, ADR-0082), in SemVer, the per-env strategies and CalVer alike. The
  message says why, and lists each pair:
  `no releasable commits since v1.4.0: every commit since then is reverted in the same release`.
- **Visible in verbose mode.** With `--verbose`, each dropped pair is logged as one line naming both
  commits. No config key, no new template data, no new `--json` field.

## Consequences

- The rendered changelog changes, which ADR-0080 allows in a minor release. That includes
  `heraut notes <tag>` and a regenerated changelog for past releases that contain a pair.
- The bump of a release with a pair can drop: a reverted `feat` no longer makes it a minor one.
- A range of nothing but pairs used to release and now exits 5. The meaning of exit 5 is unchanged,
  and the documented `heraut release || [ $? -eq 5 ]` recipe covers it; the release notes of the
  version that ships this say so.
- A commit's body decides again whether it renders, but only through git's fixed sentence and a
  hash-valued `Refs:` footer, both described in Specs 04 and 05, not through prose.
- Out of scope: a squash-merged revert pull request whose subject git did not write
  (`Revert "feat: x (#12)" (#13)` does not parse), and reverting part of a commit.
