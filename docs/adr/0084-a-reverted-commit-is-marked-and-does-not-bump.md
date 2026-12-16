# ADR-0084: A commit reverted in its own release is marked, and does not bump

- **Status**: Accepted
- **Date**: 2026-12-16
- **Deciders**: bchatard

---

## Context

A feature reverted before its release shows up twice in that release's changelog: once under
Features, as if it shipped, and once under `◀️ Revert`, in a section the reader has to connect to it
by hand. The reverted `feat` also still sets the bump, so a release that ships no new feature is a
minor one. ADR-0075's second addendum taught the parser the subjects `git revert` writes, and left
this case out of scope.

Hiding both commits would fix the bump and the Features list, but it loses something readers want: a
contributor or user waiting for that feature or fix should be able to see, in the notes, that it is
missing because it was reverted, by whom, and where.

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

How a revert is linked to the commit it undoes:

1. **Subjects only.** No hash needed, but two commits can share a subject, and the git and skill
   forms already carry a hash.
2. **Hash first, subject last.** git's body line and the `Refs:` footer name the reverted commit
   exactly; the subject covers the hand-written form. Chosen.

How the pair is rendered:

1. **Hide both.** Features and the bump are right, but the reader never learns the item was
   reverted.
2. **Both in the Revert section, as one line.** Features lists only what shipped, but a reader looks
   for their item under Features and does not find it.
3. **The reverted commit stays in its section, marked as reverted, with the revert on the same
   line; the revert's own line goes.** The reader finds the item where they look for it, and the
   marker says it did not ship. Chosen.
4. **Any of these behind a config key.** A key is part of ADR-0080's stable surface for good. Template
   data and an overridable block already let a project change the rendering, so no key is added.

## Decision

**Within one release, a revert is paired with the commit it reverts. The pair contributes nothing to
the bump. The reverted commit is rendered in its usual section, marked as reverted and naming the
revert; the revert is not rendered on its own line.**

### Pairing

- **Which commits are reverts.** A commit whose body has a line starting `This reverts commit
  <sha>` (git's form, any type, so `Reapply` counts), or whose parsed type is `revert` (`revert:`
  or `Revert "<header>"`). The word "revert" in a subject or body means nothing on its own:
  `feat: add revert mechanism` is a feature. The `Refs:` and subject links below apply only to
  commits of type `revert`, so a `fix` with `Refs: <sha>` pairs with nothing.
- **How the reverted commit is found**, the first link that resolves wins:
  1. git's body line `This reverts commit <sha>.`, a full hash.
  2. a `Refs:` footer value of 7 to 64 hex characters (SHA-1 and SHA-256 alike) that is the prefix of exactly one commit in
     the release. Ticket refs such as `Refs: #12` are not hashes and are ignored.
  3. the revert's description equals, byte for byte, the subject of an earlier commit in the
     release. The nearest such commit is chosen.

  The two hash links (1 and 2) name their commit exactly, so they pair wherever the commit sits in
  the log; only the subject link needs the target to come earlier. A link that does not resolve
  inside the release is skipped and the next one is tried: when git's body line names a commit
  outside the release, the `Refs:` and subject links still apply, so a cherry-picked revert can pair
  with an in-range commit of the same subject. A revert whose links all point outside stays under
  Revert.
