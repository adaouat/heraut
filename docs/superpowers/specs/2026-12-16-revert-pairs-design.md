# T568 — drop a revert and the commit it reverts within one release

Decision record: [ADR-0084](../../adr/0084-a-revert-cancels-the-commit-it-reverts.md). This page is
the short design for planning.

## Intent

A feature reverted before it ships should not appear in that release's changelog or release notes,
and should not set the bump. Both commits disappear; the release reads as if neither happened.

## Goals

- Pair git's `Revert`/`Reapply` commits, the skill's `revert:` + `Refs: <sha>`, and a hand-written
  `revert: <header>` with the commit they undo, inside one release's range.
- The changelog, the release notes and the bump agree, through one shared function.
- A release that cancels out completely exits 5.

## Non-goals

- No config key to keep the pairs (decided: not until someone asks).
- No new template data or `--json` fields.
- Squash-merged revert pull requests, partial reverts, and reverts of merge commits.

## Anti-goals

- A `fix` or `feat` with a `Refs:` footer must never be dropped as a "revert".
- A revert of a commit from an earlier release must stay visible.

## Approaches

- Subjects only: no hash needed, but ambiguous. Rejected.
- **Hash links first (git's body line, `Refs:` footer), exact subject last.** Chosen.
- Keep both and annotate: still lists a feature that does not ship. Rejected.
- Option 2 behind a config key: adds a permanent stable key for an edge case. Rejected.

## Decided

- Pairing rules, newest first, merge reverts never paired: see ADR-0084 § Decision.
- Everything cancelled → exit 5 with a message listing the pairs, in every strategy (CalVer included).
- `--verbose` logs one line per dropped pair.

## Left to the builder

- The function's exact signature and name in `internal/conventionalcommit`.
- The shared resolver helper's home in `internal/versioning` and how CalVer's count becomes a log
  read.
- Docs to update: Specs 02 (revert note), 03 (exit 5 condition), 04 (bump), 05 (classification);
  the changelog-content page, the commit-conventions guide, the exit-codes reference, the skill if
  its wording needs it; `mise run docs:gen`.
