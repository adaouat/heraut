# ADR-0075: `security` is a built-in commit type, and the body heuristic goes

- **Status**: Accepted
- **Date**: 2026-10-20
- **Deciders**: bchatard

---

## Context

The native generator groups each commit by its conventional-commit type. A commit whose type is not a
configured type falls through three built-in fallbacks: a "Security" group, a "Revert" group and a
catch-all "Other". The Security fallback is `strings.Contains(raw.Body, "security")`
(`internal/generators/native/group.go`), left over from the git-cliff taxonomy heraut replaced
(ADR-0045). The rule review of 2026-10-16 (RULE-013) found three problems:

- It matches a lowercase substring of the body, so "insecurity" matches and "Security fix" does not.
- It ignores the subject and applies only to commits of unconfigured types, so it surprises exactly the
  users who did not ask for it.
- No spec describes it.

Every other section comes from a type in `defaultTypes()` (`internal/config/commits.go`), which also
feeds the `commit verify` allow-list (ADR-0027) and the `commit create` picker. A user who wants a
Security section can already add a `security` type, but nothing does it for them.

## Decision

1. **Remove the body heuristic.** `classify` no longer looks at the commit body. A commit lands in
   Security only when its type is `security`.
2. **Add `security` to the built-in types**, rendered as `🛡️ Security`, with the description
   "A security fix or hardening". It sits right after Bug Fixes, so the default orders become: feat 0,
   fix 1, security 2, refactor 3, docs 4, perf 5, style 6, test 7, chore and ci 8. The relative order of
   the existing sections does not change; only their numbers shift by one.
3. **Users keep control.** The type merges like any other: a `commits.types` entry named `security`
   replaces it wholesale, and `remove: true` drops it from the allow-list and the changelog.
4. The Security fallback group and its order constant are deleted. Revert and Other stay fallbacks.

## Consequences

- `security: patch the token leak` and `security(auth): …` now pass `heraut commit verify` for every
  user, and `commit create` offers the type. This is a loosening of the ADR-0027 allow-list, limited to
  one word. A repository that wants it stricter sets `remove: true`.
- A commit of an unconfigured type that mentions "security" in its body moves from Security to Other.
  Such commits were misfiled by a substring match; writing the type is the supported way to get the
  section.
- The tests that pin the old behavior change on purpose: the table row "non-type subject + security body
  → Security" now expects Other, and the numeric orders of refactor and the sections after it move by
  one. No row is deleted.
- Spec 02 lists the default types and Spec 05 describes classification; both gain the new type, and
  Spec 05 states that classification looks at the type only.

## Alternatives considered

- **Whole-word, case-insensitive body match.** Fixes the false matches but keeps a hidden rule that
  depends on prose, and it still would not be documented anywhere a user looks.
- **Document a `commits.types` snippet instead of a built-in type.** Leaves the allow-list unchanged,
  but every user who wants the section has to write config that heraut can ship.

## Addendum (2026-11-08): `revert` is built in too

The changelog has always rendered `revert:` commits in a `◀️ Revert` section, but `revert` was not an
allowed type, so `heraut commit verify "revert: …"` refused the message the changelog documented.
`revert` is now a built-in type like `security`: in the verify allow-list, rendered as `◀️ Revert`
after Miscellaneous Tasks, bumping a patch like any type other than `feat`. The renderer's own Revert
fallback stays for a config that removes the type.

## Addendum (2026-12-07): the subjects git revert writes

`git revert` commits through git's sequencer, which skips the `commit-msg` hook unless the message is
edited. Its subject, `Revert "feat(config): add x"`, then fails `heraut commit check` on the pull
request, and the changelog files it under Other rather than Revert. When the reverted commit was itself a
revert, git ≥ 2.43 writes `Reapply "<subject>"`; older versions nest `Revert "Revert "<subject>""`. git
does not escape the quotes of the subject it wraps.

The parser now reads these subjects as conventional commits, so verify, `commit check`, the changelog
and the bump agree:

- `Revert "<header>"` is a `revert` commit, with the reverted header as its description. It is never
  breaking, even when the reverted header was, and bumps a patch like `revert:`.
- `Reapply "<header>"` is the reapplied commit itself: its type, scope and breaking flag. Reapplying
  a feature brings the feature back.
- The wrapped header must itself parse, nesting included, and the prefix is matched exactly as git
  writes it. `Revert "update readme"` and `revert "feat: x"` stay invalid, so the form is no way
  round the grammar. A `Revert` subject passes the type allow-list as `revert`, so removing that type
  refuses it again.

Rejected: skipping these subjects like merge and fixup commits. That passes the check but leaves the
commit under Other in the changelog and outside the bump, while `revert` is a type heraut already
documents. Out of scope: hiding a revert, and the commit it reverts, when both land in the same
release.