- **Any type can be reverted**: `feat`, `fix`, a breaking change, a commit that is not conventional
  at all (git's body line pairs `Revert "Update readme"`, which the parser refuses as a subject).
- **Same release only.** The reverted commit must be among the release's commits. A revert of a
  commit from an earlier release is not paired, and renders under Revert as today (see the links
  above for what happens when only the first link points outside).
- **Newest first.** Reverts are resolved from the newest commit back, and a link to a commit already
  paired is ignored, so with two reverts of the same commit the newest marks it and the older one stays under Revert
  as today. For A,
  `Revert A`, `Reapply A`, the reapply pairs with the revert: A shipped and renders unmarked, and the
  revert and the reapply are not rendered. A pair whose reverted commit is itself a revert is never
  rendered. When a chain ends with a revert, A is marked as reverted by the revert that first undid
  it, and the later reapply and revert pair with each other.
- **Merge reverts are not paired.** git writes `This reverts commit <sha>, reversing changes made to
  <sha>.` for `git revert -m`. Marking the merge commit would say nothing about the commits it
  brought in, so such a revert renders under Revert as today.
- **Commit type allow-list does not matter.** Pairing reads hashes and parsed types: it still
  applies when a config removes `revert` from `commits.types`.
- **One implementation.** A pure function in `internal/conventionalcommit` takes the release's
  commits (hash and message) and returns the pairs. The native generator and the resolvers both
  call it, so the notes and the bump always agree.

### Bump

- **A pair contributes nothing.** Neither the reverted commit nor its revert enters
  `DetermineBump`: a reverted `feat` no longer makes the release a minor one, a reverted `feat!`
  no longer makes it a major one.
- **Resolvers read hashes.** Every resolver that reads commits since a tag reads `%H%x01%B%x00`
  through one shared helper. CalVer reads the same log instead of `rev-list --count`.
- **When everything is paired, there is nothing to release.** A release whose commits are all pairs
  exits 5 (`nothing_to_release`, ADR-0082), in SemVer, the per-env strategies and CalVer alike. The
  message says why and lists each pair:
  `no releasable commits since v1.4.0: every commit since then is reverted in the same release`.
  Nothing is lost: the next release's range holds the same commits, and its notes show them marked.

### Rendering

- **Template data.** Each rendered commit gains `RevertedBy`: the revert commit, with the same
  fields as any rendered commit (`ShortHash`, `CommitURL`, `Author`, `PR`, …), or nil when the
  commit was not reverted. Adding a field is a minor change under ADR-0080.
- **`commit.message`** puts `[**reverted**]` before the description, ahead of `[**breaking**]`
  when both apply, and appends the new block when `RevertedBy` is set.
- **New block `commit.revert`**, given the revert commit, overridable through `rendering.templates`
  like `commit.ticket`. Its default renders the hash (linked when heraut knows the repository), the
  author's handle and the pull request when enrichment found them:

  ```
  - *(ui)* [**reverted**] add more flowers - ([abc1234](…)) by @ada in [#12](…) (reverted in [def5678](…) by @grace in [#15](…))
  ```

  One line per commit, as everywhere else: GitHub and GitLab render an indented continuation line
  in the same list item anyway, and a project that wants it can start its override with a newline.
  A project that wants reverted commits out of its notes wraps its `commit.message` override in
  `{{ if not .RevertedBy }}`.
- **Contributors and tickets.** The reverted commit is rendered, so its tickets and author count as
  before. The revert's author appears on the line and counts as a contributor. Commit statistics
  still count every commit of the range.
- **Plain text.** `heraut notes --format text` keeps the marker as `[reverted]` and the block's text.
- **No separate log.** The marked lines and the exit-5 message already name each pair; no verbose
  line is added, so the generator needs no logger.

## Consequences

- The rendered notes change, which ADR-0080 allows in a minor release: the revert's own line goes,
  and the reverted commit gains the marker and the block. That includes `heraut notes <tag>` and a
  regenerated changelog for past releases that contain a pair.
- A project that overrides `commit.message` loses the revert's own line and gets no marker until it
  uses `.RevertedBy` in its override. The release notes of the version that ships this say so.
- The bump of a release with a pair can drop.
- A range of nothing but pairs used to release and now exits 5. The meaning of exit 5 is unchanged,
  and the documented `heraut release || [ $? -eq 5 ]` recipe covers it; the release notes say so.
- A commit's body decides again how a commit renders, but only through git's fixed sentence and a
  hash-valued `Refs:` footer, both described in Specs 04 and 05, not through prose.
- Out of scope: a squash-merged revert pull request whose subject git did not write
  (`Revert "feat: x (#12)" (#13)` does not parse), and reverting part of a commit.
