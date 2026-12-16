# Spec 04 — Versioning Strategies

Heraut supports four versioning strategies. The strategy is selected in
`.heraut.yml` (`versioning.strategy:`) and determines how the next version is computed
and what tag format is used.

| Strategy          | Picks bump from         | Tag namespace                | Use case                                  |
|-------------------|-------------------------|------------------------------|-------------------------------------------|
| `semver`          | Conventional commits    | Single (e.g. `v1.2.3`)       | Standard SemVer projects                  |
| `calver`          | Calendar + PATCH counter| Single (e.g. `2026.05.0`)    | Date-driven release cadence               |
| `semver-per-env`  | Conventional commits    | Per-env (e.g. `dev/1.2.3`)   | Multi-env promotion with SemVer arithmetic |
| `calver-per-env`  | Calendar + PATCH counter| Per-env (e.g. `dev/2026.05.0`)| Multi-env promotion with date-driven      |

The strategy selector is implemented in `internal/app/resolver.go` (`app.NewResolver`).

---

## SemVer

```yaml
versioning:
  strategy: semver
  tag_prefix: "v"                   # tag prefix, default "v"
  initial_version: "0.1.0"
  bump:
    mode: auto                      # auto | manual — defaults to auto when omitted
    overrides:                      # optional; see § Bump-level overrides below
      - type: chore
        bump: none
```

