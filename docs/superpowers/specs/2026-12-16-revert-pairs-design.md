# T568 — a commit reverted in its own release is marked, and does not bump

Decision record: [ADR-0084](../../adr/0084-a-reverted-commit-is-marked-and-does-not-bump.md). This page is
the short design for planning.

## Intent

A reader waiting for a feature or fix should see, in the release notes, that it is missing because it
was reverted, by whom and where. The version bump should reflect only what shipped.

## Goals

- Pair git's `Revert`/`Reapply` commits, the skill's `revert:` + `Refs: <sha>`, and a hand-written
  `revert: <header>` with the commit they undo, inside one release's range.
- A pair adds nothing to the bump; a release made only of pairs exits 5.
- The reverted commit renders in its usual section with `[**reverted**]` and a `commit.revert` block
  naming the revert (hash, author, PR); the revert's own line goes.
- Notes and bump agree, through one shared pairing function.

## Non-goals

- No config key; template data (`.RevertedBy`) and the overridable block cover customization.
- Squash-merged revert pull requests, partial reverts, and reverts of merge commits.

## Anti-goals

- A commit is never treated as a revert because its text says "revert" (`feat: add revert
  mechanism` stays a feature); a `fix` with `Refs: <sha>` is never a revert.
- A revert of a commit from an earlier release must stay visible under Revert.

## Approaches

- Linking: subjects only (ambiguous) vs **hash first, exact subject last** (chosen).
- Rendering: hide both (reader never learns) / both under Revert (reader looks under Features) /
  **marked in place, revert folded into the line** (chosen) / any of these behind a key (rejected).
- Layout: **one line** (chosen; GitHub/GitLab render a continuation line identically) vs two lines.

## Decided

See ADR-0084 § Decision: pairing rules, newest first, chains, merge reverts, bump, exit 5 in every
strategy, the `RevertedBy` field, the marker order (`[**reverted**]` before `[**breaking**]`), the
`commit.revert` default, contributors, plain text; no verbose log line.

## Left to the builder

- The pairing function's signature and name in `internal/conventionalcommit`.
- The shared resolver helper's home in `internal/versioning`, and how CalVer's count becomes a log
  read.
- Making sure enrichment still resolves the revert commit's author and PR though it is not rendered
  on its own line.
- Docs: Specs 02 (revert note), 03 (exit 5 condition), 04 (bump), 05 (classification, template data,
  blocks); the changelog-content and templates user pages, the commit-conventions guide, the
  exit-codes reference, the skill if needed; `mise run docs:gen`.