Version is inferred from [Conventional Commits](https://www.conventionalcommits.org/)
since the last tag.

### Bump determination

Each commit resolves to a level — `major`, `minor`, `patch`, or `none` — by checking, in
order:

1. **User overrides** (`versioning.bump.overrides`, see below) — the first matching rule
   wins.
2. **Built-in defaults**, when no override matches:

   | Commit pattern                                    | Bump level |
   |---------------------------------------------------|------------|
   | `type!:` / `type(scope)!:` prefix (e.g. `feat!:`, `fix(api)!:`) or a `BREAKING CHANGE:` / `BREAKING-CHANGE:` footer | major |
   | Any `feat:` commit (and no breaking change)       | minor      |
   | Any other conventional commit (`fix:`, chore/docs/refactor/style/test/ci/build/…), and a `git revert` subject `Revert "<header>"` | patch |
   | Not a conventional commit, and no override matched it | none (ignored) |

The release's bump is the **highest** level contributed by any commit. If nothing
contributes — every commit resolved to `none`, or none were conventional commits an
override matched — the release has no bump, which is an error (see below), not a silent
patch. `Reapply "<header>"`, the subject git writes for the revert of a revert, bumps as the
header it wraps (Spec 02 § `commits.types`). A commit paired with its revert in the same release (Spec 02 § `commits.types`, [ADR-0084](../adr/0084-a-reverted-commit-is-marked-and-does-not-bump.md)) and that revert contribute nothing: a reverted `feat` no longer makes the release a minor one. Every resolver reads the release's commits with their hashes through one helper, and CalVer counts the same log. When every commit since the last tag is part of such a pair, the release exits 5 with `no releasable commits since <ref>: every commit since then is reverted in the same release`, then one line per pair, `  - <reverted subject> (<7-char hash>), reverted by <7-char hash>`. The `!` must sit immediately before the colon in the subject's type/scope prefix —
a bare `!:` inside the description does not trigger a major bump. `BREAKING-CHANGE:` is
treated as a synonym of `BREAKING CHANGE:`, per Conventional Commits 1.0.0. Either form
must begin its own paragraph to count as a footer — either the message's first line, or
a line immediately following a blank line. A wrapped body line that merely starts with
the token (a continuation of the previous line's sentence) does not trigger a major
bump.

### Bump-level overrides

`versioning.bump.overrides` is a list of rules, evaluated in order — the first match
wins, including over the "breaking commits are major" and "feat commits are minor"
built-in defaults. Each rule sets exactly one of `type` (the conventional-commit type) or
`regex` (matched against the commit subject), optionally combined with `breaking` (`true`
or `false`) to further scope the match, plus the `bump` level to assign: `major`,
`minor`, `patch`, or `none`.

```yaml
versioning:
  bump:
    overrides:
      - type: chore
        bump: none                  # chore commits no longer contribute to the bump
      - regex: '^chore\(deps.*\)'
        bump: none
      - type: fix
        bump: minor                 # promote fixes to a minor bump
      - breaking: true
        bump: minor                 # see § Staying at v0 for a self-retiring alternative that warns
```

With a `{breaking: true, bump: minor}` override in place nothing resolves to `major`, so
`stay_at_v0` never fires and no warning is printed.

A commit whose only matching rule resolves to `none` behaves like a non-conventional
commit: it does not raise the release's bump level. If every commit since the last tag
ends up this way, `heraut release` fails with an error listing the excluded commits
(subject lines only) instead of silently cutting an empty-content release:

```
no releasable commits since v0.62.0: 3 commit(s) since then are excluded from the version bump
  - chore: bump deps
  - docs: fix typo
  - chore(ci): update workflow
```

Commits hidden by `rendering.excludes` (the built-in `chore(deps…)` and `chore(release)` among them)
still count for the bump; the excludes only hide them from the changelog. If every releasable commit
is hidden that way and a `changelog:` is configured, the resolver adds a warning (also in
`--dry-run --json` and `version next --json`) that the release will have an empty changelog section:

```
every releasable commit is hidden from the changelog by rendering.excludes: this release will have an empty changelog section
  - chore(deps): bump x
```

To stop such commits from releasing at all, give them a `none` override (above). A pre-release never
writes a changelog section and never warns.

### Staying at v0 (`stay_at_v0`)

A project that is deliberately pre-1.0 can hold breaking changes back to a minor bump
([ADR-0063](../adr/0063-hold-major-at-v0.md)):

```yaml
versioning:
  bump:
    mode: auto
    stay_at_v0: true                # optional, default false
```

While the **current major version is 0**, a release whose bump resolves to `major` — after
`bump.overrides`, so an override that yields `major` is held back too — becomes a `minor` bump
instead (`v0.68.0` → `v0.69.0`, not `v1.0.0`). heraut prints a warning naming the commits that
forced the major, the version it held back, and how to lift it:

```
! major bump held back by versioning.bump.stay_at_v0: v1.0.0 → v0.69.0 (pass --allow-major on this run to get v1.0.0 instead)
  - feat(cmd)!: scope CLI flags to commands that use them, not root
```

Pass `--allow-major` (`heraut release`, `heraut changelog`, `heraut version next`) to release the
major for one run — `heraut version next --allow-major` previews it. The warning shows in
`--dry-run` too; `heraut version next` prints it to stderr so stdout stays exactly the tag.

`--allow-major` only affects the invocation it's passed to. It cannot undo a minor release a
previous run already tagged — the auto-resolver looks at commits since the *latest* tag, and by
then the commit that forced the major is already inside it. Decide before running `release`/
`changelog` for real: preview with `heraut version next` or `--dry-run` (both side-effect-free),
then add `--allow-major` to the real run if you want it. To get the major after a minor release
has already happened, use `--set-version` instead.

The setting is ignored with `--set-version` and under `bump.mode: manual` (a `semver` setting —
`bump.mode` has no effect on `semver-per-env` environments, where `stay_at_v0` still applies),
does nothing once the current major is 1 or higher (so it can stay in the config after 1.0), and
applies to `semver` and to the `bump: auto` environments of `semver-per-env` — not to CalVer or
`promote` environments.
It is v0-only on purpose: SemVer permits breaking changes in `0.y.z` (§4) but requires a major
bump for them from 1.0.0 (§8), so holding one back above 1.0 would make the version number lie.
The changelog and release notes still mark the commits as breaking.

### Confirming major bumps (`confirm_major`)

A project can require every major release to be deliberate, at any version
([ADR-0078](../adr/0078-confirm-major-bumps.md)):

```yaml
versioning:
  bump:
    confirm_major: true             # optional, default false
```

When a release's bump resolves to `major` — after `bump.overrides`, as for `stay_at_v0` —
`heraut release` and `heraut changelog` stop at "Resolve version", before any hook, write, commit or
tag, with the Config exit code (2). `--dry-run` and `--json` refuse the same way. The message names
the tag, the commits that forced the major (five at most, then a count) and the way through:

```
v2.0.0 is a major release, and versioning.bump.confirm_major asks to confirm it: pass --allow-major on this run to release it
  - feat!: drop the v1 API
```

Pass `--allow-major` to release the major for that run. `heraut version next` does not refuse: it
prints the major tag on stdout, exits 0 and warns on stderr (in `--json`, in `warnings`) that
`release` and `changelog` will refuse it without `--allow-major`.

It applies at every major version, `0.x` → `1.0.0` included. With `stay_at_v0` also set, the hold
goes first: at `0.x` the major becomes a minor and nothing is left to confirm; from 1.0 on the hold
does nothing and the refusal applies. Opening a pre-release series on a new major
(`1.4.0` → `2.0.0-rc.1`) is refused the same way; moving an open series to a new major is already an
error (§ Pre-release lifecycle). On a version branch a major leaves the branch's range, and that
error stands (§ Maintenance branches). The setting is ignored with `--set-version` and under
`bump.mode: manual`, and applies to `semver` and to the `bump: auto` environments of
`semver-per-env` — not to CalVer or `promote` environments, which copy a version approved where it
came from.

### Prefix handling

`tag_prefix` (default `"v"`) is stripped before SemVer comparison and re-applied on output.
Tags are sorted by SemVer order, not lexicographically — `v1.10.0` is newer than
`v1.9.0`, and bumping `v1.9.0` produces `v1.10.0` (never `v1.100.0`).

Only tags carrying the prefix count. When none does (a first release), `semver` and `calver` list
every tag, and when some read as versions under another prefix (bare `1.0.0` tags while the prefix
is the `"v"` default), the resolution warns, naming the prefix most of them carry and the setting
that reads them:

```text
! no tag matches versioning.tag_prefix "v", but 2 tags look like versions with the prefix "" (e.g. 1.0.0): set versioning.tag_prefix: "" to continue from them
```

A tag's prefix is what comes before its first digit. The warning is a warning: the run goes on from
`initial_version`. A top-level `tag_format` defines its own tag shape and gets no such check.

### Pre-release tags

heraut parses tags strictly per SemVer 2.0.0 and orders them by SemVer §11 precedence in Go — it
does not depend on git's `version:refname` sort or on `versionsort.suffix` (ADR-0064) for version
resolution, the E002 regression check, `version current`, changelog section bounds, release-notes
previous-tag resolution, changelog rotation, or compare links (T334). When resolving the next
version, the current tag is the highest-precedence **release**: pre-release tags (`v1.3.0-rc.1`)
are never the bump base, and a tag carrying only build metadata (`v1.4.0+158404`) counts as the
release of its core (`1.4.0`). Tags that are not valid SemVer (`v1.02.0`, `v1.2.3.4`) are ignored.
If no tag qualifies, heraut behaves as if no tags exist and returns `initial_version`. Tags of
equal §11 precedence (e.g. `v1.4.0` and `v1.4.0+5`, which differ only in build metadata) keep
git's listing order relative to each other, since `Compare` treats them as equal and the sort is
stable.

For `semver`/`semver-per-env`, this extends to the native generator: pre-release tags are never a
range boundary and get no `CHANGELOG.md` section of their own in a *regenerated* changelog — their
commits fold into the next release's section — and a changelog/release-notes/rotation previous-tag
lookup resolves the previous *release*, never a pre-release `git describe` topology would otherwise
pick. `calver` and `calver-per-env` are unaffected: no order is injected for them, so they keep
walking git's own `version:refname` order exactly as before.

A pre-release run never writes `CHANGELOG.md` at cut time either: `heraut release` (including
`--pre-release`) and `heraut changelog --set-version X-pre` skip changelog generation and its
commit, while the tag, push and publish still happen (ADR-0064). The next final's incremental
run therefore lists those commits in its own section.

The same rules apply to `semver-per-env` (source and destination selection, and the E002
comparison). `calver-per-env` reads its tags through `versioning.format` instead, since zero-padded
CalVer versions are not SemVer: a tag counts when its version parses under the format (any number of
components, a trailing literal such as `-lts`), and source, destination and the E002 comparison order
versions by calendar value under the format.

heraut mints pre-release tags itself with `heraut release --pre-release <label>` (plain `semver` only; see [Pre-release lifecycle](#pre-release-lifecycle) below). Pre-release tags can also be created with `--set-version`.

### Pre-release lifecycle

Definitions: the **last final** is the highest-precedence tag with no pre-release identifiers; the
**core** of a version is its `MAJOR.MINOR.PATCH`; a **series** is the set of pre-release tags
sharing a core. A final release is computed as above and never uses a pre-release tag as its bump
base, so promoting `v1.4.0-rc.2` to `v1.4.0` needs no new commit.

A pre-release run (`semver` resolver, label set) resolves in this order (ADR-0064):

1. **Core** — the bump over all commits since the last final (`stay_at_v0` applied), exactly as a
   final would compute it. With no final yet, the core is `initial_version` and no commits are
   read. When `stay_at_v0` holds a major back, the warning names pre-release candidates on both
   sides (`v1.0.0-rc.1 → v0.4.0-rc.1 (… to get v1.0.0-rc.1 instead)`), the would-be counter being the
   one `--allow-major` would produce.
2. **Escalation** — *S* is the highest pre-release whose core is above the last final. If the new
   core is higher than *S*'s core, the bump level rose. A new **major** is an error
   (`ErrMajorEscalation`) unless `--allow-major`; a minor or patch rise (or a major with
   `--allow-major`) is allowed with the warning `pre-release core escalated <S.core> → <core>`
   followed by the subjects of the commits at the new bump level (max 5, then `… and N more`).
3. **Candidate** — `<core>-<label>.<N>`, where *N* is one more than the highest existing counter of
   that label on that core (`1` when none). Only tags shaped exactly `<label>.<n>` count.
4. **Monotonicity** — the candidate must sort strictly above **every** existing tag of the same
   core, finals included (`ErrPreReleaseRegression`); the highest offending tag is named.
5. **Commit requirement** — at least one commit since the **previous tag**: the highest tag, of any
   kind, that sorts below the candidate and is reachable from `HEAD` (`git tag --merged HEAD`).
   Exemption: when the previous tag is a pre-release of the **same core** and the candidate uses a
   different, higher label (`beta.2` → `rc.1`), no new commit is needed, as with promotion to the
   final; re-cutting the same label, or a previous tag of a different core, still requires one.
   The exemption chains on a single commit: `beta.1` → `rc.1` → `rcx.1` each need no new commit.
   Tags on other branches never count. The result's `CurrentTag` is that previous tag (else the
   last final), which is the range the release notes span.

**Label grammar**: one SemVer identifier — `[0-9A-Za-z-]+`, not purely numeric, no dots. heraut
always appends `.N`. Ordering between labels is §11's ASCII ordering (`alpha < beta < rc`; `RC`
sorts below `rc`).

Worked examples (last final `v1.3.0`):

| Commits since `v1.3.0` | Existing tags   | Label  | Result                                              |
|------------------------|-----------------|--------|-----------------------------------------------------|
| `feat: X`              | —               | `beta` | `v1.4.0-beta.1`                                     |
| + `fix: bug`           | `beta.1`        | `beta` | `v1.4.0-beta.2`                                     |
| (same)                 | `beta.2`        | `rc`   | `v1.4.0-rc.1`                                       |
| (same)                 | `rc.1`          | `beta` | error: `v1.4.0-beta.3` would sort below `v1.4.0-rc.1` |
| (none new)             | `rc.1`          | `rc`   | error: no commits since `v1.4.0-rc.1`               |
| `fix: A`               | —               | `rc`   | `v1.3.1-rc.1`                                       |
| + `feat: B`            | `v1.3.1-rc.1`   | `rc`   | `v1.4.0-rc.1` + escalation warning                  |
| + `feat!: C`           | `v1.4.0-rc.1`   | `rc`   | error: major escalation                             |
| (same)                 | `v1.4.0-rc.1`   | `rc` + `--allow-major` | `v2.0.0-rc.1` + escalation warning |

Error messages:

- `pre-release series v1.4.0-rc.1 would escalate to a new major 2.0.0: breaking change(s) since
  v1.3.0 — pass --allow-major to open the 2.0.0 series, or ship 1.4.0 first`, followed by the
  breaking commit subjects.
- `v1.4.0-beta.3 would sort below existing v1.4.0-rc.1 — ship 1.4.0 or use a label that sorts
  higher`.
- `no commits since v1.4.0-rc.1 — create at least one commit before running heraut release`.

### Initial version

When no tags matching the prefix exist, the resolver returns `initial_version` (default
`0.1.0`) — the first release does not bump.

### Manual mode

`bump.mode: manual` requires `--set-version X.Y.Z` to be passed to `heraut release` or
`heraut changelog`. If omitted, the command fails immediately with a runtime error
(exit code 3 — see [Spec 01 § Exit codes](01-overview.md#exit-codes)) before any git
operations. `heraut version next` also accepts `--set-version` and then prints the tag without
resolving a version from git history; without it, it fails with that same error. Since manual
mode only exists for `semver` (§ Staying at v0 above), the `X.Y.Z` passed here is validated as
SemVer v2 like any other `semver` `--set-version` (ADR-0064): a non-SemVer value such as
`2024.03` is a config error naming `--set-version`, not an opaque tag string.

`--set-version` is not exclusive to manual mode — passed to *any* strategy, it short-circuits
bump resolution entirely and bypasses the git calls that version resolution would make, exactly
as described here (see also [Spec 03 § `heraut release`](03-commands.md#heraut-release)). `calver`
and `calver-per-env` have no manual mode and keep today's lenient check (non-empty, no
whitespace) regardless of shape.

### Maintenance branches

Decision record: [ADR-0065](../adr/0065-branch-aware-semver-resolution.md).

When `versioning.branches` is set (`semver` only — see
[Spec 02 § `versioning.branches`](02-configuration.md#versioningbranches)), automatic resolution
first reads the current branch (`git rev-parse --abbrev-ref HEAD`, then on a detached `HEAD` the
`CI_COMMIT_BRANCH`, `GITHUB_REF_NAME` (branch refs only) and `BUILD_SOURCEBRANCH` (`refs/heads/`
refs only, prefix stripped) variables)
and matches it against the entries. Without the block no branch detection happens and every
branch resolves exactly as described above. `bump.mode: manual` and `--set-version` skip branch
detection too: the version is the one passed.

| Branch | Resolution |
|---|---|
| release branch (exact `name`, no `range`) | as above: global tags |
| maintenance branch (`range`, or a glob with a range derived from the branch name) | the maintenance rules below |
| unlisted, or unknown | as above for previews; publishing is refused unless `--force` (see [Spec 03](03-commands.md#heraut-release)) |

**Maintenance rules.** Given the matched range `[lo, hi)` — `N.x` is `>=N.0.0 <(N+1).0.0`,
`N.M.x` is `>=N.M.0 <N.(M+1).0`:

- **Base.** The highest-precedence *final* tag in `git tag -l <prefix>* --merged HEAD
  --sort=-version:refname`, ordered by SemVer precedence as above, whose core lies in
  `[lo, hi)`. Tags cut on other lines (`v2.0.0` on `main`) are not reachable and never become the
  base; a pre-release is never the base; a build-metadata tag (`v1.3.1+5`) is the release of its
  core.
- **Commits.** `git log <base>..HEAD`, as above but from the reachable base.
- **Bump.** The normal rules, `stay_at_v0` first. The resulting version must lie in `[lo, hi)`.
- **Collision guard.** `git tag -l <next-tag> <next-tag>+*`; a non-empty result means the version
  was released on another branch — as `<next-tag>` or as a build-metadata tag of it
  (`v1.3.2+7`, ADR-0064) — and resolution fails naming the tag found. A pre-release
  (`v1.3.2-rc.1`) is not a collision.

**`version current`.** On a maintenance branch, `heraut version current` reports the line's
base: the highest final tag reachable from `HEAD` whose core lies in `[lo, hi)`
(`git tag -l <prefix>* --merged HEAD --sort=-version:refname`). With `--include-pre-release` it is
the highest tag of any kind whose core lies in the range. No such tag is an error naming the range
(`no tags found in range 1.3.x reachable from release/1.3`). Release and unlisted branches report
the global tag as above.

**Pre-releases.** `--pre-release <label>` is allowed on a maintenance branch, with one change to
[Pre-release lifecycle](#pre-release-lifecycle): the last final `L` is the line's base, read from
`git tag -l <prefix>* --merged HEAD --sort=-version:refname` before `git log <L>..HEAD` (no
in-range final → the no-in-range-release error). The core bumped from `L` must lie in `[lo, hi)`,
otherwise the same out-of-range error as a final (`feat: y would release 1.4.0, outside
release/1.3 (>=1.3.0 <1.4.0)`). The same merged listing then supplies the previous tag for the
commit requirement; it is not read twice. The counter and the monotonicity check stay global
(all tags), since a maintenance core is distinct from every core on `main`. Escalation compares
only the line's own open series — pre-releases whose core lies in `[lo, hi)` — so a higher
series opened on `main` (`v2.1.0-rc.1`) neither escalates nor masks the line's.
`release/1.3` + `--pre-release rc` → `v1.3.2-rc.1`. A glob-matched branch whose range cannot be
derived is a Config error under `--pre-release` too: only `--set-version` is exempt.

`--set-version` stays the manual escape hatch: it is not range-checked, skips branch detection,
and a matched glob whose range cannot be derived from the branch name is not an error under it.
The collision guard still applies: resolution runs `git tag -l <tag> <tag>+*` (only `<tag>` when
`--set-build-id` adds build metadata itself) and fails with the tag-exists error (Runtime) when it
lists anything. Since [ADR-0073](../adr/0073-set-version-always-probes-for-an-existing-tag.md) this
holds for every strategy and with or without a `branches` block (CalVer strategies probe the exact
tag), for every run that tags; `version next` and a `changelog` run without `--tag` probe only as
before. `--force` never skips the probe ([ADR-0081](../adr/0081-force-means-release-from-here.md)).

**Worked examples.** History: `main` has `v1.3.0 → v1.3.1 → v1.4.0 → v2.0.0`; `release/1.3` cut
from `v1.3.1`; `release/1.x` cut from `v1.4.0`. Config:
`branches: [{name: main}, {name: "release/*"}]`.

| # | Branch / commit | Without `branches` | With `branches` |
|---|---|---|---|
| 1 | `release/1.3`, `fix: x` | `v2.0.1` | `v1.3.2` |
| 2 | `release/1.3`, `feat: y` | `v2.1.0` | out-of-range error (1.4.0 outside `1.3.x`) |
| 3 | `release/1.x`, `feat: z` | `v2.1.0` | `v1.5.0` |
| 4 | `release/1.x`, `feat!: …` | `v3.0.0` | out-of-range error (2.0.0 outside `1.x`) |
| 5 | `main`, `fix: w`, with `v1.3.2` on `release/1.3` | `v2.0.1` | `v2.0.1` (unchanged) |
| 6 | `release/1.3`, `v1.3.2` already tagged elsewhere | collides | tag-exists error |
| 7 | detached HEAD, `CI_COMMIT_BRANCH=release/1.3` | — | as #1 |
| 8 | `feature/foo`, `heraut release` | `v2.0.1` | unlisted-branch error; `--force` → `v2.0.1` |
| 8b | `feature/foo`, `heraut version next` | `v2.0.1` | `v2.0.1` (unchanged) |
| 9 | `release/1.3`, `heraut version current` | `v2.0.0` | `v1.3.1` |
| 10 | `release/1.3`, `--pre-release rc` | `v2.0.1-rc.1` | `v1.3.2-rc.1` |
| 11 | `release/legacy` (matches `release/*`, no derivable version), `--set-version 7.8.0` | `v7.8.0` | `v7.8.0` (no derivation error) |
| 11b | `release/legacy`, no `--set-version` | `v2.0.1` | derivation error naming the branch |
| 12 | `release/7.8.0` (matches `release/*`; a version branch), `heraut release` | `v2.0.1` | `v7.8.0`: the name is the version, commits never bump it |
| 12b | `release/7.8.0`, `v7.8.0` already tagged | collides | tag-exists error with the `--set-version 7.8.0 --set-build-id <id>` hint; `heraut changelog` without `--tag` re-renders `v7.8.0` instead |
| 12c | `release/7.8.0`, `--pre-release rc` | `v2.0.1-rc.1` | `v7.8.0-rc.1`, then `-rc.2` (each repeat needs a new commit); refused once `v7.8.0` exists |
| 12d | `release/7.8.0`, a higher release already merged into the branch | — | `v7.8.0` plus a warning that the branch version is lower than its history |
| 12e | `release/1.0.0` with `stay_at_v0` set | — | `v1.0.0`: nothing is bumped, so nothing is held back |
| 12f | `release/7.8.0`, `heraut version current`, nothing tagged `7.8.0` yet | — | `v7.7.0`, the highest tag in the branch's history |

**Errors.**

| Condition | Message (abridged) | Exit |
|---|---|---|
| two entries match the branch | `branch matches more than one versioning.branches entry: entries "…", "…" all match branch "…"` | Config |
| matched glob, no derivable version in the branch name (auto resolution only) | `cannot derive a maintenance range from the branch name: branch "release/legacy" matches versioning.branches[1] ("release/*") …` | Config |
| unlisted or unknown branch on a publishing command, no `--force` | `branch matches no versioning.branches entry: …` | Config |
| no in-range final reachable from `HEAD` | `no release in range 1.3.x in the history of release/1.3 — tag the branch's starting point or pass --set-version` | Runtime |
| next version outside the range | `feat: y would release 1.4.0, outside release/1.3 (>=1.3.0 <1.4.0) — land it on a branch whose range allows it, or on main` | Runtime |
| next tag already exists | `tag already exists: v1.3.2 (cut on another branch) — pick the next free version with --set-version` | Runtime |
| version branch already released (a run that tags) | `tag already exists: v7.8.0 — branch version 7.8.0 is already released; for a repeat build pass --set-version 7.8.0 --set-build-id <id>` | Runtime |
| pre-release that would sort below an existing tag of the branch version | `v7.8.0-rc.2 would sort below existing v7.8.0 — a pre-release of branch version 7.8.0 cannot follow it …` | Runtime |

---

## CalVer

```yaml
versioning:
  strategy: calver
  format: "YYYY.MM.PATCH"       # CalVer format string
  tag_prefix: ""
```

The version is derived from the current date plus a `PATCH` counter that resets when
the calendar period changes.

Like SemVer, a release needs at least one commit since the current tag (`calver` and the `auto`
environments of `calver-per-env`): with none, the resolution stops with `no commits since <tag>`,
exit 5, so a re-run or a retry never tags the same commit twice. A new period does not lift it; a
date-only release takes a commit or `--set-version`.

### CalVer format tokens

| Token    | Description                        | Example value |
|----------|------------------------------------|---------------|
| `YYYY`   | 4-digit calendar year, or the ISO year when the format also has `WW` | `2026` |
| `MM`     | 2-digit month (zero-padded)        | `05`          |
| `DD`     | 2-digit day of month (zero-padded) | `07`          |
| `WW`     | 2-digit ISO week number (01–53)    | `19`          |
| `QQ`     | Quarter (1–4)                      | `2`           |
| `SS`     | Semester (1–2)                     | `1`           |
| `SPRINT` | Manually-managed sprint counter    | `5`           |
| `PATCH`  | Auto-incrementing patch (required) | `0`, `3`      |

With `WW` in the format, `YYYY` is the **ISO year** (the year the ISO week belongs to), so the days
around New Year pair correctly: 2027-01-01 is week 53 of 2026 and renders `2026.53.x`, and
2025-12-29 is week 1 of 2026 and renders `2026.01.x`. Formats without `WW` keep the calendar year
([ADR-0067](../adr/0067-calver-iso-year-with-week.md)).

All dates are read in **UTC**, whatever the machine's time zone, so the same moment gives the same
version on a laptop and on a CI runner. The base for the next version is the **highest** existing tag
that parses under the format (compared year, then semester, quarter, month, week, day, sprint, patch),
not the first tag `git` lists: a leading `SPRINT` or any other order `git`'s version sort gets wrong
cannot make heraut issue a tag that already exists. Tags that do not parse are ignored.

Under `calver-per-env` the same order picks every "latest" tag: `Result.CurrentTag` (and so the
`previous_tag` hook variable and `heraut version current`), the source tag a promotion copies, and the
destination tag the E002 check compares against. Ties keep `git`'s order.

`PATCH` is mandatory and must be the last *non-literal* token — a trailing literal
suffix after it (e.g. `YYYY.MM.PATCH-rc`) is allowed. It resets to `0` whenever the
period defined by the other tokens changes (e.g. new month for `YYYY.MM.PATCH`), and
increments by one for each release within the same period.

`SPRINT` is the only token not derived from the clock. Set it in
`versioning.sprint` and advance it manually with `heraut version sprint bump` at the
start of each sprint. When sprint changes, `PATCH` resets to `0` on the next release.

`heraut init` prompts for the initial `sprint` value when the selected CalVer format
contains `SPRINT`; it writes the entered value to `versioning.sprint` in the generated
`.heraut.yml`.

### Common format examples

| Format              | Example tags                          | Period    |
|---------------------|---------------------------------------|-----------|
| `YYYY.MM.PATCH`     | `2026.05.0`, `2026.05.1`              | Monthly   |
| `YYYY.MM.DD.PATCH`  | `2026.05.07.0`                        | Daily     |
| `YYYY.WW.PATCH`     | `2026.19.0`                           | Weekly    |
| `YYYY.QQ.PATCH`     | `2026.2.0`, `2026.2.1`                | Quarterly |
| `YYYY.SS.PATCH`     | `2026.1.0`, `2026.2.0`                | Bi-annual |
| `YYYY.SPRINT.PATCH` | `2026.5.0`, `2026.5.1`                | Sprint    |
| `YYYY.PATCH`        | `2026.0`, `2026.1`                    | Yearly    |

### Sprint example

```yaml
versioning:
  strategy: calver
  format: "YYYY.SPRINT.PATCH"
  sprint: 5   # bumped by the PO at the start of each sprint
```

`heraut version sprint bump` increments `sprint` from `5` to `6` and writes back. The
next release after the bump produces `2026.6.0`.

### Period-change resolution

The resolver compares the period of the current date against the period of the latest
tag's date. If they differ, `PATCH` resets to `0`. If they match, `PATCH` becomes the
latest tag's `PATCH` + 1.

The "period" depends on which tokens appear in `format`:

| Format contains | Period bucket                |
|-----------------|------------------------------|
| `YYYY.MM`       | Calendar month               |
| `YYYY.WW`       | ISO week (of the ISO year)   |
| `YYYY.MM.DD`    | Calendar day                 |
| `YYYY.QQ`       | Calendar quarter             |
| `YYYY.SS`       | Calendar semester            |
| `YYYY.SPRINT`   | The `sprint` config value    |
| `YYYY` only     | Calendar year                |

---

## SemVer per environment

```yaml
versioning:
  strategy: semver-per-env

environments:
  dev:
    tag_format: "dev/{version}"   # tags: dev/1.0.1, dev/1.0.2
    branch: develop
    bump: auto
  prod:
    tag_format: "prod/{version}"  # tags: prod/1.0.0, prod/1.0.1
    branch: main
    bump: promote                 # promote = take version from latest dev tag
```

Each environment has its own tag namespace. Typically one environment uses `bump: auto`
to drive version computation; others use `bump: promote` to receive copies.

### Tag format

Each environment specifies its tag structure via `tag_format`, a string containing the
mandatory `{version}` token. The token can appear anywhere, enabling any ordering. The
`{env}` token is also available (substituted with the environment name).

| `tag_format`          | Example tags    | Pattern        |
|-----------------------|-----------------|----------------|
| `"dev/{version}"`     | `dev/1.0.2`     | ENV/SEMVER     |
| `"{version}/dev"`     | `1.0.2/dev`     | SEMVER/ENV     |
| `"{version}_dev"`     | `1.0.2_dev`     | SEMVER_ENV     |
| `"dev_{version}"`     | `dev_1.0.2`     | ENV_SEMVER     |
| `"release/{version}"` | `release/1.0.2` | custom prefix  |
| `"{env}/{version}"`   | `dev/1.0.2`, `prod/1.0.2` | shared format using `{env}` |

The `{version}` / `{env}` substitution is implemented in `internal/versioning/tagfmt/`,
shared between both per-env strategies ([ADR-0009](../adr/0009-generic-perenv-resolver.md)).

Instead of repeating an identical `tag_format` on every environment, set it once at the
top-level `versioning.tag_format` using `{env}`; a per-environment `tag_format` always
overrides the common one when both are set. See
[Spec 02 § Common `tag_format`](02-configuration.md#common-tag_format).

A third token, `{build}`, is available for CI build IDs (e.g. `"{env}/{version}+{build}"`
→ `uat/7.4.1+158404`) — populated by `--set-build-id <id>` on `heraut changelog`/`heraut release`/`heraut version next`,
requires `--set-version` to also be passed. See
[Spec 02 § `{build}` token](02-configuration.md#build-token--ci-build-ids) for the full
reference.

### Bump modes

**`bump: auto`** — resolves the latest tag in **this environment's own** namespace by
SemVer (not lexicographically, so `dev/1.10.0` beats `dev/1.9.0`), reads conventional
commits since that tag, and
increments the patch/minor/major component accordingly. The same pre-release-tag skip
policy as plain SemVer applies (§ Pre-release tags): a tag like `dev/1.3.0-rc.1` is
skipped in favor of `dev/1.2.3` when selecting the current tag.

**`bump: promote`** — resolves the latest tag of the source environment, strips the
source format to extract the bare version, and renders it under the destination format.
Example: `dev/1.0.2` → `prod/1.0.2`. Applies the same pre-release-tag skip policy as
`bump: auto` (§ Pre-release tags above) — a pre-release tag sorting first in the source
environment is never selected as the promotion candidate.

The source environment is determined by the optional `source:` field (see
[ADR-0008](../adr/0008-promote-source-env.md)):

- **`source` omitted** — backward-compatible default: the single `bump: auto`
  environment is used. Validation error if zero or more than one `auto` environment
  exists.
- **`source: <env>`** — promotes from the named environment regardless of its `bump`
  mode. Enables disambiguation when multiple `auto` environments exist, and chaining
  (e.g. `prod` promotes from `preprod`, which itself promotes from `dev`).

### Promotion guards (E001/E002/E003)

Three hard-fail conditions are checked before any tag is created
([ADR-0007](../adr/0007-version-promotion-error-handling.md)):

| Code | Condition                                                                | Bypassed by `--force`?   |
|------|--------------------------------------------------------------------------|--------------------------|
| E001 | The candidate target tag already exists                                  | No — the run stops before anything is written ([ADR-0081](../adr/0081-force-means-release-from-here.md)) |
| E002 | The destination environment is already at a version strictly greater than the candidate | Yes           |
| E003 | The source environment has no tags yet (nothing to promote)              | No — `--force` has no effect |

Each error message includes the source env, destination env, candidate version, and
the latest tag(s) involved. A destination already at *exactly* the candidate version
doesn't reach E002's strict-greater-than check — E001 already caught it, since the
candidate tag would already exist.

### Version resolution logic

For `bump: promote` (the path the E001/E002/E003 guards apply to):

1. List all tags matching the **source** environment's glob (derived from its
   `tag_format` via `tagfmt.GlobPattern`)
2. Sort by version order (not lexicographically), skipping any pre-release tag
   (§ Pre-release tags) — **E003** fires here if no qualifying source tag remains
3. Extract the bare version from the latest qualifying source tag
4. Render the candidate tag under the destination environment's `tag_format`
5. Check **E001** (candidate tag already exists)
6. Check **E002** (destination already ahead of the candidate)
7. Pass the resolved tag to downstream generators / platforms

`bump: auto` follows the same list → sort → skip-pre-release shape (§ Bump modes above)
but computes the next version from commits or the clock instead of promoting one, and
has no E001/E002/E003 guards — there's nothing to promote, so nothing to guard against.

heraut resolves the tag itself and passes it to the changelog/release-notes generator and
publish drivers directly — it does not rely on any of them to independently re-derive a
tag pattern from `tag_prefix`/`tag_format`. `changelog.tag_pattern` (native's own tag-walk
scope) is a separate, generator-level concern — see
[Spec 02 § Content generation](02-configuration.md#content-generation).

---

## CalVer per environment

```yaml
versioning:
  strategy: calver-per-env
  format: "YYYY.MM.PATCH"       # CalVer format for the version component

environments:
  dev:
    tag_format: "dev/{version}"   # dev/2026.05.0
    bump: auto
  prod:
    tag_format: "prod/{version}"  # prod/2026.05.0
    bump: promote
```

Combines CalVer versioning (§ CalVer format tokens) with the multi-environment tag
model (§ SemVer per environment: tag format, bump modes, source field, E001/E002/E003).

**`bump: auto`** — finds the latest tag for the environment (by CalVer order, not
lexicographic), then computes the next version from the clock:

- If the calendar period has changed: `PATCH` resets to `0`.
- Within the same period: `PATCH` increments by one.

Unlike `semver-per-env`, **no conventional commit parsing** is performed — the CalVer
version advances purely from the date.

**`bump: promote`** — same source resolution, `source:` field semantics, and
E001/E002/E003 checks as `semver-per-env`, including E002's regression check — one
dot-separated-integer comparison implements it for both strategies, since both SemVer
(`1.2.3`) and CalVer (`2026.05.3`) versions compare correctly component-by-component this
way. There is no separate CalVer-specific ordering.

---

## Generic per-env resolver internals

The two per-env strategies share a single implementation
([ADR-0009](../adr/0009-generic-perenv-resolver.md)):

```
internal/versioning/perenv/
   resolver.go    — VersionCalculator interface + New(runner, cfg, env, force, calc)
   auto.go        — auto mode (list tags → sort → bump from commits or date)
   promote.go     — promote mode (resolve source → strip → re-render → E001/E002/E003)
```

The `VersionCalculator` interface has two methods:

- `BumpAuto(tags []string, commits []string) (string, error)` — implemented by
  `internal/versioning/semver/`
- `BumpFromDate(tags []string) (string, error)` — implemented by
  `internal/versioning/calver/`

`app.NewResolver` selects which `VersionCalculator` to wire when constructing a
`perenv.Resolver`. SemVer and CalVer per-env modes share the same package; only the
calculator differs.
