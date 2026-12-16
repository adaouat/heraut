# Héraut Build Roadmap

> Status: Active  
> Repo: `github.com/adaouat/heraut`

This roadmap is the executable plan for bringing Héraut to v1.0 with the feature set
described in `docs/specs/`. Each task carries an inline `[ ] / [x]` checkbox — read the
headings for what to do next, read the surrounding prose for *why* and *how*.

The behavioural authority is `docs/specs/` (six numbered specs); the architectural
authority is `docs/adr/` (indexed in `docs/adr/README.md`). Where this roadmap mentions "behaviour", the specs
win; where it mentions a "decision", the ADR wins. If you find a disagreement between
roadmap and spec/ADR, fix the roadmap.

---

## Overview

Héraut is a Go CLI that resolves versions, generates changelogs, and publishes releases to
GitHub / GitLab — wrapping `git` for git operations and publishing through the forges' APIs
(`go-github` and `client-go`, ADR-0077 and ADR-0069), with
changelog/release-notes generation built in (`native`, no external generator dependency —
ADR-0045) and PR/MR commit enrichment via direct HTTP against the GitHub/GitLab/Azure DevOps
APIs (ADR-0043). This roadmap captures the work to take it from an empty repo to a v1.0
release.

The goals of v1.0:

1. Implement the full feature set described in `docs/specs/` (four versioning
   strategies, one built-in generator, two publish platforms plus a third forge type for
   enrichment-only, init/check/commit/whatsnew tooling).
2. Establish a clean public home with proper distribution: GitHub Releases (raw
   binaries) and a GHCR container image.
3. Design internal packages with clear boundaries so the foundational ones (exec runner,
   config loading, exit codes, UI theming, update-check) could be extracted into a shared
   Go library later when other CLIs need them. Done: `github.com/adaouat/forge` now
   provides these (see [ADR-0014](../adr/0014-self-update-architecture.md), superseded,
   for the self-update → forge/updatecheck migration).

The `docs/specs/` (six numbered specs) and the ADRs in `docs/adr/` are authoritative.

---

## Working process

Each task follows the two-step roadmap flow defined in
[`.claude/rules/workflow.md`](../../.claude/rules/workflow.md):

1. **Implement** — confirm the task is `[ ]`, then do the work (TDD: failing test first,
   then implementation).
2. **Done** — flip `[ ]` → `[x]`, add a one-paragraph note under the task describing
   actual decisions, deferred items, or deviations. Commit implementation + roadmap
   update together.

Task status markers:

| Marker | Meaning     |
|--------|-------------|
| `[ ]`  | Not started |
| `[x]`  | Done        |

One task at a time. The roadmap always reflects the current state of the branch.
TDD is required — write the failing test before writing implementation code.

---

## Architecture

The current package layout and tech stack live in [`CLAUDE.md`](../../CLAUDE.md) — its
`## Tech stack` and `## Project layout` sections — kept up to date as the codebase
evolves, rather than duplicated here where an earlier, pre-implementation version of this
same tree drifted badly from reality (found and replaced with this pointer, 2026-08-28,
following the docs-audit epic in `docs-audit-roadmap.md`).

For the *rationale* behind specific design choices, see the relevant ADR: strategy
selection and per-env resolution ([ADR-0009](../adr/0009-generic-perenv-resolver.md)),
CLI framework ([ADR-0003](../adr/0003-cli-framework-cobra-fang.md)), binary distribution
([ADR-0013](../adr/0013-raw-binary-goreleaser-format.md)), forge abstraction
([ADR-0043](../adr/0043-forge-abstraction.md)), native as sole generator
([ADR-0045](../adr/0045-native-sole-generator.md)).

---

## Dependency graph

> **Historical (noted 2026-11-09).** This section is the plan as written at the start of the build.
> Several packages and tools it names are gone (`internal/adapter/exec`, the git-cliff, communique and
> cocogitto generators, `internal/selfupdate`, the `gh`/`glab` CLIs, `testutil.MockRunner`). The
> current architecture is in `.claude/rules/coding.md`; the testing rules in `.claude/rules/testing.md`.

Implementation proceeds bottom-up; vertical slices deliver working functionality at the
end of each phase.

```
Layer D: Documentation foundation
  CLAUDE.md, .claude/rules/, docs/specs/, docs/adr/, docs/tasks/

Layer 0: Repo skeleton
  go.mod, cmd/heraut/main.go, internal/cmd skeleton, GitHub Actions CI, GoReleaser

Layer 1: Core contracts
  internal/port/                  Runner, Generator, Platform interfaces

Layer 2: Infrastructure
  internal/adapter/exec/          shell runner (implements port.Runner)
  internal/testutil/              MockRunner, FakeBin

Layer 3: Config
  internal/config/                structs, loader, path, validator, errors

Layer 4: Versioning foundation
  internal/versioning/tagfmt/     shared tag format (no deps on config)
  internal/versioning/semver/     SemVer resolver + bump
  internal/versioning/calver/     CalVer resolver + parser + format

Layer 5: Per-env resolver
  internal/versioning/perenv/     generic wrapper over semver/calver

Layer 6: App wiring (resolver factory)
  internal/app/resolver.go        NewResolver(cfg, env, force, runner)

Layer 7: Generators
  internal/generators/gitcliff/
  internal/generators/communique/
  internal/generators/cocogitto/

Layer 8: Platforms
  internal/platforms/gitlab/
  internal/platforms/github/

Layer 9: Pipeline
  internal/pipeline/release.go
  internal/pipeline/changelog.go

Layer 10: App wiring (pipeline factory)
  internal/app/pipeline.go        BuildPipeline(), BuildChangelogPipeline()

Layer 11: CLI commands (thin layer)
  internal/cmd/                   cobra commands (package cmd); call app.*

Layer 12: Supporting features
  internal/scaffold/              wizard + YAML generation
  internal/selfupdate/            GitHub Releases API, atomic binary replace

Layer 13: Docs reconciliation, README
```

---

## Testing principles

> **Historical (noted 2026-11-09).** This section is the plan as written at the start of the build.
> Several packages and tools it names are gone (`internal/adapter/exec`, the git-cliff, communique and
> cocogitto generators, `internal/selfupdate`, the `gh`/`glab` CLIs, `testutil.MockRunner`). The
> current architecture is in `.claude/rules/coding.md`; the testing rules in `.claude/rules/testing.md`.

All code is written test-first. The cycle is **red → green → refactor**.

| Layer       | Scope                                                                                | Tooling                              |
|-------------|--------------------------------------------------------------------------------------|--------------------------------------|
| Unit        | Pure functions (version resolution, config parsing, tag format)                      | `go test`                            |
| Contract    | External CLI interactions (`glab`, `gh`, `git-cliff`, `cog`, `communique`)           | `testutil.MockRunner`                |
| Integration | Full pipeline against real git repo + fake binaries in PATH                          | `go test` + `testutil.FakeBin`       |
| Schema      | `.heraut.yml` validation against `schema.json`                                       | JSON Schema + test fixtures          |

Platform drivers (`gitlab/`, `github/`) must have contract tests that verify the exact
CLI arguments passed to `glab` and `gh`. No platform driver ships without its contract
tests.

See [`.claude/rules/testing.md`](../../.claude/rules/testing.md) for the testing
discipline that applies to every task.

---

## Tasks

### Progress at a glance

| Phase | Title | Status |
|---|---|---|
| D | Documentation Foundation | Done |
| 0 | Repo Bootstrap | Done |
| 1 | Core Contracts and Config | Done |
| 2 | First complete vertical: SemVer + gitcliff + GitHub | Done |
| 3 | Strategy Expansion | Done |
| 4 | Remaining Generators and GitLab Platform | Done |
| 5 | Complete Pipeline Surface | Done |
| 6 | Supporting Features | Done |
| 7 | Doc Reconciliation + Public README | Done |
| 8 | Stable Release Preparation | Done |
| 9 | TUI Polish | Done |
| 10 | Beta Polish | Done — one item open, see "Open items" below |
| 11 | Post-Beta Improvements | Done |
| 12 | Build-ID flow hardening | Done |
| 13 | Per-environment correctness | Done |
| 14 | Multi-platform release correctness | Done |
| 15 | Ticket linking | Done |
| 16 | Multi-instance same-platform releases | Done |
| 17 | Full-project review remediation | Done |
| 18 | `heraut init` config round-trip | Done |
| 19 | Branch-based environment auto-detection | Done |
| 20 | Pipeline UX and error messages | Done |
| 21 | Configurable changelog remote (Azure DevOps and beyond) | Done |
| 22 | Conventional-commit tooling | Done |
| 23 | Native (built-in) content generator | Done — see `native-generator-roadmap.md` |
| 24 | Forge abstraction + unified `forges:` config | Done — see `forge-abstraction-roadmap.md` |
| 25 | Release config simplification | Done — see `release-config-roadmap.md` |
| 26 | Publish-target driver-support awareness | Done |
| 27 | Documentation vs. code audit reconciliation | Done — see `docs-audit-roadmap.md` |
| 28 | Commit tooling enhancements | Done |
| 29 | Rotating changelog file naming | Done — see `changelog-rotation-roadmap.md` |
| 30 | Changelog/release-notes title & subtitle blocks | Done |
| 31 | Uniform empty/whitespace block-override handling | Done |
| 32 | Default footer credits heraut (version + timestamp) | Done |
| 33 | `tagfmt` token API cleanup | Done |
| 34 | Scoped-changelog `--regenerate` leaks out-of-scope history into the oldest section | Done |
| 35 | `heraut init` can emit an invalid rotation/per-env combination | Done |
| 36 | GPG-signed commits/tags hang: subprocess stdin was never wired to the terminal | Done |
| 37 | Skip version bump for no-op-only releases | Done — see ADR-0052 |
| 38 | Track every PR for a first-time contributor, not just the first | Done |
| 39 | Rename `--version`/`--build` override flags to disambiguate from root's `--version` | Done |
| 40 | Give `heraut init` its own `--overwrite` flag instead of overloading root's `--force` | Done |
| 41 | `heraut version sprint bump` respects `--dry-run` | Done |
| 42 | Scope `--dry-run`/`--env`/`--force`/`--offline` to the commands that use them, off root | Done |
| 43 | Release lifecycle hooks | Done — see `release-hooks-roadmap.md` |
| 44 | Windows hook execution | Done |
| 45 | `{{ .Env }}` hook template variable | Done |
| 46 | Configurable commit-message rules (`commits.rules`) | Done |
| 47 | Per-token footer/trailer rendering customization (`rendering.trailers`) | Done |
| 48 | Built-in default `Co-Authored-By` trailer rendering | Done |
| 49 | Namespaced template blocks (`release.*` / `commit.*`) | Done |
| 50 | Move `rendering.trailers` to `rendering.templates.commit.trailers` | Done |
| 51 | Hook-declared file staging | Done — see `hook-file-staging-roadmap.md` |
| 52 | Selective hook skipping (`--skip-hook`, `HERAUT_SKIP_HOOKS`) | Done |
| 53 | Stay at v0 — hold major bumps at v0 (`stay_at_v0`, `--allow-major`) | Done |
| 54 | Phase 53 follow-ups — hygiene, test breadth, docs polish, `version next` in manual mode | Done |
| 55 | Phase 54 follow-ups — promote.go error handling, cmd naming, message polish | Done |
| 56 | Sign the raw binaries with a packslip manifest | Done — exercised by the v0.70.0 release, see T320 |
| 57 | SBOM generation; shell completions investigated | Done — completions not shipped (ADR-0013 + notarization gap), see T321/T322 |
| 58 | Homebrew cask: tar.gz archive for completions/man pages | Done — see T323 |
| 59 | SemVer v2 compliance and pre-release lifecycle | Done — see `semver-v2-roadmap.md` |
| 60 | End-to-end tests: hermetic binary lane + opt-in forge sandboxes | Done — T345 (a-d), T357, T358, T359, T360 |
| 61 | GitLab publish driver follow-ups from T335 | Done — T346, T347, T364–T368 (ADR-0069) |
| 62 | Version branches: version from the branch name | Done — T348 |
| 63 | CalVer history-aware changelog bounds | Done — T356 |
| 64 | Version branch follow-ups from the T348 review | Done — T369 |
| 65 | Lane B: ride out transient GitHub push rejections | Done — T370 |
| 66 | heraut notes: release notes for a tag, for any consumer | Done — T371 |
| 67 | Refs that look like options reach git unguarded | Done — T372 |
| 68 | `heraut notes` e2e coverage of range bounds and per-env | Done — T373 |
| 69 | Agent-friendly CLI: JSON output and a bundled skill | Done — T374–T379 |
| 70 | Forge and publish hardening | Done — T380–T382 and T398, see `hardening-roadmap.md` |
| 71 | Versioning correctness | Done — T383–T386 and T399, see `hardening-roadmap.md` |
| 72 | Pipeline, changelog write and recovery docs | Done — T387–T390 and T400, see `hardening-roadmap.md` |
| 73 | Structural debt | Done — T391–T397 and T401, see `hardening-roadmap.md` |
| 74 | Small corrections from the rule review | Done — T402–T405, see `hardening-2-roadmap.md` |
| 75 | Behavior changes with a decision record | Done — T406–T409, see `hardening-2-roadmap.md` |
| 76 | Brief follow-ups: origin lookup, CI env names, platform wizard | Done — T410–T412, see `hardening-3-roadmap.md` |
| 77 | Built-binary (e2e) scenarios for the changed behavior | Complete — T413–T418 done (T418 run on both sandboxes, passing), see `hardening-4-roadmap.md` |
| 78 | Security follow-ups from the 2026-10-22 re-scan | Complete — T419–T420, see `hardening-5-roadmap.md` |
| 79 | Remaining security findings (NEW-003, NEW-004) | Complete — T421–T422, see `hardening-6-roadmap.md` |
| 80 | GitHub publishing without `gh` (ADR-0077) | Done — T423–T430, T432 and T433, see `github-client-roadmap.md` |
| 81 | GitLab asset read from the descriptor (NEW-002 for GitLab) | Done |
| 82 | Last open security findings (NEW-005 residual, SEC-002) | Done |
| 83 | Code review follow-ups (2026-10-28 review of Phases 80–82) | Done |
| 84 | Azure DevOps enrichment fixes | Done |
| 85 | Confirm major bumps (`versioning.bump.confirm_major`, ADR-0078) | Done |
| 86 | Push options for the release pushes (`git.push_options`, ADR-0079) | Done |
| 87 | Skip only the release commit's workflow on GitHub (docs) | Done |
| 88 | One enrichment forge for every target: check and docs | Done |
| 89 | User documentation (front doors, guides, generated reference) | Done — T453–T480, T486, see `user-docs-roadmap.md` |
| 90 | CI checkout pitfalls and `init --defaults` (shallow clone, detached HEAD) | Done |
| 91 | Follow-ups from the generated reference (GitHub token for PR data, `check runtime` help) | Done |
| 92 | Follow-ups from the guides (GitHub release commit, error punctuation, warning marks) | Done |
| 93 | One person, one New Contributors entry (`.mailmap`, one entry per handle) | Done |
| 94–101 | v1.0 readiness: every finding of the 2026-11-07 pre-v1 review, then the cut | Done — T492–T556, cut as v1.0.1 on 2026-11-09, see `v1-readiness-roadmap.md` |
| 102 | Commit rules that know about breaking changes (`is_breaking` filter, `refuse`, named tickets, `except_*` filters) | Done — T557–T559 |
| 103 | Agent skill review: docs for people, hook rule, flag drift test | Done — T560 |
| 104 | hk 2 follow-ups (published Pkl builtin) | Done — T561 |
| 105 | GitLab client v3 (`client-go` v1 → v3) | Done — T562 |
| 106 | Dependency refresh (Go modules, pinned GitHub Actions) | Done — T563, T564 |
| 107 | Grouped commands in `heraut --help` | Done — T565 |
| 108 | SemVer property tests (fuzzing) | Done — T566 |
| 109 | The subjects `git revert` writes (`Revert "…"`, `Reapply "…"`) | Done — T567, T568 |
| 110 | One atomic push of the release commit and its tag | Done — T569 |

### Open items

The last unchecked item of this file was the
last sub-checkbox of Phase 10's closing checkpoint, `v1.0.0 cut …`. It was ticked on 2026-11-09 (T555):

#### ✦ `[x]` CHECKPOINT K — Beta polish complete, ready for v1.0.0

- [x] Release workflow attestation steps pass (T43 — `attestations: write` added)
- [x] `heraut self-update` hint does not fire immediately after a successful update (T44)
- [x] `heraut init` with empty changelog output defaults to `CHANGELOG.md` (T45)
- [x] `heraut check runtime` shows errors only for tools the active config requires (T46)
- [x] `heraut check runtime` fails fast on invalid/expired platform credentials (T47)
- [x] `versioning.tag_prefix` replaces `versioning.prefix` throughout (T48)
- [x] `go test ./...` passes; 675 tests across 23 packages
- [x] Docker build splits into parallel native-runner matrix; wall-clock ≤ 20 min (T49)
- [x] v1.0.0 cut by running `heraut release` on the heraut repo itself — cut as v1.0.1, because GitHub
  refuses the `v1.0.0` tag on this repository (T555)

All Phase 10 tasks (T43–T49) shipped. `heraut check runtime` now displays a clean
two-section TUI (Git / Platforms) with config-aware required vs optional
tool checks and full API auth verification for configured platforms. The release workflow
uses native-runner parallel Docker builds and proper attestation. The cut itself came last (T555): heraut
released itself as v1.0.1, its first 1.x release.

---

### Phase 32 — Default footer credits heraut (version + timestamp)

#### ✦ `[x]` T252: make the heraut-credit footer text the built-in default

The native generator's `footer` block shipped empty by default (`internal/generators/native/blocks.tmpl`)
— crediting heraut in the changelog/release notes required an explicit `rendering.templates.footer`
override, as this project's own `.config/heraut.yml` briefly did. Per user decision, the credit line
becomes the **built-in default** for every project instead: `_Generated by [heraut](url) version at
HH:MM on YYYY-MM-DD._`, reachable via `.Heraut.URL` / `.Heraut.Version` / `.Heraut.GeneratedAt` (root is
`Release`, same as every other non-title/subtitle block). This is a deliberate breaking change to
default output, surfaced and confirmed with the user before implementation: `.Heraut.GeneratedAt` is
wall-clock, so the footer's timestamp — and therefore the rendered file — changes on every
`heraut changelog`/`heraut release` run even absent new commits, trading default-output determinism for
out-of-the-box heraut credit. TDD: added `TestGenerate_DefaultFooterCreditsHeraut` (failing on empty
`blocks.tmpl` footer, passing once the define was filled in) exercising the full `Generator.Generate`
path with an injected clock. Fallout: 9 golden-equality tests in `render_internal_test.go` broke because
they fed a zero-value `tplHeraut{}` into the root template, which the now-non-empty footer rendered
literally (`_Generated by [heraut]()  at 00:00 on 0001-01-01._`) — fixed by introducing a shared
`fixtureHeraut` fixture (realistic version/URL/date) for those 9 call sites only, regenerating goldens
via `UPDATE_GOLDEN=1`, and reviewing every diff (each added exactly the expected footer line, nothing
else changed). Non-golden tests at those same call sites (`TicketBlockOverride`, `TypesHeadingLevel`)
were left on `tplHeraut{}` since they assert via `Contains`/`NotContains` and don't compare full output.
Docs updated: `docs/guides/template-customization.md` (block table's footer default, the
`.Heraut.GeneratedAt` determinism note — now describes what the default *does* render rather than
claiming built-ins never render it, plus a pointer to `footer: ""` for anyone who wants deterministic
output back — and the worked example, repurposed from "add heraut credit" to "drop the timestamp for
determinism" since credit is no longer opt-in). This project's own `.config/heraut.yml` override
(added transiently while iterating on the exact wording) was reverted — redundant now that it matches
the default. **Superseded same-session by T253 below** — placing `footer` on the per-release root was
itself the wrong scope; see T253.

#### ✦ `[x]` T253: split `footer` into a document-level block + `release_footer` (ADR-0049)

T252's placement was wrong: `footer` lived on the per-release root (`changelog`/`release_notes`),
so it rendered once per rendered *release*, not once per *document*. Invisible for release notes
(always exactly one release per render) but not for `changelog` — `buildAllSections` renders one
section per tag and the incremental splice path preserves every historical section's previously
rendered text verbatim, so a `CHANGELOG.md` accumulated over N releases would carry the credit line
repeated after **every** section instead of once at the bottom. Caught by inspection before any
tagged release shipped it — structurally the same problem [ADR-0048](../adr/0048-changelog-title-subtitle-blocks.md)
solved for `title`/`subtitle`, which cannot live on the per-release root either. Fix, full design
and rationale in [ADR-0049](../adr/0049-changelog-release-notes-footer-block.md): renamed the old
per-release block `footer` → `release_footer` (unchanged otherwise — `Release`-rooted, empty
default); added a new document-level `footer` (bare `tplHeraut` context, same as `title`/`subtitle`,
credit-line default) that fires exactly once, via a new `renderPostamble` helper
(`internal/generators/native/render.go`) mirroring `renderPreamble` — `buildAllSections` and
`renderReleaseNotes` each call it once and append the result. No change needed in `spliceSection`:
content trailing the last anchor is already preserved verbatim by the existing splice algorithm, so
a document footer appended once at bootstrap/`--regenerate` survives every subsequent incremental
splice untouched, exactly like the preamble — confirmed with a real end-to-end run against this
repo's full git history (dozens of releases via `--regenerate`): the footer appears exactly once, at
the true end of the file. TDD: five new/renamed tests in `generator_internal_test.go`
(`TestGenerate_ReleaseFooterOverride` renamed from the old `HerautMetaInFooter`,
`TestGenerate_DefaultDocumentFooterCreditsHeraut`, `TestGenerate_DocumentFooterContextIsHerautOnly`,
and the two regression tests that directly reproduce the bug —
`TestGenerateChangelog_DocumentFooterOnceAcrossMultipleSections` and
`TestGenerator_GenerateChangelog_IncrementalPreservesDocumentFooter`, both red against T252's code,
green after the fix) plus four new `renderPostamble` unit tests in `render_internal_test.go` mirroring
the existing `renderPreamble` suite. `config/validator.go`'s `validTemplateBlocks` and `schema.json`
gained `release_footer`; the 5 changelog golden files lost their (now-incorrect) per-section footer
line — the 4 release-notes goldens were byte-identical, confirming release notes' footer placement
was never actually wrong (release notes only ever renders one section anyway). Docs updated:
`template-customization.md` (block table, the `footer`-vs-`release_footer` distinction, the "fire
once" paragraph, the `.Heraut` reachability note, the Gotchas section, the "All four layers"
worked example — which had been using `.CompareURL` under `footer`, now moved to `release_footer`
where that field is actually reachable), `docs/specs/05-generators-and-platforms.md`'s overridable-
blocks paragraph, `docs/heraut.sample.yml`'s templates comment block and worked example. ADR count
references (`CLAUDE.md`, this roadmap) bumped 47 → 49.

#### ✦ `[x]` T254: preamble/postamble always render fresh, no `--regenerate` needed (ADR-0050)

T253 documented the (then-correct) behavior that `title`/`subtitle`/`footer` froze at whatever was
on disk after bootstrap, refreshed only by `--regenerate-changelog`/`--regenerate` — inherited from
ADR-0038's "preamble preserved verbatim" line. User pointed out the asymmetry directly: release
notes already refresh all three every single run (no incremental concept there to freeze anything),
so the changelog should behave the same way — no `--regenerate` requirement, ever. Full design and
rationale in [ADR-0050](../adr/0050-changelog-preamble-postamble-always-fresh.md), which supersedes
that ADR-0038 line and ADR-0049's frozen-until-regenerate framing. Mechanism: `generateIncremental`
now calls `renderPreamble`/`renderPostamble` unconditionally (previously only the bootstrap/
regenerate path, `buildAllSections`, did) and passes the fresh values into `spliceSection`, which no
longer reuses whatever `parseChangelog` found on disk for either. The preamble needed no new
bookkeeping — `parseChangelog` already knows its boundary for free (everything before the first
section anchor). The postamble did: nothing bounded where the true last section's body ended and a
trailing footer began, so a document footer would either get silently re-glued onto whatever tag is
currently oldest (if left alone) or duplicated (if simply appended fresh every time). Added a second
structural, non-overridable marker, `<!-- heraut-footer -->` (`internal/generators/native/
changelogfile.go`), placed immediately before the rendered postamble — same pattern the section
anchors already use — so `parseChangelog` strips the whole footer region before finding section
boundaries. `--regenerate`/`--regenerate-changelog` keeps its existing meaning exactly: it still
controls whether historical *sections* get re-enriched (the actually expensive part, up to one API
call per commit on GitLab REST); that flag no longer has anything to do with preamble/postamble
freshness. Considered (and rejected, per explicit user decision — this asymmetry was the actual
complaint) mutualizing further by giving every section an explicit start+end marker pair instead of
inferring boundaries from adjacent anchors: rejected as a breaking change to the already-shipped
`<!-- heraut-release: vX -->` format for zero practical benefit — every boundary except the trailing
one already has an anchor to lean on for free. TDD: `TestParseChangelog_StripsFooterRegion`,
`TestSpliceSection_RefreshesPreambleAndPostamble`, `TestSpliceSection_NoPostambleOmitsAnchor` (new,
`changelogfile_internal_test.go`); `TestGenerator_GenerateChangelog_IncrementalPreservesExisting-
Title`/`..._IncrementalPreservesDocumentFooter` renamed and inverted to `..._IncrementalRefreshes-
Title`/`..._IncrementalRefreshesDocumentFooter`, now asserting the opposite of what T252/T253
asserted — a deliberate behavior change, not a bug fix to those tests. Verified with a live
incremental run against this repo's own scratch config. Docs: `template-customization.md` (the
`.Heraut.GeneratedAt` paragraph, a Gotchas bullet, the intro citation list), `docs/specs/
05-generators-and-platforms.md`'s Incremental/Full-regeneration paragraphs (previously claimed
regeneration was "the one case where free-form preamble doesn't mean yours to keep" — now neither
mode preserves it). ADR count bumped 49 → 50.

#### ✦ `[x]` T255: automatic visual separator before `footer` (ADR-0051)

User asked for a clean visual break: an empty line, then a horizontal rule, then the footer
content. Previously `footer` rendered immediately under the last commit bullet with no spacing.
Design in [ADR-0051](../adr/0051-footer-visual-separator.md): made the separator (`"\n\n---\n"`,
`footerSeparator` in `changelogfile.go`) structural — applied by a new shared `appendFooter` helper
whenever `footer` is non-empty, whether default or a user override, same category as the anchors
rather than something baked into the block's own template text (which would have been silently
swallowed by `renderPostamble`'s `TrimSpace`, the same trim `renderPreamble` applies to
`title`/`subtitle` for consistent, override-formatting-independent presentation).
`renderPostamble`'s return contract simplified to just the trimmed block text (previously wrapped
in its own leading/trailing newline) — every caller now owns its own presentation:
`buildAllSections`/`spliceSection` via `appendFooter` (anchor + separator + text), and
`renderReleaseNotes` inline (separator + text, no anchor needed since release notes has no
persisted file to re-parse). TDD: updated the three `TestRenderPostamble_*` tests pinning the old
wrapped-string contract to the new trimmed one; regenerated the 4 release-notes goldens (each
gained exactly the blank line + `---` before its footer line — the changelog goldens were already
footer-free since ADR-0049 moved footer out of the per-section render they test, so unaffected).
Verified with a live scratch run showing the exact intended shape (last commit line → blank line →
`---` → footer text). Docs: `template-customization.md` (new paragraph on the automatic separator,
the intro ADR citation list tightened while adding 0051). ADR count bumped 50 → 51.

---

### Phase 33 — `tagfmt` token API cleanup

#### ✦ `[x]` T256: replace positional token args with a `Tokens` struct

`internal/versioning/tagfmt.Render`, `DeriveTagPattern`, and `GlobPattern` each took `env`,
`version`, and/or `build` as separate positional string params. Replaced with a single
`Tokens{Version, Env, Build string}` struct argument across all three functions and their 10 call
sites (`internal/app/{current,resolver,pipeline}.go`, `internal/versioning/perenv/{promote,auto}.go`).
`ParseVersion` and `DeriveHeadingVersionPattern` take no token values (only `template`, or
`template`+`tag`) and were left untouched. Pure signature refactor — every substitution/output
behavior is unchanged; only the four `TestRender*`/`TestDeriveTagPattern`/`TestGlobPattern*` call
shapes in `tagfmt_test.go` changed to match. TDD: updated the test file to the new signature first
(compile failure = red), then added `Tokens` and re-shaped the three functions (green), then fixed
up the 10 call sites one package at a time until `go build ./...` and `go test ./...` were clean
again. `hk check` (golangci-lint, gofmt, typos) passes with 0 issues. Surfaced during monorepo-
support design exploration (docs/superpowers/specs — no design doc committed yet, still in-chat
brainstorming) as standalone prep work: a clean seam for a future `{package}` token, landed on
`main` independently of (and before) the still-unfinished monorepo design, which will continue in
its own dedicated worktree.

---

### Phase 34 — Scoped-changelog `--regenerate` leaks out-of-scope history into the oldest section

#### ✦ `[x]` T257: bound the oldest scoped release's commit range against its true previous tag

Surfaced by a user question during the footer work (Phase 32): does a rotated `changelog.output`
(e.g. `CHANGELOG_{YYYY}.md`) fetch/enrich only the current bucket's commits, or everything? Answer
for the common path: correctly scoped — `buildAllSections`'s historical loop bounds every section
by `prev..tag` using the *next-older tag in the scoped list*. But that broke down for exactly one
case, confirmed by direct reproduction before writing any fix: the **oldest** tag within a scope,
re-rendered via `--regenerate` when that scope already has 2+ releases. `prev := ""; if i+1 <
len(tags) { prev = tags[i+1] }` leaves `prev = ""` for the last item in the *scoped* list — which
`commitRange` turns into "walk from the very beginning of history," silently absorbing (and
re-enriching) every prior-scope commit into the wrong section. Verified this is generic, not
rotation-specific: reproduced identically against `internal/generators/native` directly using
per-environment `TagGlob` scoping (`prod/v*`) with an unrelated `staging/v1.0.0` tag preceding it —
same root cause, same file, unrelated to Phase 29's rotation code entirely. This is the same class
of gap T247 already fixed for the *newest* section (`PreviousTagOverride`/`newSectionBound`); it
was never extended to the historical loop, because until this investigation nobody had exercised
`--regenerate` against a scope with more than one prior release in it.

Fix: when the historical loop reaches the last item in an *active* scope (`TagGlob != "" ||
TagPattern != ""` — a plain unscoped changelog's list is already the full unfiltered history, so
`prev = ""` there is already correct and the branch is skipped, no extra git call), resolve the
true previous tag via `previousTag(runner, t, "")` — no `--match`, so it walks `git describe`
topology across *any* tag name — the exact same primitive `scopedPreviousTag` already uses for the
identical "regardless of scope" reason. Deliberately left `newSectionBound`/`PreviousTagOverride`/
`latestMatchingTag` (the already-correct rotation-specific mechanism) untouched — only the
historical loop needed the gap closed, and generalizing further wasn't necessary to fix the
confirmed bug. TDD:
`TestGenerateChangelog_RegenerateOldestScopedTagExcludesOutOfScopeHistory` (new, MockRunner-based,
`internal/generators/native/generator_internal_test.go`) reproduces the per-env case end-to-end and
pins the exact `git describe --tags --abbrev=0 <tag>^` call; red against the unfixed code (the
mocked response for that call gets consumed by the wrong git subcommand instead, producing a
parse error — confirming the call genuinely wasn't being made). `TestGenerator_GenerateChangelog_-
TagGlob` needed one extra queued response (a "no earlier tag" no-op) since it now always exercises
this path when scoped. Verified against both real scenarios with actual git repos (temporary,
deleted after): the original CalVer-rotation reproduction (`2025.12.0` → `2026.01.0` → `2026.02.0`,
regenerate the 2026 bucket) and the per-env reproduction — both confirmed fixed, no docs/ADR needed
(a correctness fix extending T247's already-established design intent, not a new decision).

---

### Phase 35 — `heraut init` can emit an invalid rotation/per-env combination

#### ✦ `[x]` T258: live-validate `changelog.output` against strategy/format in the wizard

User-reported: `heraut init` let them pick `calver-per-env` and then type
`CHANGELOG_{YYYY}.md` for the changelog output with no feedback, producing a `.heraut.yml` that
failed on the very next command — `changelog.output: rotation tokens ... are not supported with
calver-per-env yet`, exactly [T246](changelog-rotation-roadmap.md)'s deliberate, correct rejection
(rotation + per-env genuinely isn't implemented, this was never a validator bug). The bug was the
wizard: `internal/scaffold/wizard.go`'s "Changelog output file" field was a bare `huh.NewInput()`
with no `.Validate(...)` at all — unlike the neighboring "Custom CalVer format" field, which already
had one (`ValidateCalVerFormat`) — so any `{TOKEN}`/strategy mismatch (not just the per-env case)
sailed straight through to a file the user couldn't use. Fix: exported
`config.ValidateChangelogRotationForWizard(strategy, calverFormat, output string) error`
(`internal/config/changelog_rotation.go`), a thin wrapper around the exact same
`validateChangelogRotation` logic `config.Validate` already runs at load time — single source of
truth rather than a hand-rolled duplicate subset, so it catches every rule that function knows about
(invalid token names, tokens outside the format, wrong order, per-env) not just the one case
reported. Wired it into the wizard's field via `.Validate(...)`, reading `a.Strategy` (already set
by the earlier group in the same sequential form) and reconstructing the in-progress CalVer format
from `formatChoice`/`customFormat` (the form's own locals — `a.Format` itself isn't finalized until
after the whole form returns, so the closure can't read it directly). TDD: added
`TestValidateChangelogRotationForWizard` (`internal/config/validator_test.go`, 6 cases including the
exact reported repro) — failed to compile against the not-yet-existing function, green once added.
Wizard wiring itself isn't separately unit-tested — same as `ValidateCalVerFormat`'s existing
wiring, huh forms aren't practical to drive in a unit test — verified by code inspection plus
`go build`/`go vet`. No ADR: this closes a UX gap in `heraut init`, it doesn't change what's
actually supported (per-env + rotation still isn't, same as before).

#### ✦ `[x]` T259: live-validate the rest of the per-env wizard fields the same way

Follow-up audit after T258, prompted by the user asking directly whether *every* wizard field was
now correctly validated — it wasn't. Went through every `huh.New*()` field in `wizard.go` against
`internal/config/validator.go`'s actual rules and found three more instances of the same class of
bug (wizard accepts what `config.Validate` rejects later) plus one worse case (silent data loss, no
error at any stage):

1. **"Common tag format (per-env)"** (`a.TagFormat`) and **"Tag format override"** (per-env
   `env.TagFormat`) — neither validated `validatePerEnv`'s `{version}`-token requirement live.
   Fixed by extracting the shared boolean check (`tagFormatMissingVersion`) out of
   `validatePerEnv`'s two existing inline call sites and exposing it as
   `config.ValidateTagFormatForWizard(s string) error` — same pattern as T258's
   `ValidateChangelogRotationForWizard`, single source of truth, both wizard fields wired to it.
2. **"Source environment (promote mode)"** (`env.Source`) — free text, no validation, but
   `validatePerEnv` requires it to name an existing environment and not itself. New
   `validateEnvSource(existing []EnvAnswer, currentName, source string) error` in
   `internal/scaffold/wizard.go`, scoped to what the wizard's sequential one-at-a-time loop can
   actually know: checks only against environments defined *earlier* in this run (a source naming
   one added later isn't live-checkable without over-constraining valid definition order); empty
   stays valid — `validatePerEnv` accepts it as "auto-detect the sole auto environment," a
   cross-environment count this per-field check deliberately doesn't attempt to replicate (would
   need to see the *whole* environment set to avoid false positives, not just what's typed so far).
3. **"Environment name"** (`env.Name`) — a genuinely different, worse bug: `generate.go` assigns
   `cfg.Environments[e.Name] = ...`, a plain map write, so two environments sharing a name (or two
   left blank) silently overwrite each other with **no error anywhere** — not even
   `config.Validate`, since by validation time the duplicate is already gone. New
   `validateEnvName(existing []EnvAnswer, name string) error` rejects both empty and
   already-used names.

Deliberately **not** touched: `api_mode: graphql` + a manually-typed `CI_JOB_TOKEN` bypassing
`hideAPIMode`'s Select-level guard — confirmed this is a different class of gap entirely
(`config.Validate` doesn't check this combination at all, by design — `T157`, a documented
resolution-time-only concern — so it fails identically whether the config was hand-written or
wizard-generated; fixing it isn't a wizard-vs-validator mismatch to close). TDD: `TestValidateTag-
FormatForWizard` (`internal/config/validator_test.go`), `TestValidateEnvName`/`TestValidateEnv-
Source` (`internal/scaffold/wizard_internal_test.go`) — all red (undefined function) before the
implementations existed, green after. Existing `TestValidate_rotationOutput_*`/tag_format tests
confirm the `validatePerEnv` refactor changed no behavior. Wizard field wiring itself not
separately unit-tested, same reasoning as T258. No ADR — UX-gap closure, no behavior change to what
`config.Validate` actually accepts.

---

### Phase 36 — GPG-signed commits/tags hang: subprocess stdin was never wired to the terminal

#### ✦ `[x]` T260: run `git commit`/a signed tag through an interactive runner

User-reported: `heraut changelog`'s commit step failed with `gpg: signing failed: Timeout` in a
fresh shell (gpg-agent had nothing cached yet). Traced to `github.com/adaouat/forge`'s
`exec.CmdRunner.RunDir` (the concrete implementation behind `port.Runner`): it always built the
child command with `cmd.Stdout`/`cmd.Stderr` pointed at capture buffers and never set `cmd.Stdin`
at all — Go's `os/exec` reads that as "connect to `/dev/null`." Every subprocess heraut spawns,
`git commit` included, had no path back to the terminal. `commit.gpgsign=true` makes `git commit`
invoke GPG, which launches `pinentry-curses` to prompt for the passphrase — the log showed it
correctly finding the terminal (`PINENTRY_LAUNCHED ... /dev/ttys008`) but then timing out, since
nothing could reach it. Drafted feedback for the forge maintainer proposing an opt-in interactive
mode; **v0.19.0 shipped it** as `CmdRunner.Interactive bool` — when true, connects stdin/stdout/
stderr directly to the terminal instead of capturing (return values become empty strings in that
mode). Upgraded `github.com/adaouat/forge` v0.18.0 → v0.19.0 (`go get` + `go mod tidy`).

Wiring it into heraut needed care: `Interactive` is a whole-`CmdRunner` setting, and heraut's
existing write runner is reused for *every* git call in a pipeline run (`git add`, `git diff
--cached`, `git push`, tag creation, …) — most of which depend on captured stdout to work at all.
Flipping `Interactive` on the runner used for those would break them, not fix commit signing. So:
`gitHelper` (`internal/pipeline/git.go`) gained a second, optional `interactiveRunner` field and a
`runInteractive` helper that falls back to the regular runner when it's unset — meaning every
pre-existing `gitHelper{runner: mr}` test construction (and any caller that hasn't opted in)
behaves exactly as before, zero test churn. Only `commitChangelog`'s `git commit` call and `tag`'s
`git tag -s` branch (the two calls that can actually invoke GPG) route through it; `git add`,
`git diff --cached`, `git push`, and unsigned/annotated tags stay on the regular runner. Threaded
via a `WithInteractiveRunner` chaining method on both `Pipeline` and `ChangelogPipeline` — the same
pattern as the existing `WithReporter`/`WithLogger`, so `New`/`NewChangelog`'s constructor
signatures (and every test calling them) didn't need to change either. `app.PipelineOpts` gained an
`InteractiveRunner port.Runner` field threaded through `BuildPipeline`/`BuildChangelogPipeline`;
`internal/cmd/release.go` and `internal/cmd/changelog.go` each construct a second
`execadapter.New(dryRun, verbose)` with `.Interactive = true` set, alongside the existing runner
and readRunner.

TDD: `TestCommitChangelog_UsesInteractiveRunnerForCommit`, `TestCommitChangelog_NoInteractiveRunner-
FallsBackToRegular`, `TestTag_Signed_UsesInteractiveRunner`, `TestTag_Unsigned_UsesRegularRunner`
(`internal/pipeline/git_test.go`) — using two separate `MockRunner`s (regular + interactive) and
asserting each call landed on the right one. Verified end-to-end against a real scratch git repo
(`heraut changelog --commit --no-push`, no signing configured): committed correctly, and git's own
commit summary now appears live in heraut's output — visible confirmation the stream is connected
directly rather than captured. No ADR — this fixes a genuine defect (a hang with no workaround
inside heraut) using a capability the dependency now provides, it doesn't introduce a new design
decision.

---

### Phase 37 — Skip version bump for no-op-only releases

#### ✦ `[x]` T261: exclude commit types from bump determination

`versioning.bump` changed from a plain string to an object (`config.BumpConfig{Mode, Overrides}`,
ADR-0052 — a deliberate pre-v1.0 breaking config-shape change, no back-compat shim): `mode`
(`auto`/`manual`, defaulting to `auto`) plus `overrides`, a list of `config.BumpRule{Type, Regex,
Breaking *bool, Bump}` rules reusing the same `type`/`regex` matcher shape as `rendering.excludes`
rather than a standalone mechanism. `DetermineBump(commits []string, overrides []config.BumpRule)`
resolves each commit's level by checking, in order: the first matching user rule (all of its set
conditions — type, regex against the subject, breaking — must hold; unset conditions are
wildcards), then the built-in defaults (breaking → major, `feat` → minor, else patch), then "no
match, not conventional" → contributes nothing. A rule can override the previously-hardcoded
"breaking is always major" too (`{breaking: true, bump: minor}`), fully answering the "can this be
made configurable" follow-up. The release's bump is the highest level any commit contributes;
`versioning.BumpNone` now correctly means "nothing to release."

Also fixed along the way: `BumpVersion`'s switch had no `BumpNone` case and fell to the same
`patch++` branch as `BumpPatch` — a latent bug, since `BumpNone` was previously only reachable via
paths that never call `BumpVersion`. Confirmed out of scope: calver/perenv never call
`DetermineBump` (calver has no "bump amount" concept), so this is inherently SemVer-only;
`semver-per-env`'s "auto" environments get it for free via the shared `BumpAuto`.

`resolveAuto` and `BumpAuto` now return a dedicated error when resolution yields `BumpNone` with
real commits present — distinct from the pre-existing "no commits at all" error — listing each
excluded commit's subject line:
```
no releasable commits since v0.62.0: 3 commit(s) since then are excluded from the version bump
  - chore: bump deps
```
Commit hashes were deliberately left out of the list: including them would require changing the
`git log --format` in two independent places (`semver`'s own call, and `perenv`'s separate fetch
feeding the shared `VersionCalculator.BumpAuto` interface) for a display-only improvement.

TDD: `TestBumpVersion_NoneLeavesVersionUnchanged`; `TestDetermineBump`'s table extended in place
(existing rows kept, `nil` overrides) with 8 new override-behavior rows (type/regex/breaking
matching, first-match-wins ordering, breaking-override, `breaking: false` scoping);
`TestResolve_AllCommitsExcluded_Error` / `TestBumpAuto_AllCommitsExcluded_Error` for the new error;
config-layer: `TestValidate_bumpOverride_*` (missing matcher, type+regex both set, invalid regex,
invalid bump level, breaking-only-matcher valid) plus the two existing bump-mode tests adapted to
the nested shape. `schema.json` (`BumpConfig`/`BumpRule` definitions), `docs/heraut.sample.yml`,
`docs/specs/04-versioning.md` (new "Bump-level overrides" section), `docs/specs/02-configuration.md`,
`README.md`, this repo's own `.config/heraut.yml`, and every `testdata/config/valid/*.yml` fixture
with a top-level `versioning.bump` were updated to the new shape. Full `go test ./...` and
`hk check` (golangci-lint, gofmt, yamlfmt, typos) clean.

---

### Phase 38 — Track every PR for a first-time contributor, not just the first

#### ✦ `[x]` T262: credit every PR a first-time contributor opened, not just their first

`Contributor.PR *PullRequest` (`internal/generators/native/model.go`) became `PRs []PullRequest`.
`collectContributors` (`contributors.go`) no longer `break`s after the first PR-bearing commit for
an email — it scans every commit for that contributor in the release, dedupes by PR `Number` (a
rebase-merged PR can attach the same number to several commits), and appends each distinct PR in
first-seen order; the handle overlay still comes from the *first* PR-bearing commit only, unchanged.
`tplContributor.PR *tplPR` → `PRs []tplPR` (`templatemodel.go`'s `buildContributors` maps the full
slice via the existing `tplPRFrom`, unchanged itself). `blocks.tmpl`'s `contributor` block replaced
its single `{{ if .PR }}` guard with `{{ range $i, $pr := .PRs }}{{ if $i }}, {{ end }}[...]{{ end }}`
— comma-joins multiple refs, and is byte-identical to the old single-PR output when there's only
one (confirmed: `TestRenderReleaseNotes_Contributors_Golden`'s existing golden needed no changes).

TDD: `TestCollectContributors_CollectsEveryDistinctPR` (two distinct PRs on non-adjacent commits)
and `TestCollectContributors_DedupsSamePRAcrossCommits` (same PR number on two commits → one entry)
in `contributors_internal_test.go`, both red against the unfixed `break`-after-first logic; the
three pre-existing `collectContributors` tests updated from `.PR`/`*PullRequest` to `.PRs`/slice
assertions (behavior unchanged, only the field shape). New golden
`testdata/release_notes_multi_pr_contributor.golden` + `TestRenderReleaseNotes_MultiPRContributor_-
Golden` locks in the end-to-end two-PR render: `* @alice made their first contribution in
[#7](…), [#9](…)`. Full `go test ./...` and `hk check` (golangci-lint, gofmt, typos) clean. No ADR
— additive field-shape change to an internal type, no behavior change for the existing single-PR
path, no config/schema surface touched.

---

### Phase 39 — Rename `--version`/`--build` override flags to disambiguate from root's `--version`

#### ✦ `[x]` T263: rename `release`/`changelog`'s `--version`/`--build` flags to `--set-version`/`--set-build-id`

`heraut release`/`heraut changelog` accept a local `--version <value>` (override the resolved
version) and `--build <id>` (append a build ID, requires `--version`). Both share a name with
root's own `--version`/`-v` (print the binary version) — no technical collision (cobra scopes
local flags to their own command), but confusing enough that the README carried a dedicated
"Gotcha" callout. Renamed to `--set-version` and `--set-build-id`, which read unambiguously as
"set an explicit value" and don't shadow the root flag's name at all. `--build` became
`--set-build-id` rather than staying as-is, for symmetry with `--set-version` even though it had
no collision of its own to fix.

TDD: updated the flag-name assertions in `internal/cmd/release_test.go`/`changelog_test.go`
first (`TestRelease_Structural`/`TestNewChangelogCmd`'s flag-lookup loops, plus every
`executeRoot(...)` call and error-string assertion) to red against the old flag names, then
renamed the `StringVar` registrations in `internal/cmd/release.go`/`changelog.go`. Every
user-facing error string mentioning the old flag names was updated in lockstep — duplicated
`--build requires --version` guards in both `internal/cmd/release.go` and `changelog.go`
(pre-existing duplication, left as-is — out of scope for a rename), `internal/app/resolver.go`
(three error strings + doc comments), `internal/versioning/tagfmt/tagfmt.go`'s
`{build}`-without-a-value error, and `internal/versioning/semver/resolver.go`'s manual-bump-mode
error — plus matching test assertions in `resolver_test.go` and `tagfmt_test.go`. Doc-comment-only
references (no behavior, not test-covered) updated across `versioning/static.go`,
`app/changelog_rotation.go`, `semver/rotation.go`, and their test files. No renaming of internal Go
identifiers (`versionOverride`, `buildID`, `ValidateBuildID`) — only the CLI-facing flag strings
and user-visible error text changed.

Docs updated: `docs/specs/02-configuration.md`, `03-commands.md`, `04-versioning.md`,
`06-dx-and-testing.md`, `docs/guides/mobile-ci-tagging.md`, `docs/heraut.sample.yml`,
`schema.json` (`bump.mode` description), `.goreleaser.yml` comment, and this repo's own
`CLAUDE.md`. The README's `--version`/`-v` "Gotcha" callout was deleted outright — the flags no
longer share a name, so there's nothing left to disambiguate. `CHANGELOG.md` (historical) and
`.claude/plans/*.md` (point-in-time design docs) were deliberately left untouched — they're
records of what was true when written, not living documentation. No ADR — this is a pre-v1.0 CLI
flag rename with no config-shape change. The `{build}` tag_format token itself was **not**
renamed to `{build-id}`/`{build_id}` — raised mid-task as a follow-on question, it's a much
larger, separately-scoped change (breaks every existing `.heraut.yml` with `{build}` in
`tag_format`, touches `tagfmt`'s token constant, `schema.json`, the sample config, native's
template rendering, and every fixture under `testdata/config/`) and was not pursued here.

### Phase 40 — Give `heraut init` its own `--overwrite` flag instead of overloading root's `--force`

#### ✦ `[x]` T264: split init's overwrite semantics off root's shared `--force`

Root's persistent `--force` flag already carries two related meanings (bypass promotion
guards E001/E002; downgrade required PR/MR enrichment to optional for the run). `heraut
init` piggybacked on the same flag for a third, unrelated meaning: "overwrite an existing
config file." Same flag, three meanings depending on which command reads it — the same
shape of confusion `--version` had before T263, except here it's one flag silently doing
double duty instead of two same-named flags. Gave `init` its own local `--overwrite` flag
(`internal/cmd/init.go`); root's `--force` keeps its original two (now genuinely related)
meanings, unchanged for `release`/`changelog`/`version next`/`version current`.

Also reworded root's `--force` `--help` description (`internal/cmd/root.go`), which leaned
on internal error codes (`bypass E001/E002 promotion errors`) a first-time reader has no
reason to know, to `override safety checks blocking tag promotion or missing PR/MR
metadata`. The full technical detail (E001/E002, ADR-0007 link, the enrichment-downgrade
behavior) stays in `docs/specs/03-commands.md`'s global-flags table, which is the right
altitude for it; only the live `--help` one-liner needed to drop the jargon.

TDD: renamed `TestInitCmd_DefaultsForceOverwrites` →
`TestInitCmd_DefaultsOverwriteFlagOverwrites` and `TestInitCmd_DefaultsWithExistingNoForceErrors`
→ `TestInitCmd_DefaultsWithExistingNoOverwriteErrors` in `internal/cmd/init_test.go` to red
against `--overwrite` first (unknown flag), then added the `overwrite` bool flag and
threaded it through `init.go` in place of the borrowed `force` read. Root's `--force`
remains technically inherited-but-unread on `init` (same as `--dry-run`/`--env`/`--offline`
already were) — not hidden from `init --help`, since cobra has no clean per-command
suppression of an inherited persistent flag and that's a pre-existing pattern, not new
scope for this task.

Docs updated: `docs/specs/03-commands.md` (global-flags table row, `heraut init`'s own flag
table + example). No config-schema or `.heraut.yml` surface touched — this is a CLI-flag-only
change.

### Phase 41 — `heraut version sprint bump` respects `--dry-run`

#### ✦ `[x]` T265: make `--dry-run` prevent the write in `version sprint bump`

The command increments `versioning.sprint` in `.heraut.yml` and writes it back
immediately; the spec explicitly called out that `--dry-run` "has no effect" for it. That
directly contradicted root's own `--dry-run` contract ("no file writes outside `/tmp`") —
this was the one command in the whole CLI where the global flag was silently a no-op on a
command that writes.

`internal/cmd/version_sprint.go`'s `RunE` now checks `--dry-run` before calling
`config.IncrementSprint` (which both computes and writes in one step): on dry-run it loads
the config directly (`config.Load`), computes `cfg.Versioning.Sprint + 1` itself, and prints
`[dry-run] would bump sprint N -> M in <path>` — matching the `[dry-run] would <action>`
phrasing already used throughout `internal/pipeline/{release,changelog}.go` — without ever
calling the writing function. No changes to `internal/config/sprint.go`: keeping the
peek-without-writing logic in the cmd layer avoided adding a second entry point or a
bool parameter to `IncrementSprint` for a single caller.

TDD: `TestVersionSprintBump_DryRun_DoesNotWrite` added to `internal/cmd/version_test.go`,
red against the unmodified command (asserted `[dry-run]` in output and an unchanged file;
got the real "sprint bumped to 6" success message and a mutated file instead).

Docs updated: `docs/specs/03-commands.md`'s `heraut version sprint bump` section, replacing
the "`--dry-run` has no effect" caveat with a description of the new behavior.

### Phase 42 — Scope `--dry-run`/`--env`/`--force`/`--offline` to the commands that use them, off root

#### ✦ `[x]` T266: move four persistent root flags to local flags on the commands that actually read them

T264 gave `init` its own `--overwrite` so it stopped borrowing root's `--force` for an
unrelated meaning, but left `--force` (unused, inert) still showing on `init --help` —
cobra persistent flags are the *same* `*pflag.Flag` object shared across every
subcommand's merged flag set (`AddFlagSet` copies the pointer, not the value), so hiding
it from one subcommand without hiding it everywhere isn't possible while it stays a root
persistent flag. Root persistent flags fundamentally can't be scoped per-subcommand at
all — every command inherits every one, whether it reads it or not.

Root now declares only `--config` (read by literally every command) and `--verbose`
(deferred — used by 9 of 13 commands, close enough to universal to leave alone for now,
revisit later if it becomes its own source of confusion). `--dry-run`, `--env`, `--force`,
and `--offline` became **local** flags, redeclared with identical name/type/default/help
text on exactly the commands that read them — duplicated declarations, deliberately, since
that's the only way cobra allows a flag to differ by command:

| Command | Local flags added |
|---|---|
| `release` | `--dry-run`, `--env`, `--force`, `--offline` |
| `changelog` | `--dry-run`, `--env`, `--force`, `--offline` |
| `check` (bare) | `--env`, `--offline` |
| `check runtime` | `--env` |
| `commit check` | `--env` |
| `commit tickets` | `--env` |
| `commit create` | `--dry-run` |
| `version next` | `--env`, `--force` |
| `version current` | `--env`, `--force` |
| `version sprint bump` | `--dry-run` (was already reading it via root's persistent flag since T265; now genuinely local) |

`check config`, `commit verify`, and `init` get none of the four — confirmed via
`--help` inspection (`go run ./cmd/heraut init --help` no longer lists `--force` at all,
since there's nothing left to inherit it from). This is a stronger fix than the
point-patch considered earlier (making `init` error on a stray `--force`): the ghost flag
is gone from `--help` entirely, not just handled better once typed.

Since every `RunE` already read these via `cmd.Flags().GetBool/GetString(...)` — which
resolves local and inherited flags identically — no `RunE` body needed to change at all;
this was purely additive `Flags()` registration calls plus removing the four lines from
`root.go`'s `PersistentFlags()`. The entire existing test suite passed unchanged after the
move, which is itself the regression proof: every command that legitimately used one of
these four flags kept behaving identically.

TDD (for the actual new behavior — commands newly *rejecting* these flags):
`TestInitCmd_DoesNotAcceptUnrelatedFlags`, `TestCommitVerify_DoesNotAcceptUnrelatedFlags`,
`TestCheckConfig_DoesNotAcceptUnrelatedFlags`, `TestVersionSprintBump_DoesNotAcceptUnrelatedFlags`
— one representative command per matrix shape (fully-stripped x3, plus sprint bump which
gains `--dry-run` while losing the other three) rather than exhaustive per-command
coverage, since the mechanism being proven (an unregistered flag now hard-errors with
"unknown flag") is identical each time. `TestNewRootCmd` (`root_test.go`) updated to assert
the *absence* of the four flags from `root.PersistentFlags()`, inverting its previous
presence assertion.

Docs: `docs/specs/03-commands.md`'s global-flags table now lists only `--config`,
`--verbose`, `--version`/`-v`, `--help`/`-h`; every per-command section that gained a
flag it didn't document before (`--offline` on `release`/`changelog`/bare `check`; `--env`
on `check runtime`/`commit check`/`commit tickets`) got a row added to its flag table.

Phases 23, 24, 25, 27, 29, and 43 are heavy, multi-phase epics whose task breakdown and live
`[ ] / [x]` status live in a dedicated roadmap file instead of inline here — this file keeps only
a navigable summary for each.

### Phase 23 — Native (built-in) content generator

Per [ADR-0032](../adr/0032-native-content-generator.md) (generator) and
[ADR-0033](../adr/0033-native-config-model.md) (config model): a pure-Go `generator: native`
that becomes heraut's **canonical** changelog / release-notes renderer, **driven by config**
(unified `commits:` + `rendering:` blocks). git-cliff is dropped as the design anchor; its
package removal is deferred (after native enrichment, own ADR). Heavy and multi-phase, so the
task breakdown **and live `[ ] / [x]` status** live in a dedicated roadmap:

→ **[Native Content Generator Roadmap](native-generator-roadmap.md)** — T122+

Summary of the arc (full detail, tests, and files in the dedicated file):

- **Phase 1** — config model + native canonical renderer: T130 `commits`/`rendering` config,
  T131 migrate commit verify/create, T122 commit collection, T123/T124 (landed) reworked
  config-driven by T132/T133, T125 wire native canonical, T126 canonical golden snapshots.
- **Phase 2** — remote enrichment via platform CLIs: T127 GitHub (`gh api`), T128 GitLab
  (`glab api`), T129 Azure DevOps.
- **Phase 2.5** — remove the git-cliff package: deferred, own ADR (after native enrichment).
- **Phase 3** — raw-HTTP clients to drop `gh` / `glab`: deferred behind a future ADR.

---

### Phase 24 — Forge abstraction + unified `forges:` config

A single top-level `forges:` list (a forge = one code-hosting platform heraut talks to) replaces
`changelog.remote` + `release.platforms`, and a new `port.Forge` resolves its identity from **CI env
or git `origin`** (fail loud on ambiguity), builds links, and fetches enrichment metadata. GitLab
gains a native `net/http` enricher (REST default, `JOB-TOKEN`-aware) so `CI_JOB_TOKEN` enriches with
**zero config** — no manual PAT — plus an opt-in GraphQL path (`api_mode: graphql`) for linked
commit-author handles. Consumers reference a forge by name: `commits.enrichment_forge` and
`release.targets[].forge`; `commits.remote_metadata` → `commits.enrichment_policy`. Breaking config
change (pre-v1.0) under new ADR-0043. Heavy and multi-phase, so the task breakdown **and live
`[ ] / [x]` status** live in a dedicated roadmap:

→ **[Forge Abstraction Roadmap](forge-abstraction-roadmap.md)** — T154+

Design: [`docs/superpowers/specs/2026-07-24-forge-abstraction-design.md`](../superpowers/specs/2026-07-24-forge-abstraction-design.md).

Summary of the arc (full detail, tests, and files in the dedicated file):

- **P1** — GitLab-first: `port.Forge` + config (`forges:` / `release.targets:` /
  `commits.enrichment_*`) + resolution + native REST/GraphQL forge + links + migration (T154–T160).
- **P2** — migrate GitHub + Azure onto `port.Forge`, retire the enrich switch (T161, T162).
- **P3** — `release.targets` replaces `release.platforms` as the publishing surface; the
  transport (`gh`/`glab`) deliberately stays unchanged — see ADR-0044 (T163).
- **P4 (last)** — `heraut init` wizard generates the forge config, after the schema is
  battle-tested (T164).

---

### Phase 25 — Release config simplification

`release:` collapses from two independently-optional axes (`notes`, `targets`) into one atomic
intent: block presence (even `release: {}`) means "generate notes and publish them," root and
per-environment alike — no config shape splits the two anymore. `release.notes` stops being an
on/off toggle and becomes a rendering-customization sub-block, default-populated the same way
`changelog: {}` already defaults `Output` to `CHANGELOG.md`. Supersedes T214 (this session): its
`notesConfigured` synthesis gate protected a "notes only, no publish" state that traced to nothing —
`heraut release` generated the notes string and discarded it when there was no publish target,
confirmed by tracing `Run()` end to end; no command ever surfaced it. Per-environment `disable_notes`
is renamed `disable_release` (turns off the whole block for that environment, not half of it) via a
hard removed-key error — pre-v1.0, no deprecation window, matching ADR-0028's precedent. New
ADR-0046. Breaking config change, lands before the v1.0.0 cut. Small, single-pass epic, so the task
breakdown **and live `[ ] / [x]` status** live in a dedicated roadmap:

→ **[Release Config Roadmap](release-config-roadmap.md)** — T216+

Design: [`docs/superpowers/specs/2026-08-26-release-config-simplification-design.md`](../superpowers/specs/2026-08-26-release-config-simplification-design.md).

---

### Phase 27 — Documentation vs. code audit reconciliation

A full audit (four parallel Opus passes over specs, ADRs, `CLAUDE.md`/`.claude/rules/`, and
`schema.json`/`heraut.sample.yml` against current code) found 142 doc/code mismatches, seven of
which are real code bugs the docs happened to expose rather than pure documentation drift (e.g.
`--version` ignoring `tag_prefix`, per-environment `release:` never getting `Notes`
default-populated per ADR-0046, dead `rendering.excludes`). Too large for one task; broken out —
bug fixes kept separate from doc-only reconciliation so they can be prioritized and reviewed
independently:

→ **[Documentation Audit Roadmap](docs-audit-roadmap.md)** — T222+

---

### Phase 29 — Rotating changelog file naming

`changelog.output` (and its per-env override) gains optional CalVer/SemVer tokens (`{YYYY}`,
`{MAJOR}`, …) so a project's changelog can rotate into one file per calendar period or per release
line, with tag-scoping auto-derived from the same tokens — no second field to keep in sync, no
change to native's anchor/bootstrap/splice algorithm. Resolves T243. New ADR-0047. Six tasks
(pure-function token helpers → config validation → app-layer wiring → docs), so the task breakdown
and live `[ ] / [x]` status live in a dedicated roadmap:

→ **[Changelog Rotation Roadmap](changelog-rotation-roadmap.md)** — T244+

Design: [`docs/superpowers/specs/2026-08-28-changelog-rotation-design.md`](../superpowers/specs/2026-08-28-changelog-rotation-design.md).

---

### Phase 43 — Release lifecycle hooks

Six hook points (`post_bump`, `pre_changelog`, `pre_tag`, `post_tag`, `pre_release`,
`post_release`) let a `.heraut.yml` run arbitrary shell commands at points in the release
lifecycle — a version bump in another file, a build/test gate before tagging, `npm publish`
after the tag, a Slack notification after publish. Go `text/template` command strings, executed
via `sh -c` through the existing GPG-pinentry interactive runner mode (T260) so output streams
live. `pre_release`/`post_release` are isolated per publish target — a failing hook skips only
that platform, not the whole release. New ADR-0053. Seven tasks (config schema → execution helper
→ pipeline wiring → per-platform isolation → dry-run → integration test → docs), so the task
breakdown and live `[ ] / [x]` status live in a dedicated roadmap:

→ **[Release Hooks Roadmap](release-hooks-roadmap.md)** — T267+

Design: [`docs/superpowers/specs/2026-09-11-release-hooks-design.md`](../superpowers/specs/2026-09-11-release-hooks-design.md).

---

### Phase 44 — Windows hook execution

Phase 43's `hooks:` feature runs every command via `sh -c` — POSIX-only, a documented gap
in ADR-0053 since heraut ships Windows binaries (ADR-0013). This phase closes that gap by
selecting a Windows shell per `runtime.GOOS`, without adding a second per-OS command syntax
to the config schema: hook command strings stay a single, OS-specific shell string the user
owns, the same portability contract a CI YAML `run:` step already has. Small (three tasks),
so it stays inline here rather than in a dedicated roadmap file.

#### ✦ `[x]` T274: ADR-0054 — Windows hook shell + portability stance

[ADR-0054](../adr/0054-windows-hook-execution.md): Windows invokes `cmd /D /C "<rendered
command>"` — not PowerShell. The deciding factor was exit-code propagation, not
familiarity or feature richness: `cmd /C` re-exits with the invoked command's own exit
code, matching `sh -c`'s behavior exactly, while `powershell -Command` does not (`
$LASTEXITCODE` gets set, but `powershell.exe` itself still exits 0 unless the script
explicitly ends with `exit $LASTEXITCODE`) — a well-documented footgun that would have
silently broken hook failure detection, the one behavior ADR-0053 can't compromise on.
`/D` disables `cmd`'s `AutoRun` registry hook, `cmd.exe`'s analogue of `-NoProfile`/`sh
-c` never sourcing an rc file.

Confirmed as explicit non-goals: no per-OS `hooks:` config keys (hook commands stay one
OS-specific shell string, same portability contract as a CI YAML `run:` step — a user who
wants POSIX syntax on Windows can already get it by writing `bash -c "..."` as their own
hook command, no heraut-side detection needed), and no Windows CI runner in this phase
(`ci.yml`/`release.yml` remain `ubuntu-latest`-only — the Windows branch ships covered by
mocked `MockRunner` unit tests in T275, not real `cmd.exe` execution; a Windows CI leg is
a separate, later decision given its ongoing cost).

#### ✦ `[x]` T275: `internal/pipeline`: OS-parameterized shell selection

Added `hookShellInvocation(goos, cmd string) (name string, args []string)` in
`internal/pipeline/hooks.go` — a pure function implementing ADR-0054's mapping (`sh -c` on
everything but Windows, `cmd /D /C` on Windows). `runHook` now calls it with `runtime.GOOS`
instead of hardcoding `"sh", "-c"`.

New table-driven `TestHookShellInvocation` in `hooks_test.go` covers all three GOOS values
(`linux`, `darwin`, `windows`) directly against the pure function, so the Windows branch is
asserted deterministically without depending on the host OS running `go test` — same
approach as CalVer's injectable `now func()`. Written first as a failing test (`undefined:
hookShellInvocation`) before the implementation, per TDD.

The four other test files named in this task's original scope
(`release_hooks_test.go`, `changelog_hooks_test.go`, `dryrun_hooks_test.go`,
`cmd/changelog_hooks_realrepo_test.go`) needed **no changes** — they already assert
`runHook`/`runHookPoint`'s behavior on the host OS (always POSIX in this repo's CI), and
`hookShellInvocation`'s POSIX branch is byte-identical to the old hardcoded call, so they
kept passing unchanged. Full suite (`go test ./...`) and `hk check` (`golangci_lint`,
`typos`, `go_fmt`) green.

#### ✦ `[x]` T276: Docs — Spec 02 § hooks Execution + ADR-0053 cross-reference

[Spec 02 § `hooks` → Execution](../specs/02-configuration.md#execution) now describes the
per-OS shell selection (`sh -c` / `cmd /D /C`) instead of "POSIX shells only," and states
the portability contract explicitly: a hook command string is one OS-specific shell
string, never dual-authored, same as a CI YAML `run:` step. ADR-0053's "POSIX-only in v1"
Consequences bullet gained a "Resolved by ADR-0054" note (kept, not deleted, as a record
of the v1 scoping decision — mirrors how ADR-0034/ADR-0037 handle a partial supersession).
`docs/adr/README.md` gained a row for ADR-0054 and an updated status annotation on
ADR-0053. `docs/guides/release-pipeline-and-hooks.md`'s one `sh -c`-specific mention
(in the `--dry-run` callout) was reworded to stay accurate on both OSes. `CLAUDE.md`'s ADR
count bumped 53 → 54 in both places it's stated. This closes Phase 44 — Windows hook
execution: all of T274–T276 are done.

---

### Phase 45 — `{{ .Env }}` hook template variable

`hooks:` stayed a flat, top-level block after Phase 43 — per-env overrides were an
explicit non-goal of that pass. This phase closes the gap the same way Phase 44 closed
the Windows one: not with a new config axis, but with a new template variable a single
hook command can branch on. Small (three tasks), so it stays inline here rather than in a
dedicated roadmap file.

#### ✦ `[x]` T277: ADR-0055 — `{{ .Env }}` hook template variable, no per-env config key

[ADR-0055](../adr/0055-env-hook-template-variable.md): add `{{ .Env }}` as a new hook
template variable rather than an `environments.<env>.hooks:` config key. Mirrors
ADR-0054's own framing for the Windows-shell question: `{{ if eq .Platform ... }}` had
already proven the templating engine can express per-axis branching inside one command
string without a second config axis, so `{{ .Env }}` extends that same proof to the
per-environment case. Unlike `Platform` (scoped to `pre_release`/`post_release`, since a
publish target only exists at those two points), `Env` is set at all six hook points —
which environment is active is meaningful for the whole run, not just at publish time.
Confirmed as an explicit non-goal for this phase: `environments.<env>.hooks:` overriding
or merging with root `hooks:` — rejected for now given the unresolved replace-vs-merge
semantics question and no evidence yet that single-string branching is insufficient;
revisit only if that evidence shows up.

#### ✦ `[x]` T278: `internal/pipeline` + `internal/app`: thread `--env` into hook template context

Added `Env string` to `hookVars` (`internal/pipeline/hooks.go`), `pipeline.Config`
(`internal/pipeline/config.go`), and `pipeline.ChangelogConfig`
(`internal/pipeline/changelog.go`). Both pipelines' `hookVars(result)` methods now set
`Env: p.cfg.Env`. `internal/app/pipeline.go`'s `buildReleasePipelineConfig` and
`buildChangelogPipelineConfig` set `pCfg.Env`/`cCfg.Env` from the `env`/`opts.Env`
parameters already in scope there — no new plumbing needed above that layer, since
`--env` already reached both builders for the existing per-env changelog/release-notes
merge logic.

Written test-first (TDD): `TestRenderHookCmd_SubstitutesVars` in `hooks_test.go` extended
to assert `{{ .Env }}` renders alongside the existing vars; new
`TestRun_PostBumpHook_SubstitutesEnv` / `TestChangelogRun_PostBumpHook_SubstitutesEnv`
prove `cfg.Env` reaches a real hook command through each pipeline's `Run()`; new
`TestBuildReleasePipelineConfig_PropagatesEnv` /
`TestBuildChangelogPipelineConfig_PropagatesEnv` /
`TestBuildReleasePipelineConfig_EmptyEnvIsFlatDefault` in `internal/app/hooks_internal_test.go`
prove the app-layer wiring, including the empty-string default when no `--env` is passed.
All five were confirmed failing (`unknown field Env` / `undefined: pCfg.Env`) before the
struct fields and wiring were added. Full suite (`go test ./...`) and build green; no
schema, sample-config, or validator changes needed since this is a template-variable
addition, not a config-schema change (ADR-0055).

#### ✦ `[x]` T279: Docs — Spec 02 § hooks Template variables table + ADR-0055 cross-reference

[Spec 02 § `hooks` → Template variables](../specs/02-configuration.md#template-variables)
gained a `{{ .Env }}` row ("All six points") and the branching-example prose now mentions
`{{ if eq .Env "prod" }}...{{ end }}` alongside the existing `{{ if eq .Platform ... }}`
example, both citing ADR-0053/ADR-0055. `docs/adr/README.md` gained a row for ADR-0055.
`CLAUDE.md`'s ADR count bumped 54 → 55 in both places it's stated. This closes Phase 45 —
`{{ .Env }}` hook template variable: all of T277–T279 are done.

---

### Phase 46 — Configurable commit-message rules (`commits.rules`)

`heraut commit verify`/`check` enforce an allow-list of types (`commits.types`) and,
optionally, scopes (`commits.scopes` + `scopes_restricted`), but have no way to express
project-specific constraints like "no WIP markers" or "commits must reference a ticket."
This phase adds `commits.rules`, a generic list of deny/require/require-ticket matchers,
optionally scoped by type/scope and targetable at the message header, body, or footer.

#### ✦ `[x]` T280: ADR-0056 — `commits.rules`: generic commit-message pattern rules

[ADR-0056](../adr/0056-configurable-commit-message-rules.md): add `commits.rules`, a list
of `CommitRule` objects (`name`, one of `deny`/`require`/`require_ticket`, optional
`target` and `types`/`scopes` scoping, `message`), evaluated by `app.VerifyCommit`
alongside the existing type/scope checks. Mirrors the "matcher → outcome" shape
`versioning.bump[]`'s `BumpRule` already established. `require_ticket` reuses
`commits.tickets` as the source of truth (any configured pattern matches) instead of
asking rule authors to duplicate a ticket regex in `require`; `target` maps onto the
header/body/footer split `conventionalcommit.Parse` already produces, so a ticket
requirement can be scoped to a footer trailer (commitlint-style `Refs: JIRA-123`) rather
than anywhere in free text. Confirmed as explicit non-goals: surfacing rule violations
live in the `heraut commit create` wizard (a `verify`/`check`-time gate is a different
concern), and any change to how `commits.tickets` itself is declared.

#### ✦ `[x]` T281: `internal/config` + `internal/app`: implement `commits.rules`

Implemented in two TDD increments. **Config layer**: `CommitRule`
(`internal/config/commits.go`) and `Commits.Rules []CommitRule`, plus
`validateCommitRules` (`internal/config/validator.go`) — exactly-one-of `deny`/`require`/
`require_ticket` enforcement, regex compilation for `deny`/`require`, `require_ticket:
true` requiring non-empty `commits.tickets`, `message` required for `deny`/`require`,
`target` restricted to `header`/`body`/`footer`/`message`, and duplicate-name detection
(mirroring the existing `commits.types`/`commits.scopes` checks). **App layer**:
`app.VerifyCommit` (`internal/app/commit.go`) gained `verifyRules` / `ruleAppliesTo` /
`evaluateRule` / `ruleTarget` — every matching rule (types/scopes-filtered) is evaluated
and all violations are collected into one error rather than returning on the first;
`ruleTarget` extracts header (raw first line) / body / footer (each
`conventionalcommit.Footer` rendered as `Token: Value`, joined) / message text.

**Deviation from ADR-0056's "compile once, not per commit" note**: implemented as a fresh
`regexp.Compile` per `VerifyCommit` call instead of a precompiled cache. At the rule counts
and commit-range sizes this targets, compile cost is negligible (low-microsecond compiles
× realistic rule/commit counts, still well under a second) — a cache would need mutable
derived state on the shared `*config.Config` pointer, or a new parameter threaded through
every `internal/cmd/commit.go` call site, either of which is real complexity for a win that
doesn't show up at this scale. Deferred unless profiling on a large rev-range shows
otherwise.

TDD: `internal/config/validator_test.go` gained a `commits.rules` section (valid-configs
table, exactly-one-of table, name/duplicate-name, invalid-regex table, message-required
table, `require_ticket`-needs-tickets, invalid target) — confirmed failing (`field rules
not found in type config.Commits`) before the schema change.
`internal/app/commit_test.go` gained 13 `TestVerifyCommit_Rules_*` tests (deny, require,
`require_ticket` with configured and default messages, header/body/footer targeting —
including the footer-scoped ticket convention, type/scope scoping, multi-rule
aggregation, no-rules-configured regression) — confirmed failing before `verifyRules` was
wired into `VerifyCommit`. Full suite (`go test ./...`), build, and
`hk check -S golangci_lint` green. T282 (spec/schema/sample docs) is not started.

#### ✦ `[x]` T282: Docs — Spec 02 § `commits.rules` + schema.json + sample config + ADR-0056 cross-reference

`docs/specs/02-configuration.md` gained a `### \`commits.rules\`` section (alongside the
existing `commits.types`/`commits.scopes`/`commits.tickets` sections) with a field table
and a `require_ticket`/`target: footer` example, citing ADR-0056; the `commits:` overview
YAML block at the top of the page also gained a one-line `rules:` example for
discoverability. `docs/specs/03-commands.md`'s `heraut commit verify` section (not in the
original task scope, but directly describes the behavior T281 just changed) now mentions
that verify evaluates `commits.rules` and aggregates violations — left undocumented, the
spec would have been silently inaccurate about what the command actually validates.

`schema.json` gained the `CommitRule` definition and `Commits.rules` array property,
matching the existing `Exclude`/`BumpRule` precedent of documenting cross-field
constraints ("exactly one of deny/require/require_ticket") in prose rather than
JSON-Schema `oneOf`, since heraut's own semantic validator is the enforcement layer.
`docs/heraut.sample.yml` gained a commented `rules:` example under the existing
(fully-commented) `commits:` block. `testdata/config/valid/commit-rules.yml` is a new
schema fixture (mirroring `tickets.yml`'s pattern) covering `deny`, `require_ticket` +
`target: footer` + `types` scoping — `TestSchema_ValidFixtures` picks it up automatically
via its glob. `docs/adr/README.md` gained a row for ADR-0056. `CLAUDE.md`'s ADR count
bumped 55 → 56 in both places it's stated.

Full suite (`go test ./...`), build, and `hk check` (yamlfmt, typos — no Go files changed
in this docs-only slice) all green. This closes Phase 46 — `commits.rules`: all of
T280–T282 are done.

This file's own intro (lines 11 and 39) also said "51 ADRs" — stale since well before
this task (`CLAUDE.md` was kept in sync at each ADR-adding task; this intro prose was
not). Noticed during T282 but out of its original scope, so flagged to the user rather
than silently fixed; corrected here on request.

---

### Phase 47 — Per-token footer/trailer rendering customization (`rendering.trailers`)

Commit-message footer trailers (`Co-authored-by:`, `Refs:`, `Signed-off-by:`, …) already parse
generically into `{Token, Value}` pairs and reach `release_notes.tmpl` via `tplCommit.Footers`,
but every trailer renders identically (`Token: Value`) with no way to relabel, reformat, or
suppress one by token, and the changelog's `commit` block doesn't render footers at all. This
phase adds `rendering.trailers`, a list of per-token `FooterRule` matchers (case-insensitive
exact match on token; a Go-template `renderer` snippet or `hide`), applied wherever a template
renders `.Footers`.

#### ✦ `[x]` T283: ADR-0057 — `rendering.trailers`: per-token footer rendering customization

[ADR-0057](../adr/0057-rendering-trailers.md): add `rendering.trailers`, a list of `FooterRule`
objects (`token`, exactly one of `renderer`/`hide`), resolved once per commit in
`buildCommit` and exposed as a new `tplFooter.Line` field so every consumer of `.Footers`
(today: `release_notes.tmpl`; the changelog `commit` block if a project opts in via the
existing `rendering.templates.commit` override) gets customized rendering for free. Matching is
case-insensitive exact-match on token, not regex — footer tokens are a small, tool-emitted,
fixed-spelling vocabulary. Merge semantics mirror `rendering.templates` (deep-merge by key,
global → driver → env), not `commits.types`/`commits.scopes` (no built-in trailer rules to
merge over — the implicit default is the existing `Token: Value` fallback).

Named `trailers`, deliberately not `footers`: `footer` (singular) is already the document-level
credit-line block key (ADR-0049) and `tplCommit.Footers` is already the model field name, so
`rendering.footers` risked the exact same-word-different-meaning ambiguity ADR-0048 resolved for
`header`/`release_header`. Confirmed as an explicit non-goal: a broader restructuring of
`rendering.templates` from its current flat `map[string]string` into a nested shape (e.g.
`release.commit.{title,tickets,body,footers}`) was raised in the same discussion and
deliberately kept out of this ADR — it renames every existing block key (reopening ADR-0048's
`header` disambiguation, moving `footer`/`release_footer` again after ADR-0049 renamed them
three weeks prior) and makes `body` newly overridable when it isn't today. That idea is not yet
scoped or tracked as a task; picking it up later is a separate ADR + roadmap phase.

#### ✦ `[x]` T284: `internal/config` + `internal/generators/native`: implement `rendering.trailers`

Implemented in three TDD increments (config → app → native), matching T281's precedent.
**Config layer**: `FooterRule` (`internal/config/commits.go`) and `Rendering.Trailers
[]FooterRule`, plus `config.MergeFooterRules` — an exported override-wins-by-token merge
(case-insensitive), reused both by `mergeRendering` (driver+env, `internal/config/merge.go`)
and by the app layer (driver+global). `validateTrailers`
(`internal/config/validator.go`) mirrors `validateCommitRules`'s exactly-one-of pattern:
token required, exactly one of `renderer`/`hide`, `renderer` parsed via the existing
`parseTemplateSnippet` stub-func-map path, duplicate token (case-insensitive) rejected.
**App layer**: `ContentDriver.EffectiveTrailerRules map[string]FooterRule`
(`internal/config/config.go`) and `effectiveTrailers` (`internal/app/pipeline.go`), wired
into `withEnvDerivations` alongside the existing `effectiveTemplates`/`effectiveExcludes` —
same global→driver→env deep-merge-by-key shape as `EffectiveTemplates`, flattened to a
lowercased-token-keyed map for O(1) lookup. **Native layer**: `tplFooter` gained `Line`
(`internal/generators/native/templatemodel.go`); a new `resolveFooterLine(token, value,
rules)` resolves each footer once in `buildCommit` — matching `Hide` drops the footer from
`tplCommit.Footers` entirely, a matching `Renderer` executes as a `text/template` snippet
against `{Token, Value}`, no match keeps the built-in `"Token: Value"` format.
`release_notes.tmpl`'s footer loop now prints `.Line` instead of composing `Token: Value`
itself — the actual wiring point; a red end-to-end test
(`TestRenderReleaseNotes_TrailerRuleCustomizesFooterLine`) confirmed the feature was
inert without this template change even though the model-building tests already passed,
so it was added deliberately before the template edit, not skipped.

**Deviation from the ADR's implicit assumption that config validation catches renderer
errors:** it doesn't, fully. Go's `text/template` doesn't type-check field references
against a concrete data type at parse time, only at `Execute` — so a snippet like `{{
.Toke }}` (typo) passes `parseTemplateSnippet` at config-validate time and only fails at
render time. `buildCommit`/`buildRelease` therefore both gained an `error` return to
propagate that failure with the offending token named, threaded through
`renderChangelogSection`/`renderReleaseNotes` — the same error contract ADR-0037 already
established for block snippets, just newly proven to apply here too.

**Deviation from the ADR's silence on caching:** `resolveFooterLine` parses its template
string fresh per footer occurrence rather than pre-parsing once per configured rule.
Mirrors T281's "negligible cost at realistic scale, deferred unless profiling shows
otherwise" reasoning for regex compilation.

**Unchanged, as designed:** the changelog's `commit` block still does not loop over
`.Footers` by default — `rendering.trailers` governs formatting, not visibility, exactly
per ADR-0057. Opting the changelog in still requires overriding `commit` via the existing
`rendering.templates` lever.

TDD: `internal/config/commits_test.go` (`MergeFooterRules`), `internal/config/merge_test.go`
(driver+env trailer merge subtest), `internal/config/validator_test.go` (6 new trailer
validation tests), `internal/app/templates_internal_test.go`
(`TestWithEnvDerivations_MergesTrailers`), `internal/generators/native/
templatemodel_internal_test.go` (`TestResolveFooterLine` table, `TestBuildCommit_
ResolvesFooterLines`, `TestBuildCommit_DefaultFooterLineUnchangedWhenNoRulesConfigured`),
`internal/generators/native/render_internal_test.go`
(`TestRenderReleaseNotes_TrailerRuleCustomizesFooterLine`) — each confirmed failing for
the expected reason (missing symbol, or assertion against unchanged output) before its
implementation landed. All existing golden-file tests pass unchanged, confirming
byte-identical default output as ADR-0057 requires. Full suite (`go test ./...`), build,
`go vet`, and `hk check` (`go_fmt`, `golangci_lint`, `typos`) all green. schema.json,
`docs/heraut.sample.yml`, and the spec are deliberately deferred to T285, matching how
T281/T282 split this same config+docs work for `commits.rules`.

#### ✦ `[x]` T285: Docs — `rendering.trailers` spec, schema.json, sample config, guide

**Deviation from this task's own title:** the config-field reference landed in
[`docs/specs/02-configuration.md`](../specs/02-configuration.md) as a new `### rendering.trailers
(ADR-0057)` section, not Spec 05 — checking the actual precedent showed `rendering.excludes`/
`rendering.templates` already live in Spec 02 (field-level config reference), while Spec 05 only
carries the native generator's *behavioral* contract (ADR-0037's block set, data model). The
task title was written before that check; corrected here rather than silently filed under the
wrong spec. Spec 02 also gained a one-line `trailers:` example in both the page's top-level
`rendering:` overview block and the `## rendering` section's own intro example, matching how
T282 added a `rules:` one-liner to `commits:`'s overview for discoverability.

Spec 05 still needed a fix of its own, found while cross-checking: the `Commit` data-model
prose listed `.Footers` but never expanded its per-entry shape (unlike `.Tickets`, which does)
— now documents `.Token` `.Value` `.Line`, with `.Line` explained as the trailer's
`rendering.trailers`-resolved display line and a pointer back to Spec 02.

`schema.json` gained `FooterRule` (required `token`; `renderer`/`hide` documented as
exactly-one-of in prose, matching the `Exclude`/`CommitRule`/`BumpRule` precedent of not
encoding cross-field constraints as JSON-Schema `oneOf`) and `Rendering.trailers`, inserted
next to `Exclude` in the definitions list (both are `Rendering`'s array-item sub-types).
`docs/heraut.sample.yml` gained a commented `trailers:` example under the existing
(fully-commented) `rendering:` block. `testdata/config/valid/rendering-trailers.yml` is a new
schema fixture (mirroring `rendering-templates.yml`'s pattern, covering one `renderer` entry and
one `hide` entry) — `TestSchema_ValidFixtures` picks it up automatically via its glob.

**Also updated, found out of the original task's scope but directly affected (same reasoning
T282 applied to `03-commands.md`):**
[`docs/guides/template-customization.md`](../guides/template-customization.md) is a
dedicated worked-example guide for exactly this customization surface — leaving it silent
about `rendering.trailers` would mislead a reader into thinking block overrides are the only
way to customize footer display. It gained a new `## Customizing footer trailers
(rendering.trailers, ADR-0057)` section (config shape, field table, the
formatting-not-visibility distinction, precedence note), a pointer from the "Two ways to
customize" intro, a `.Line` mention in the `Footer` data-contract entry, and a Gotchas bullet.

Full suite (`go test ./...`), build, `go vet`, and `hk check` (`yamlfmt`, `typos` — no Go files
changed in this docs-only slice) all green, including `TestSchema_ValidFixtures` and
`TestShippedExamples_LoadAndValidate` (confirms `docs/heraut.sample.yml` and README's fenced
config blocks still parse/validate after the edits). This closes Phase 47 —
`rendering.trailers`: all of T283–T285 are done.

---

### Phase 48 — Built-in default `Co-Authored-By` trailer rendering

Phase 47 shipped `rendering.trailers` with a deliberate non-goal: no built-in trailer-rule
set, since every token's implicit default is the raw `Token: Value` line. The first real use
of the feature (configuring heraut's own `.config/heraut.yml` to de-emphasize its own
`Co-Authored-By:` trailers) showed that call was too conservative for this one token — see
[ADR-0058](../adr/0058-default-coauthored-by-trailer.md). This phase bakes a
`Co-Authored-By` → `_Co-Authored-By: {{ .Value }}_` default into the native generator
itself, following the same built-in-defaults-merged-under-user-config shape as
`commits.types`/`commits.scopes`.

#### ✦ `[x]` T286: ADR-0058 — built-in default `Co-Authored-By` trailer rendering

[ADR-0058](../adr/0058-default-coauthored-by-trailer.md): add `config.DefaultTrailers()`,
merged as the base layer under global `rendering.trailers` in `effectiveTrailers`
(`internal/app/pipeline.go`), so `Co-Authored-By` renders as `_Co-Authored-By: {{ .Value }}_`
by default — overridable/hideable via the existing `rendering.trailers` config, no new
config surface. Partially supersedes ADR-0057's "no built-in trailer-rule set" merge
semantics and "byte-identical default output" consequence, for this one token only. Added
inline supersede notes to ADR-0057 itself (three spots: the merge-semantics paragraph, the
"unmatched token" sentence, and the Consequences bullet) rather than changing its Status,
since only this one narrow point is superseded — mirrors the precedent set by
ADR-0048's note inside ADR-0037.

**Trigger for this ADR:** the initial ask was to add this exact rendering
(`_Co-Authored-By: {{ .Value }}_`) directly to heraut's own `.config/heraut.yml` via the
`rendering.trailers` config ADR-0057 already shipped — a config-only change requiring no ADR.
That was implemented, then explicitly reverted on follow-up: the actual intent was a
heraut-native default so every project benefits, not a per-project config entry, which
directly contradicts ADR-0057's "no built-in trailer-rule set" decision and needed its own
ADR rather than a silent reversal.

#### ✦ `[x]` T287: `internal/config` + `internal/app`: implement the built-in default

`config.DefaultTrailers()` (`internal/config/commits.go`), merged via the existing
`config.MergeFooterRules` in `effectiveTrailers` (`internal/app/pipeline.go`) as
`MergeFooterRules(DefaultTrailers(), global)` before the existing per-driver merge. No
changes needed in `internal/generators/native` (it already consumes whatever map
`EffectiveTrailerRules` resolves to, agnostic of where entries came from) or in
`internal/config/validator.go` (validation only walks user-authored config; the built-in
list is a trusted Go literal, not YAML).

**Deviation found during implementation:** `withEnvDerivations`'s early-return fast path
(`internal/app/pipeline.go`) returned the original `*ContentDriver` pointer unchanged when
every derived field — including trailers — was empty. Since `effectiveTrailers` can no
longer ever return an empty map (the built-in default always contributes at least one
entry), that fast path's guard condition became permanently unreachable dead code. Removed
the guard entirely rather than leave it in place: the function now always clones and always
sets `EffectiveTrailerRules` unconditionally (previously guarded by `len(trailers) > 0`),
with `hasCommits`/`hasRendering` also removed as they existed solely to feed that now-gone
condition. Purely a dead-code cleanup forced by this change, not a scope expansion — the
function's externally observable behavior for every other field is unchanged.

TDD: `internal/config/commits_test.go`
(`TestDefaultTrailers_CoAuthoredByRendersItalicCreditLine`),
`internal/app/templates_internal_test.go`
(`TestWithEnvDerivations_AppliesBuiltInCoAuthoredByDefault`,
`TestWithEnvDerivations_UserRuleOverridesBuiltInCoAuthoredByDefault`,
`TestWithEnvDerivations_UserRuleHidesBuiltInCoAuthoredByDefault`) — the first of each pair
confirmed failing (undefined symbol / empty renderer) before its implementation landed; the
override/hide tests exercise the pre-existing `MergeFooterRules` override-wins-by-token path
against the new default rather than new logic, so they weren't expected to start red, and
didn't. Full suite (`go test ./...`), `go build`, `go vet`, and `hk check` (`go_fmt`,
`golangci_lint`, `yamlfmt`, `typos`) all green — including every existing
`rendering.trailers` test from T284, unaffected because none of them route through
`effectiveTrailers` (they call `MergeFooterRules`/`buildCommit`/`resolveFooterLine`
directly with explicit rule maps).

#### ✦ `[x]` T288: Docs — ADR-0057 supersede notes, spec, sample config, guide

`docs/adr/README.md`'s index row for 0057 gains a supersede annotation and a new 0058 row.
`docs/specs/02-configuration.md`'s `rendering.trailers` section gains the ADR-0058
cross-reference in its heading and a note on the `Co-Authored-By` exception to "unmatched
token keeps the built-in format." `docs/heraut.sample.yml`'s existing commented
`Co-authored-by` example gains a note that it now only demonstrates *overriding* the
built-in, not introducing new behavior. `docs/guides/template-customization.md` gains the
same exception note in its `rendering.trailers` section plus a new Gotchas bullet, matching
how T285 extended the same three doc surfaces for the original feature.

heraut's own `.config/heraut.yml` needed no `rendering.trailers` entry as a result — the
built-in covers it directly, confirmed via `heraut check config` (passes unchanged, config
untouched from its pre-session state).

Full suite, build, vet, and `hk check` (all four linters: `go_fmt`, `golangci_lint`,
`yamlfmt`, `typos`) green after the doc edits. This closes Phase 48 —
`Co-Authored-By` default trailer rendering: all of T286–T288 are done.

---

### Phase 49 — Namespaced template blocks (`release.*` / `commit.*`)

A proposal to add a fires/renders reference table for the native template blocks surfaced that
`rendering.templates`' flat 13-key namespace (`release_header`, `group`, `commit`, `ticket`,
`contributor`, `contributors`, `stats`, `release_footer`, plus the document-level
`title`/`subtitle`/`footer` and the `changelog`/`release_notes` roots) only inconsistently hints
at cadence via a `release_`/no-prefix convention. See
[ADR-0059](../adr/0059-namespaced-template-blocks.md): regroup the release- and commit-cadence
blocks under nested `release:`/`commit:` YAML objects (`release.section` was `release_header`,
`release.group` was `group`, `release.contributors` was `contributors`, `release.stats` was
`stats`, `release.footer` was `release_footer`, `commit.message` was `commit`, `commit.ticket`
was `ticket`, `commit.contributor` was `contributor`); the document-level trio and the two
document-root overrides stay flat. Breaking rename, no alias — pre-v1.0, same precedent as
ADR-0048/ADR-0049.

#### ✦ `[x]` T289: ADR-0059 — namespace `rendering.templates` into `release.*`/`commit.*`

Wrote [ADR-0059](../adr/0059-namespaced-template-blocks.md) after reviewing a proposed
fires/renders reference table for spec 05's template-blocks section: the table made the
existing flat-namespace inconsistency (only `release_header`/`release_footer` carry a prefix;
`group`/`commit`/`ticket`/`contributor`/`contributors`/`stats` don't, despite the same
release/commit cadence) visible enough to fix at the config-surface level rather than just in
prose. Decided nested YAML objects (`release:`/`commit:`) over a flat dotted-string key
(`"release.section": "..."`), since the latter keeps the existing flat `map[string]string`
shape but doesn't let `schema.json` document the two sub-namespaces independently or read as a
group in `.heraut.yml` — the actual goal. `release_header`→`release.section` (not
`release.header`) to match ADR-0038's own "section" vocabulary for the anchored unit;
`commit`→`commit.message` (not bare `commit`) to avoid reading as the `Commit` data type once
nested. No code changed in this task — `docs/specs/05-generators-and-platforms.md`,
`schema.json`, `docs/heraut.sample.yml`, and `docs/guides/template-customization.md` still
describe the pre-ADR-0059 flat block set until T290 implements the rename and T291 updates
them, per the project's two-step flow (one roadmap task per session).

#### ✦ `[x]` T290: `internal/config` + `internal/generators/native`: implement nested `release`/`commit` template blocks

**Deviation from ADR-0059's anticipated approach.** The ADR's Consequences section expected new
nested Go structs (`Release{Section, Group, ...}`, `Commit{Message, Ticket, Contributor}`) plus a
one-level-deeper field-by-field deep-merge. Turned out unnecessary: `Rendering.Templates` was
already a plain `map[string]string`, and the existing deep-merge (`mergeRendering`,
`effectiveTemplates`) only ever copies map entries key-by-key, blind to what the keys mean. So
instead of restructuring the config type, `rendering.templates`' value type became a new named
type `config.TemplateOverrides` (`internal/config/templates.go`, still `map[string]string`
underneath) with a custom `UnmarshalYAML` that flattens `release: {section: ..., ...}` /
`commit: {message: ..., ...}` into dotted keys (`release.section`, `commit.message`, ...) at
parse time — any other top-level key decodes as a plain snippet string, unchanged. Every
downstream layer (`mergeRendering`'s deep-merge, `effectiveTemplates`, `buildTemplateSet`) keeps
working against a flat map exactly as before, completely unaware the YAML surface is nested — zero
changes needed in `merge.go` or `internal/app/pipeline.go`. A key named `release`/`commit` whose
value isn't itself a mapping falls through to a plain flat key instead of being special-cased,
letting the existing `validateTemplateSnippets`/`validTemplateBlocks` "unknown template block"
mechanism reject it — no separate error path needed for that case either.

Renamed the `{{ define }}` blocks in `internal/generators/native/blocks.tmpl` and the
`{{ template "..." }}` call sites in `changelog.tmpl`/`release_notes.tmpl` to match
(`release_header`→`release.section`, `group`→`release.group`, `contributors`→
`release.contributors`, `stats`→`release.stats`, `release_footer`→`release.footer`,
`commit`→`commit.message`, `ticket`→`commit.ticket`, `contributor`→`commit.contributor`);
updated `internal/config/validator.go`'s `validTemplateBlocks`/`validTemplateBlocksHint` to the
new dotted set. `title`/`subtitle`/`footer`/`changelog`/`release_notes` (document-level/root
blocks, no release/commit-scoped counterpart) are untouched, confirming the ADR's naming
decision.

TDD: `internal/config/templates_test.go` (new — flat keys unchanged, nested
release/commit flatten to dotted keys, mixed flat+nested, a non-mapping `release`/`commit` value
passes through as an ordinary flat key, an empty nested object contributes nothing, a
too-deeply-nested sub-value errors naming its dotted path) confirmed failing to compile
(`undefined: TemplateOverrides`) before `internal/config/templates.go` landed.
`internal/config/validator_test.go` gained `TestValidate_RenderingTemplatesNamespacedBlocksValid`,
`TestValidate_RenderingTemplatesOldFlatBlockKeysRejected` (table-driven, all 8 renamed flat names),
and `TestValidate_RenderingTemplatesUnknownNestedSubBlockRejected`, and updated the
pre-existing `NativeValid`/`TicketValid`/`BadSnippet`/`RenamedBlocksValid`/`OldHeaderKeyRejected`
tests to the new namespaced keys. `internal/generators/native`'s existing override-behavior tests
(`TestGenerate_InlineCommitOverride`, `TestGenerate_ReleaseFooterOverride`,
`TestGenerateChangelog_IncrementalWithCustomHeader`, `TestRenderChangelogSection_TicketBlockOverride`,
`TestRenderReleaseNotes_InlineCommitOverride`, `TestCommitBlock_*`) had their snippet-map keys
renamed and were confirmed failing (`template: no template "commit.message" associated with
template "native"` and equivalent override-not-applied assertions) against the pre-rename
`.tmpl` files before the block renames landed.

Full suite (`go test ./...`), `go build`, `go vet`, and `hk check` (`go_fmt`, `golangci_lint`,
`typos`) all green. Scope held to `internal/config` + `internal/generators/native` as planned —
`docs/heraut.sample.yml`'s `rendering.templates` example is entirely commented out (never
live-parsed) and `testdata/config/valid/rendering-templates.yml`/`schema.json` are exercised only
by `schema_test.go`'s JSON-Schema-only checks, so neither needed touching to keep the suite green;
both still carry the pre-ADR-0059 flat names and go stale until T291 updates them alongside the
spec/guide.

#### ✦ `[x]` T291: Docs — spec, schema, sample config, guide for the namespaced block set

`schema.json`'s `rendering.templates` object restructured: `title`/`subtitle`/`footer`/
`changelog`/`release_notes` stay flat properties; `release`/`commit` are new nested objects
(each `additionalProperties: false`) with the renamed sub-properties (`release.section`,
`release.group`, `release.contributors`, `release.stats`, `release.footer`; `commit.message`,
`commit.ticket`, `commit.contributor`). `testdata/config/valid/rendering-templates.yml` (the
`schema_test.go` fixture demonstrating this block) updated to the nested syntax to match —
otherwise it would have started failing `TestSchema_ValidFixtures` against the new schema.
`docs/specs/05-generators-and-platforms.md`'s "User-customizable templates" section (overridable
block list, YAML example, data-model prose, the anchor-comment cross-reference) and
`docs/specs/02-configuration.md`'s `rendering.templates` paragraph updated to the new names.
`docs/heraut.sample.yml`'s commented `rendering.templates` example (never live-parsed, so it
didn't need to change for T290's tests to pass, but was stale documentation) rewritten to the
nested form. `docs/guides/template-customization.md` — the "Overridable blocks" table, every
worked example, the "four layers together" example, the full-template-file `.tmpl` example, the
data-contract prose, and the Gotchas section — updated throughout; the intro's ADR list gained
[ADR-0059](../adr/0059-namespaced-template-blocks.md).

**Deliberately left untouched:** the `### User-customizable templates (ADR-0037, ADR-0048)`
spec-05 heading itself, and its guide backlink — established precedent (ADR-0049/ADR-0050/
ADR-0051 all amended this same section without ever being appended to the heading) is that the
heading anchor stays fixed to the founding ADRs; later amending ADRs are cited in prose instead.
Appending ADR-0059 to the heading would have changed its Markdown anchor slug and broken every
cross-reference to it (`.claude/rules/coding.md`, spec 02, the guide). `CHANGELOG.md`,
`docs/tasks/roadmap.md`'s own history, and the ADR files themselves (`0037`, `0048`, `0049`,
`0057`, `README.md`) also still name the pre-ADR-0059 flat block names where they describe what
those ADRs did *at the time* — correct as historical record, not doc drift.

Full suite (`go test ./...`, including `TestShippedExamples_LoadAndValidate` and
`TestSchema_ValidFixtures`/`TestSchema_InvalidFixtures`), `go build`, `go vet`, and `hk check`
(`yamlfmt`, `typos`) all green. This closes Phase 49 — namespaced template blocks: all of
T289–T291 are done.

---

### Phase 50 — Move `rendering.trailers` to `rendering.templates.commit.trailers`

ADR-0057 flagged its own eventual relocation ("`rendering.trailers`'s location would likely move
again if/when it lands, e.g. under `release.commit.footers`"). Reviewing Phase 49's namespacing
work surfaced exactly that follow-up: `rendering.trailers` is a per-commit-footer-token
customization, conceptually commit-cadence like `commit.message`/`commit.ticket`/
`commit.contributor` (ADR-0059), but was left behind at the old flat path. See
[ADR-0060](../adr/0060-rendering-commit-trailers-path.md): move it to
`rendering.templates.commit.trailers` — inside the *existing* `rendering.templates.commit`
object, alongside `message`/`ticket`/`contributor`, so every commit-cadence customization lives
under one discoverable path. Breaking rename, no alias — pre-v1.0, same precedent as
ADR-0048/ADR-0049/ADR-0059.

**Mid-phase correction.** T292's first cut of ADR-0060 placed the rule list at
`rendering.commit.trailers` instead — a new `commit:` object *sibling* to `rendering.templates`,
chosen to sidestep a real implementation wrinkle (see T293). Implemented and documented, then
reviewed again before ever being relied on by a tagged release: two different `commit`
namespaces at two different depths under `rendering:` defeated the whole point of ADR-0059's
namespacing. Corrected by amending ADR-0060 **in place** (not superseding it with a new ADR) —
the user's explicit call, since nothing outside this repository ever depended on the interim
path. T293/T294 below describe the corrected, final implementation directly; ADR-0060 itself
documents both the correction and why it was made in its own Context section.

#### ✦ `[x]` T292: ADR-0060 — move `rendering.trailers` to `rendering.templates.commit.trailers`

Wrote [ADR-0060](../adr/0060-rendering-commit-trailers-path.md) after the user asked whether
Phase 49 had covered relocating `rendering.trailers` too (it hadn't — a genuinely missed
follow-up, not part of ADR-0059's scope). Considered and rejected `commit.footer`/
`commit.footers` (the name first proposed) in favor of keeping ADR-0057's own `trailers` term:
`footer` (document-level credit-line block, ADR-0049) and `release.footer` (per-release trailing
block, ADR-0059) already exist, so a third, differently-shaped `footer` at `commit.footer` would
reopen the exact same-word-different-meaning ambiguity ADR-0048/ADR-0057 each deliberately
avoided. The first-cut placement (`rendering.commit.trailers`, a sibling of `rendering.templates`)
was corrected in place after implementation, once it produced two different `commit` namespaces
at two depths — see the mid-phase correction note above and ADR-0060's own Context section for
the full account.

#### ✦ `[x]` T293: `internal/config` + `internal/app`: implement `rendering.templates.commit.trailers`

**The implementation wrinkle driving the design.** `rendering.templates` is parsed by
`config.TemplateOverrides` (`map[string]string`, ADR-0059) — every leaf under `release:`/
`commit:` must be a template-snippet string. `trailers` is a *list* of `{token, renderer, hide}`
rules, so it can't flow through that flat map unmodified. Rather than accept a heterogeneously
typed map, `Rendering` (`internal/config/commits.go`) gained its own `UnmarshalYAML`
(`internal/config/templates.go`): it decodes `excludes`/`templates` itself (re-implementing
"unknown field" strictness for its own two keys, since a custom `Unmarshaler` bypasses the outer
`forgeconfig.Decode`'s `KnownFields` strictness for its own node — confirmed by
`TestRendering_UnmarshalYAML_UnknownFieldRejected`), then makes a second pass over the same raw
`templates` node via the new `extractCommitTrailers` helper, pulling `commit.trailers` out into
the (unchanged from T293's first cut) `Rendering.Commit *RenderingCommit{Trailers
[]FooterRule}`. `TemplateOverrides.UnmarshalYAML` gained one line: it skips a `trailers` sub-key
under `commit:` instead of trying (and failing) to decode it as a string.

Everything built on top of `Rendering.Commit` in the first cut carries over unchanged:
`mergeRenderingCommit`, `effectiveTrailers` (`internal/app/pipeline.go`), and
`validateTrailers`'s nil-safe call site (`internal/config/validator.go`) — only
`validateTrailers`'s error-path string prefix changed, to `rendering.templates.commit.trailers[i].*`.
The `removedKeys` migration hint (`internal/config/loader.go`) for the original top-level
`rendering.trailers` now points at `rendering.templates.commit.trailers`. No changes needed in
`internal/generators/native` — `FooterRule`'s shape, `buildCommit`, and
`release_notes.tmpl`'s `.Footers` loop are untouched throughout this whole phase, exactly as
ADR-0060 predicted.

**Scoping note on the `removedKeys` migration hint** (unchanged from the first cut): only the
top-level (global) `rendering.trailers` is probed for a friendly migration error. A project using
the old key at `changelog.rendering.trailers` / `release.notes.rendering.trailers` (or their
per-env variants) still gets a generic strict-decode error rather than this hint — full coverage
would need `rendering` sub-probes nested inside each of the `changelog`/`release.notes`/per-env
probe structs already in `checkRemovedKeys`, a larger change than this phase scoped for a path
move. Documented as a known limitation in `checkRemovedKeys`'s doc comment.

TDD: `internal/config/templates_test.go` gained `TestTemplateOverrides_CommitTrailersSkipped`,
confirmed failing (list-into-string decode error) before the skip logic landed.
`internal/config/commits_test.go` gained four `TestRendering_UnmarshalYAML_*` tests (extracts
trailers into `Commit`, leaves `Commit` nil when absent, preserves excludes, rejects an unknown
top-level key) — the first and last confirmed failing (decode error / no error where one was
expected) before `Rendering.UnmarshalYAML` landed. `internal/config/validator_test.go`'s five
`TestValidate_RenderingTrailers*` tests and `internal/config/migration_test.go`'s
`rendering.trailers` row were updated to the final nested YAML shape and error paths.
`internal/config/merge_test.go` and `internal/app/templates_internal_test.go`'s trailers tests
needed no changes in this task — they construct `config.Rendering{Commit: &config.RenderingCommit{...}}`
directly as Go literals, never through YAML decoding, so they were unaffected by moving *how*
`Commit` gets populated.

Full suite (`go test ./...`), `go build`, `go vet`, and `hk check` (`go_fmt`, `golangci_lint`,
`typos`) all green.

#### ✦ `[x]` T294: Docs — spec, schema, sample config, guide for `rendering.templates.commit.trailers`

`schema.json`'s `rendering.templates.commit` object gained a `trailers` array property alongside
`message`/`ticket`/`contributor` (JSON Schema has no trouble with a `string`-typed sibling next
to an `array`-typed one in the same object — the type constraint that drove `Rendering`'s custom
decode is a Go implementation detail, not a schema one); the standalone `commit` object the first
cut added at the `Rendering` level was removed. `testdata/config/valid/rendering-trailers.yml`
(the `schema_test.go` fixture) updated to match. `docs/specs/02-configuration.md`'s `###
rendering.trailers (ADR-0057, ADR-0058)` section and `docs/specs/05-generators-and-platforms.md`'s
`.Footers`/`.Line` data-model prose updated to the final path, citing ADR-0060.
`docs/heraut.sample.yml`'s commented trailers example folded into the existing `templates:`
block's `commit:` entry (previously a separate `commit:` block, now `trailers:` sits alongside
`message`/`ticket`/`contributor`). `docs/guides/template-customization.md` — the intro's ADR
list, the "skip ahead" pointer, the "Customizing footer trailers" section's example/table/prose,
the data-contract `Footer` entry, and both Gotchas bullets — updated throughout.

**Deliberately left untouched, same precedent T291 set:** both the spec-02 heading (`###
rendering.trailers (ADR-0057, ADR-0058)`) and the guide's matching heading (`## Customizing
footer trailers (`rendering.trailers`, ADR-0057)`) keep their exact pre-ADR-0060 text — changing
either would change its Markdown anchor slug and break the cross-references to it (spec 05, the
guide's own intro/data-contract/gotchas, `.claude/rules/coding.md` indirectly via spec 05).
ADR-0060 and the final path are cited in prose under the heading instead. ADR-0060's own filename
(`0060-rendering-commit-trailers-path.md`) was likewise left unrenamed to avoid a second cascade
of link updates across README.md/specs/guide — filenames don't need to literally encode an ADR's
final decision (ADR-0057's own filename, "rendering-trailers", already doesn't). A stray
pre-existing inaccuracy in spec 02 — "`rendering.templates.commit` override" (missing
`.message`, predating even ADR-0059) — was also corrected while this section was open, since it
was touched anyway.

Full suite (`go test ./...`, including `TestSchema_ValidFixtures`/`TestSchema_InvalidFixtures`),
`go build`, `go vet`, and `hk check` (`yamlfmt`, `typos`) all green. This closes Phase 50 — move
`rendering.trailers` to `rendering.templates.commit.trailers`: all of T292–T294 are done.

---

### Phase 51 — Hook-declared file staging

A hook entry (`post_bump`/`pre_changelog` only) can declare `stage: [...]` — file(s)/pattern(s)
it produces, staged into the same commit as `CHANGELOG.md`. Investigated cocogitto's equivalent
(`pre_bump_hooks` + a blanket `git add -A` via `add_all()`, confirmed from its actual source) and
deliberately rejected that blanket approach in favor of explicit, opt-in declarations — no
unrelated dirty file ever rides along into a release commit. Reuses `git add`'s own pathspec
matching (no new glob dependency); a zero-match pattern is already a `git add` failure, so no new
error-detection code is needed either. **Deliberate breaking change**: every hook point's list
entries become object-only (`{run: "...", stage: [...]}` — `run` required) — the bare-string
shorthand ADR-0053 shipped is no longer accepted. New ADR-0061. Six tasks (config schema →
validator → pipeline/app plumbing → commit staging → integration test → docs), so the task
breakdown and live `[ ] / [x]` status live in a dedicated roadmap:

→ **[Hook File Staging Roadmap](hook-file-staging-roadmap.md)** — T295+

Design: [`docs/superpowers/specs/2026-09-17-hook-file-staging-design.md`](../superpowers/specs/2026-09-17-hook-file-staging-design.md).

---

### Phase 52 — Selective hook skipping

`--no-hooks` is all-or-nothing. A repeatable, comma-separable `--skip-hook <point>` flag on
`heraut release` / `heraut changelog` (and a `HERAUT_SKIP_HOOKS` env var carrying the same
comma-separated list) skips individual hook *points* (`post_bump`, `pre_changelog`, `pre_tag`,
`post_tag`, `pre_release`, `post_release`) for one run. Granularity is the point, not the
individual step — steps have no identifier today and naming them would need a config-schema change.
No `config.go`/`schema.json`/sample change. `--skip-hook` together with `--no-hooks` is a config
error; `heraut changelog` rejects `pre_release`/`post_release` (it never publishes). The skip is
applied in `internal/app` by emptying the skipped points' step lists after config translation, so
`internal/pipeline` (dry-run lines, step totals, `stage` collection) is untouched. New ADR-0062.

#### ✦ `[x]` T301: `--skip-hook` flag + `HERAUT_SKIP_HOOKS` env var

Files: `internal/app` (validation + skip application + `PipelineOpts.SkipHooks`), `internal/cmd`
(`release.go`, `changelog.go`, flag/env resolution helper), tests at each layer, Spec 02 § hooks,
Spec 03 flag tables, `docs/guides/release-pipeline-and-hooks.md`, ADR-0062 + ADR index,
`CLAUDE.md` ADR counts.

**Completion note (2026-09-20).** Implemented as designed: `app.ValidateSkipHooks` normalizes
(trim, drop blanks, dedup) and checks against the invoking command's allowed points, and
`applySkipHooks`/`applyChangelogSkipHooks` empty the skipped points' step lists right after config
translation, so `internal/pipeline` needed no change at all — dry-run lines, `[N/total]` counters
and `stage` collection already treat an empty list as "not configured". `internal/cmd/skiphooks.go`
holds the flag declaration (with shell completion limited to the command's own points) and
`resolveSkipHooks`, called first in each `RunE` so a bad value fails before the config is read.
Decisions the design left open, settled with the user or by precedent: `--skip-hook` + `--no-hooks`
is a `Config` error; a release-only point on `changelog` is rejected; the env var is an ambient
default, so an explicit flag *replaces* it (like `--config` over `HERAUT_FILE`) and `--no-hooks`
beats it without erroring. The env var is validated per command exactly like the flag, so a job-wide
`HERAUT_SKIP_HOOKS=post_release` fails any `heraut changelog` step — relaxing that for the env var
alone is a small, backward-compatible change (ADR-0062 Consequences) and was deferred rather than
guessed at. Error text leads with a plain word ("Cannot combine…", "Invalid value in …") because
fang capitalizes the first letter of an error and mangled `--skip-hook` into `--Skip-Hook` (an
existing quirk — `--set-build-id`'s error does the same — left alone). Deferred, not built:
per-step selection (steps have no identifier; needs a `name:` config field). Tests: table-driven
`internal/app` unit tests, an end-to-end dry-run `BuildPipeline` test (mutation-checked: removing
the `applySkipHooks` call fails it), and real-git-repo `changelog` tests for flag, repeat/comma
forms, env var, flag-over-env precedence and `--no-hooks`-over-env. There is no real-repo
`release` test: it needs a resolvable publish target, and the shared wiring is already proven by
the changelog tests plus the `BuildPipeline` one. Full suite, `-race` on `internal/app` and
`internal/cmd`, and `hk check` green.

---

### Phase 53 — Stay at v0

`DetermineBump` resolves any breaking commit to a major bump, so a project that deliberately stays
pre-1.0 (heraut itself) is one `feat!` away from an unintended `v1.0.0`. ADR-0052's
`{breaking: true, bump: minor}` override can demote it, but silently, permanently and with no
per-run lift. New `versioning.bump.stay_at_v0: true`: while the current major is `0`, a
release-level major bump is held back to minor with a visible warning naming the commits, and a
dedicated `--allow-major` flag (on `release`, `changelog`, `version next`) lifts it for one run.
Self-retiring at 1.0. Deliberately **not** `--force` (already two unrelated meanings), **not** a
hard error (would fail every unattended release containing a breaking commit) and **not** a
permanent ceiling — SemVer §4 allows breaking changes in `0.y.z`, but §8 requires a major bump
above 1.0, so a demotion there would make the version lie. Two tasks; new ADR-0063.

Design: [`docs/superpowers/specs/2026-09-20-stay-at-v0-design.md`](../superpowers/specs/2026-09-20-stay-at-v0-design.md).
Plan: [`.claude/plans/phase-53-stay-at-v0.md`](../../.claude/plans/phase-53-stay-at-v0.md).

#### ✦ `[x]` T302: `stay_at_v0` config + resolver hold-back logic

`internal/config` (`BumpConfig.StayAtV0`, `Versioning.StayAtV0()`, `schema.json`, sample, valid
fixture), `internal/versioning/semver` (`holdMajorAtZero`, `majorCommits`, `SetAllowMajor`,
`Warnings()`). Unit level; no CLI surface yet.

**Completion note (2026-09-20).** Implemented as designed, with no behavioural deviation from the
design doc; the one structural refinement is that `resolveAuto` and `BumpAuto` both go through a
private `(*Resolver).determineBump` rather than each calling `holdMajorAtZero` directly (same
behaviour, one shared clamp — ADR-0063 must describe what shipped). `BumpConfig.StayAtV0` and a
nil-safe `Versioning.StayAtV0()` landed with the `schema.json` property, the
`docs/heraut.sample.yml` entry (`stay_at_v0: false`) and a valid fixture
`testdata/config/valid/semver-stay-at-v0.yml` (74d7617). `holdMajorAtZero` and `majorCommits` live
in the new `internal/versioning/semver/hold.go`; `determineBump` wraps `DetermineBump` with the
hold-back, so `semver-per-env` "auto" environments get it without a separate path. `SetAllowMajor`
lifts it and `Warnings()` exposes what it recorded (c560df7). There is no CLI surface yet: the
setting is reachable only through config until T303 adds `--allow-major`, so four forward
references dangle until T303 lands — the `ADR-0063` reference in the `config.go` comment, the
`--allow-major` mention in the sample, the `stay_at_v0` description in `schema.json` ("Lift it for
one run with --allow-major") and the runtime warning text built in
`internal/versioning/semver/hold.go` ("pass --allow-major to release …"). A user who sets
`stay_at_v0: true` before T303 lands is therefore told to pass a flag that does not exist yet
(heraut's own `.config/heraut.yml` does not enable the key, so nothing dogfooded is affected, but no
release should be cut from `main` between T302 and T303). Full suite green (1944 tests at c560df7)
and `hk check` clean; a mutation check (removing the hold-back call) made the new resolver tests
fail. The final whole-branch review (Opus) returned "ready to merge with fixes"; its two test-guard
fixes (a guard for the `Resolve()` warning reset and an exactly-five-major-commits boundary row,
the latter listing all five with no "… and N more" line) landed as a follow-up commit (e91a0cc). Deferred
minors, not covered: `--set-version` under auto mode with `stay_at_v0` (folded into T303's `app`
resolver-warnings tests) and the no-tags-yet case (guarded by early returns this change did not
touch).

#### ✦ `[x]` T303: `--allow-major`, warning output, docs, ADR-0063, dogfood

`internal/ui` (`WarnLines`), `internal/versioning` (`Result.Warnings`), `internal/app`
(`WithAllowMajor`, warning-copying resolver wrapper), `internal/pipeline` (print warnings after the
resolve step), `internal/cmd` (`--allow-major` on `release`/`changelog`/`version next`;
`version next` warns on stderr), real-repo tests, Spec 03/04, ADR-0063 + index, `CLAUDE.md` ADR counts, and `stay_at_v0: true` in
`.config/heraut.yml`. Depends on T302.

**Completion note (2026-09-20).** Built in four code commits plus one docs commit. `ui.WarnLines`
(`internal/ui/status.go`, fec15d9) prints a multi-line warning; `versioning.Result.Warnings`, the
variadic `NewResolver(..., opts ...ResolverOption)` with `app.WithAllowMajor`, and the
`warningResolver` wrapper in `internal/app/resolver.go` (f2969d6) carry the semver resolver's
recorded warnings into the result — the wrapper copies them after `Resolve`, which is why
`perenv.VersionCalculator` and its interface stayed untouched; `printResolveWarnings`
(`internal/pipeline/warn.go`), called right after Step 1 in `release.go` and `changelog.go`
(1d3a947); and `--allow-major` on `release`, `changelog` and `version next` but not `version
current` (2b88e22), where `version next` prints warnings to stderr so stdout stays exactly the tag.
ADR-0063, Specs 03/04, the ADR index and the `CLAUDE.md` counts (62 → 63), the
`docs/heraut.sample.yml` `bump:` header fix, and `stay_at_v0: true` in heraut's own
`.config/heraut.yml` landed together (3f9f764). Three design-doc corrections were made while
planning and are already committed: warnings are printed by the pipeline through `ui.WarnLines`
rather than as spinner sub-lines, because the spinner renders sub-lines with a green check mark;
the warning text uses bare versions, because per-env resolvers never see the tag format; and Spec
02 has no `versioning.bump` section, so only Specs 03/04 changed. `--allow-major` is a silent no-op
when nothing is held back — without `stay_at_v0`, with `--set-version`, once the major is >= 1,
under CalVer, and on promote environments. This resolves all four T302 forward references (the
ADR-0063 comment in `config.go`, and the `--allow-major` mentions in `schema.json`, the sample and
the runtime warning text). Verification: full suite green (1965 tests), `-race` on
`internal/cmd`, `internal/app` and `internal/pipeline`, `hk check` clean, and `go run
./cmd/heraut version next` on heraut's own history prints `v0.69.0` with no warning and `check
config` passes with the dogfood key enabled. Deferred minors, not covered: a few test-breadth gaps
in `internal/pipeline` and `internal/app` (failed-resolve and CalVer guards, ordering of several
warnings). T304 remains unscheduled.

#### ✦ `[x]` T304: (future, not scheduled) major-bump gate for versions ≥ 1

A separate, deliberately deferred decision: a setting under which — for **every** major version,
not only v0 — an automatic major bump *fails* with a clear message until the run is repeated with
`--allow-major`, so a major release is always a conscious act. It must be an error, not a
demotion: releasing a breaking change as a minor above 1.0 violates SemVer §8 and Conventional
Commits' `BREAKING CHANGE` ↔ MAJOR mapping. Reuses T303's `--allow-major`. Needs its own design
pass (setting name and placement, interaction with `stay_at_v0`, per-env behaviour) before any
work; do not start it without one.

Design pass done 2026-11-02 with the user: [ADR-0078](../adr/0078-confirm-major-bumps.md) decides an opt-in
`versioning.bump.confirm_major`, the hold of `stay_at_v0` going first at v0, `heraut version next`
previewing with a warning, and the Config exit code. The work is scheduled as Phase 85 (T445, T446).

---

### Phase 54 — Phase 53 follow-ups

Small items the Phase 53 reviews found and deliberately did not fix inside that phase — none
blocked anything; T309 (new flags on `version next`) and T312 (an exit-code fix) changed shipped
behaviour and the rest are tests, docs and hygiene (T304 stays its own deferred design decision).
Each task below was independent and could be picked up alone, in any order.

#### ✦ `[x]` T305: stop claiming `heraut version next` accepts `--set-version`

`docs/heraut.sample.yml`'s `bump.mode` comment and Spec 04 § Manual mode both said `--set-version`
can be passed to `heraut version next`; that command has no such flag (found by the Phase 53 final
review, which ran the binary). Both now name `heraut release` / `heraut changelog` — the two
commands that do take it — and state plainly that `version next` cannot resolve a version under
`bump.mode: manual` (it fails with "Manual bump mode requires --set-version flag", exit 3,
verified against the binary). Docs-only; `TestShippedExamples_LoadAndValidate` still passes. Whether
`version next` *should* work in manual mode is a separate question, filed as T309.

#### ✦ `[x]` T306: Phase 53 code hygiene (three latent nits)

None changes behaviour today; each is a one-line hardening or rename the Phase 53 reviews flagged.
(a) `ui.WarnLines` (`internal/ui/status.go:25`) prints a stray blank line when `msg` ends in `\n`
(`strings.Cut` leaves a trailing empty segment and `Fprintln` adds another newline); no producer
emits one, but the helper's signature advertises general use — `strings.TrimRight(msg, "\n")` plus
two `TestWarnLines` rows (trailing newline, empty message). (b) `determineBump`
(`internal/versioning/semver/resolver.go:83`) assigns `r.warnings = []string{warning}` rather than
appending; correct while there is one hold per resolution and both entry points reset on entry, but
it would silently drop an earlier warning if a future path (the monorepo epic resolves per module)
called `determineBump` twice in one resolution — use `append`, mirroring the fix already made in
`warningResolver`. (c) Naming: `maxHeldBackCommits` (`hold.go:11`) caps how many commit subjects the
warning *lists*, not how many are held back (`maxListedCommits`); `determineBump`
(`resolver.go:75`) differs from the exported `DetermineBump` by one capital letter at both call
sites (`bumpAfterHold` reads unambiguously).

Completed 2026-09-21. (a) `ui.WarnLines` now trims trailing newlines from `msg` before splitting, so
`"held back\n"` prints exactly one line and a message ending after detail lines no longer emits a
stray blank line; three rows were added to `TestWarnLines` (trailing newline, trailing newline after
detail lines, and empty message, which pins the existing `"! \n"` output), the first two failing
before the fix. (b) `(*Resolver).bumpAfterHold` now appends to `r.warnings` instead of
overwriting it; a new internal test, `TestBumpAfterHold_AppendsAcrossCalls` in
`internal/versioning/semver/hold_internal_test.go` (the package's other tests are external), calls it
twice in one resolution and failed with only the second warning surviving. The resets at the top of
`Resolve` and `BumpAuto` still keep warnings scoped to a single resolution, and the existing
`WarningsResetBetweenCalls` and `ReturnsACopy` tests pass unchanged. (c) `determineBump` was renamed
`bumpAfterHold` (definition, doc comment and both call sites) and `maxHeldBackCommits` was renamed
`maxListedCommits`; ADR-0063 was updated to the new helper name, while the completed T302 and T303
notes, the design doc and the plan file deliberately keep the old names as historical record.
Verification: full suite green with no failures, and `hk check` clean.

#### ✦ `[x]` T307: Phase 53 test-breadth gaps

Guards, not bug fixes — every behaviour below was verified by hand during the reviews.
`internal/app/resolver_warnings_test.go`: `calver` and `calver-per-env` come back from `NewResolver`
unwrapped and warning-free even with `stay_at_v0: true` set (checked manually, untested).
`internal/pipeline/resolve_warnings_test.go`: several warnings print in order; the non-dry-run
path; the `ChangelogPipeline` `DisableChangelog && !Tag` path (the warning must still print before
that early return); a direct table test for `printResolveWarnings` (nil / one / two entries); and
`TestRun_NoResolveWarnings_PrintsNoWarningLine` only asserts `NotContains "held back"`, which is
weaker than its name — tighten it to the warning-line shape without colliding with the
`! changelog disabled` line. `internal/cmd/allowmajor_test.go`: `version next` whose `Resolve()`
fails prints no warning (guaranteed by structure today: the error return precedes the loop); the
two real-git `changelog` rows use the merged-stream `executeRoot`, so they cannot prove which
stream the pipeline's warning goes to — add one run through `executeRootSeparateStreams`.
`internal/versioning/semver`: no test for "no tags yet" under `stay_at_v0` (returns the initial
version, no warning, via the untouched early returns).

Completed 2026-09-21. Tests only; no production file changed, and every new test passed against the
existing code on first run. `internal/app`: `calver` and `calver-per-env` with `stay_at_v0: true`
resolve warning-free after a single tag-list call (no commit walk). `internal/pipeline`: several
warnings print in order as separate `! ` headlines from both pipelines, the release warning still
prints on a non-dry-run that really publishes, the `ChangelogPipeline` `DisableChangelog && !Tag`
early return prints the warning before the `changelog disabled` line, and a direct table test
(nil, empty, one, two, detail lines, detail then headline) pins `printResolveWarnings`;
`TestRun_NoResolveWarnings_PrintsNoWarningLine` now also asserts no output line begins with `! `
(the release dry-run prints none, so no exception was needed). `internal/cmd`: `version next` with
a failing `git log` returns a `reading git log` error with empty stdout and no warning on stderr,
and one real-git `changelog --tag --no-push` run through `executeRootSeparateStreams` proves the
hold-back headline lands on stdout, not stderr. `internal/versioning/semver`: with no tags,
`Resolve` and `BumpAuto` return `0.1.0` with `BumpNone` and no warning. Mutations verified, each
tripping the intended test and restored (production diff empty): deleting or reordering the
`printResolveWarnings` call in `changelog.go` (deleted, moved past the early return, and printed
after the disabled line); in `release.go` printing only in dry-run, only the first warning, or not
at all; reversing the loop or printing only headlines in `warn.go`; emitting a spurious warning
when there are none; wrapping `calver` / `calver-per-env` in a `warningResolver` that yields a
warning; printing the tag or a warning on the `version next` failure path; routing the changelog
pipeline to stderr; and recording a warning, reporting a bump, or walking the log on the semver
no-tags branches. Limits: the `version next` guard is only partly mutation-covered, because a
failed resolve cannot carry warnings today, so moving the warning loop above the `err` check alone
is undetectable and trips the test only when paired with a resolver that leaks warnings on error
or with the tag print moved too; and because `warningResolver` is unexported, the calver tests can
assert only empty warnings, not that the resolver is unwrapped.

#### ✦ `[x]` T308: Phase 53 docs polish

Cosmetic. `docs/specs/03-commands.md`: the `changelog` `--allow-major` row lacks the "no effect"
list (without `stay_at_v0`, with `--set-version`, under `bump.mode: manual`, once major ≥ 1) that the
`release` row has. `docs/adr/0063-hold-major-at-v0.md`: the illustrative warning shows the raw
`Result.Warnings` entry (no `!` glyph) while Spec 04 shows the rendered line — add a clause saying
which is which. `docs/heraut.sample.yml` (`stay_at_v0` paragraph, ~lines 74-76): a review edit
replaced "applies to semver-per-env auto environments too" with "still applies", which no longer
says *auto* (promote environments are unaffected) — restore the precise wording. Lines past the
~100-column wrap in ADR-0063 (~31-32, ~72-73) and the design doc (~144). This file's "Open items"
sentence (~line 228) is true but clunky ("Phase 10's closing checkpoint" is itself `[x]`; the
open item is its sub-checkbox). The plan file's embedded copies of the sample/Spec 04 paragraphs
keep the pre-review "ignored under `bump.mode: manual`" wording — historical, leave.

Completed 2026-09-21. Docs only, no Go or schema change. (1) Spec 03's `changelog` `--allow-major`
row now carries the same "no effect" list as the `release` row: without `stay_at_v0`, with
`--set-version`, once the major is ≥ 1, or, for the `semver` strategy, under `bump.mode: manual`
(plus "Deliberately not `--force`"). The `release` row turned out to omit the `bump.mode: manual`
case the task text assumed it had, although Spec 04 and the resolver both make the flag a no-op
there, so it gained the same clause and the two rows now read identically. (2) ADR-0063's warning
block is now introduced as the raw `Result.Warnings` entry text, with a clause saying the pipelines
and `version next` render its first line with a `! ` prefix through `ui.WarnLines`, as in Spec 04's
example. (3) The sample's `stay_at_v0` comment says again that the setting applies to the
`bump: auto` environments of `semver-per-env` and does not apply to `bump: promote` environments or
to CalVer, matching the `bump:` header comment above it. (4) Rewrapped only the prose the review
edits had made long, words unchanged: ADR-0063's "The rule." and "silent no-op" bullets and the
design doc's `--allow-major` paragraph; the 101-108-column lines that predate Phase 53, code blocks,
headings and the ADR header were left alone. (5) The "Open items" sentence now reads "outside
Phases 53 and 54" and names the last sub-checkbox of Phase 10's closing checkpoint; a search for
every `[ ]` marker in this file confirms the only open items are T304, T309, T310 and that
sub-checkbox. Left alone on purpose: the plan file's embedded copies of the pre-review wording, T304
and T309/T310, and the Phase 54 table row, which stays "In progress". Verification:
`go test ./internal/config/` and `go test ./...` green, `hk check` clean.

#### ✦ `[x]` T309: `heraut version next` in manual mode is a dead end

Under `bump.mode: manual`, `heraut version next` always fails with "Manual bump mode requires
--set-version flag" (exit 3) — but `version next` has no `--set-version` flag, so the message names
something the user cannot pass (T305 corrected the docs that claimed otherwise). Related existing
limitation (Spec 03 note under `version next`): it also cannot render a tag that needs a `{build}`
ID because it has no `--set-build-id`. Needs a small decision before code: (1) give `version next`
`--set-version` / `--set-build-id` so it echoes the tag it would produce for a given version —
useful for CI, and fixes both limitations — or (2) keep it compute-only and make the manual-mode
error say that `version next` has nothing to compute there and point at `release --set-version`.
Either way update Spec 03 and Spec 04 § Manual mode.

**Completion note (2026-09-21).** Option (1) was chosen, with both flags: `heraut version next` now
takes `--set-version` and `--set-build-id`, so it echoes the tag `release` / `changelog` would
create for a given version, which makes it usable under `bump.mode: manual` and able to render
`{build}` tag formats. The code change is plumbing: `newVersionNextCmd` declares the two local flags
(not on `version current`, not persistent) and passes them to `app.NewResolver`, whose existing
static path already does the rendering, so `--set-version 1.2.3` and `v1.2.3` both give `v1.2.3` and
`--allow-major` stays a silent no-op with an explicit version. Validation runs first in `RunE`,
before the config is read, with the Config exit code, and is identical to the other two commands
because the `--set-version` / `--set-build-id` block that `release.go` and `changelog.go` each
carried verbatim moved into `internal/cmd/versionoverride.go` (`validateVersionOverrideFlags` and
`addVersionOverrideFlags`) rather than gaining a third copy; that refactor was made first, with all
186 existing `internal/cmd` tests passing unchanged. Without `--set-version` under manual mode the
existing "manual bump mode requires --set-version flag" error (exit 3) is unchanged, and is now
satisfiable. The `{build}` error in `tagfmt.Render` no longer claims `version next` cannot supply a
build ID; it now says to pass `--set-version <version> --set-build-id <id>` to `heraut changelog`,
`heraut release` or `heraut version next`, and `TestRender_BuildRequiredButEmpty` gained assertions
for `--set-version` and `heraut version next` (no existing assertion needed loosening). Docs: Spec 03
§ `version next` (usage line, a render-mode paragraph, the rewritten `{build}` note), Spec 02
§ `{build}` token (flag list, example, scope text, and the table row that read "cannot render a
build tag"), Spec 04 § Manual mode and the tag-format paragraph, and the sample's `bump.mode`
comment; the "Open items" sentence near the top of this file no longer lists T309. New tests in
`internal/cmd/version_override_test.go` (registered on `version next` only; a git that fails every
call proves no version resolution happens for semver, custom prefix, manual mode and per-env
`{build}`; manual mode without the flag still exits 3; the `{build}` error text; validation failing
before a missing config is read with exit 2; `--allow-major` a no-op) were written first and failed
with "unknown flag". Mutations verified and restored: passing `""` for the override to
`NewResolver` failed the render tests, dropping the build ID failed the per-env `{build}` row, and
removing the validation call failed the four fail-before-config rows. Deviation: `--set-version`
still runs the `--env` and branch-guard checks, so a per-env config with `branch:` set can still
call git for the branch name; only version resolution is skipped, and Spec 03 says so. Verification:
`go test ./...` and `hk check` clean.

#### ✦ `[x]` T310: (decided) surface the hold-back warning in heraut's own release run

heraut dogfoods `stay_at_v0: true` (`.config/heraut.yml`), so a `feat!` landing on `main` now
becomes a minor release with the hold-back warning visible only in the `workflow_dispatch` job
log of `.github/workflows/release.yml`. Decide whether that is loud enough or the workflow should
promote it (a GitHub Actions `::warning::` annotation or a step-summary line, or a `version next`
preview step before the release). Touches CI, so per `.claude/rules/claude.md` it needs explicit
approval before any edit; a pure documentation answer ("the log is enough") is also a valid
outcome.

**Completion note (2026-09-21).** Decision: no workflow change — the "documentation answer" from the
options above; `.github/workflows/release.yml` was not touched. Where the warning appears today:
the bootstrap `heraut version next` inside the forge `release-setup` action's "Resolve version"
sub-step (only once the bootstrap binary — the latest published release — knows `stay_at_v0`), and
the fresh binary's "Version sanity check" step, whose `$(…)` capture takes stdout only so the
warning stays in that step's log. The final `Release` step passes `--set-version "$VERSION"`, which
takes the static path and never resolves a version, so it prints no warning by design. Considered
and not taken because the log was judged enough and each edits CI (which needs explicit approval per
`.claude/rules/claude.md`): a `::warning::` annotation or a `$GITHUB_STEP_SUMMARY` line emitted from
the sanity-check step (about four lines), and an extra `version next` preview step (redundant with
the sanity check). Revisit if a held-back major ever surprises a release. Operational note: the
bootstrap binary is the latest release (v0.68.0 at the time of writing) and rejects the
`stay_at_v0` key in heraut's own `.config/heraut.yml` (`Config: line N: field stay_at_v0 not found in
type config.BumpConfig`, exit 2, verified against a v0.68.0 build), so until the first release
containing the key ships, the workflow must be dispatched with the `version` input set; the
maintainer chose that over a workflow or config change. Verified against the pinned `release-setup`
action (forge v0.7.2): its "Resolve version" step strips only `del(.release)` and runs the bootstrap
`version next` only when the `version` input is empty. Consequence for the "the log is enough"
reasoning above: `release.yml` gates the "Version sanity check" step on
`env.VERSION_OVERRIDDEN == 'false'`, so a dispatch with the `version` input skips BOTH `version next`
runs — the first release that carries `stay_at_v0` shows no hold-back warning in any workflow step.
The mitigation is the maintainer's own: run `heraut version next` locally (it prints the warning on
stderr) to get the value to pass. From the following release on (the bootstrap knows the key and the
input is left empty) both steps run and the warning appears as described above.

#### ✦ `[x]` T311: T309 review polish (two test rows, two wording fixes)

Found by the T309 final review; none is a defect. Tests: `internal/cmd/version_override_test.go`
— `TestVersionNext_BuildTagFormat_WithoutBuildID_ExplainsHowToSupplyOne` asserts the message but not
the exit code (add `exitcode.Config`, like its sibling tests), and Spec 03 now promises the
`--env` / `branch:` guard still runs under `version next --set-version` (verified by hand, exit 3)
but no `cmd`-level test pins it (add one `version next --env <env> --set-version …` row on the wrong
branch; today `CheckBranch` is only unit-tested in `internal/app/branch_test.go`). Docs: Spec 04
§ Manual mode still says `--set-version` "bypasses git calls" (~line 168) one paragraph below the
sentence T309 deliberately hedged to "without resolving a version from git history" — align it;
Spec 03's `version next` paragraph says a leading `v` is accepted, which is true for the default
prefix and `tag_format` strategies but yields `rel-v1.2.3` with `tag_prefix: "rel-"` (pre-existing
`NewResolver` behaviour, identical on all three commands) — add a cross-reference to the
`release` flag table's precise rule. Optional: the `{build}` error text in
`internal/versioning/tagfmt/tagfmt.go` (~line 34) asks a user who already passed `--set-version` to
"pass `--set-version <version> --set-build-id <id>`" — `pass --set-build-id <id> (alongside
--set-version <version>)` reads better; and `internal/cmd/versionoverride.go` /
`version_override_test.go` differ in spelling (the package uses both styles — pick one pair).

**Completion note (2026-09-21).** The four mandatory items were done; the two optional ones were
deliberately left (the maintainer's call): the `{build}` error text in `tagfmt.go` is unchanged, and
`versionoverride.go` / `version_override_test.go` keep their differing spellings. Tests
(`internal/cmd/version_override_test.go`): the `{build}`-without-build-ID row now also asserts
`exitcode.Config` (via `exitcode.Resolve`, like its siblings in that file — no other assertion
changed), and a new table test, `TestVersionNext_SetVersion_StillEnforcesBranchGuard`, pins the
branch guard under `version next --env prod --set-version 1.2.3` with a per-env config declaring
`branch: main` and a FakeBin `git` that answers only `rev-parse --abbrev-ref HEAD` (every other call
fails): a wrong branch exits `exitcode.Runtime` (3) with the "must be operated from branch" message
and empty stdout, the matching branch prints exactly `prod/1.2.3`, and `--force` lets the wrong
branch through. Both new guards passed on first run, as they pin behaviour that was already correct.
Mutation check, restored afterwards: passing `true` for `force` to the `app.CheckBranch` call in
`internal/cmd/version.go` made the wrong-branch row fail ("An error is expected but got nil"), while
the other two rows kept passing. Docs: Spec 04 § Manual mode now says `--set-version` bypasses "the
git calls that version resolution would make" instead of "git calls", matching the sentence above
it; Spec 03's `version next` paragraph now says a leading `v` is accepted with the default prefix or
a `tag_format` but a custom `tag_prefix` strips only itself, cross-referencing the `--set-version`
row of the `heraut release` flag table (checked against `NewResolver`'s static path: `rel-` with
`v1.2.3` yields `rel-v1.2.3`). No production code changed.

#### ✦ `[x]` T312: (decided) one `{build}` render failure, two exit codes

The same "tag format template contains {build} but no build ID was provided" failure exits **2**
when it surfaces from `NewResolver` (an explicit `--set-version` was given, error wrapped as
`exitcode.Config`) and **3** when it surfaces from `Resolve()` (no override, wrapped by `wrapRunErr`
as a runtime error) — on `version next`, `changelog` and `release` alike. Pre-existing on
`release`/`changelog`; T309 made it reachable both ways on `version next`, a command whose output is
meant to be scripted. Decide the intended class (a missing build ID is a usage/config problem, so
`Config` (2) is the natural answer; the alternative is documenting the split), then make the two
paths agree and update Spec 01 § Exit codes / Spec 03 accordingly. Changing an exit code changes
documented behaviour for scripts, so it needs an explicit choice before any code.

**Completion note (2026-09-21).** The maintainer chose option A: a missing build ID is a
configuration error (exit 2) on every path, expressed as a typed sentinel rather than by matching
the message, per the project's error rules (wrap with `%w`, never string-match, sentinels at package
boundaries checked with `errors.Is`) and mirroring `app.IsPromotionGuard`. `tagfmt.Render` now
returns the exported sentinel `tagfmt.ErrBuildIDRequired` (built with `errors.New` from the existing
`buildToken` constant); `app.IsBuildIDRequired` is `errors.Is` against it, so `internal/cmd` need
not import `tagfmt`; and `wrapRunErr` maps it to `exitcode.Config` after the promotion-guard check
(guards keep exit 4, everything else stays Runtime). `version next`, `changelog` and `release` (the
three `wrapRunErr` callers) inherit the mapping, as does the `perenv/promote.go` render through its
`%w` chain (`version current` never renders a tag, so it cannot raise this error); the explicit `--set-version` path already wrapped `exitcode.Config` and is unchanged. The
error text is byte-identical (the existing `tagfmt` assertions pass unchanged). This changes the
exit code from 3 to 2 for a missing build ID on the auto path of all three commands — a documented
behaviour change, acceptable pre-1.0 — and Spec 01 § Exit codes (code 2 row), Spec 02 § `{build}`
token and Spec 03's two `{build}` blockquotes now say so. Tests: `TestRender_ErrBuildIDRequired`
(sentinel present with a `{build}` token and no build ID, absent with a build ID and absent without
the token) plus a missing-`{version}` guard row, `TestIsBuildIDRequired` (nil, sentinel, wrapped
twice, unrelated, promotion guard), and `TestMissingBuildID_IsConfigError_OnEveryPath` in
`internal/cmd/build_id_exit_test.go`, which pins exit 2 for `version next`, `changelog --dry-run` and
`release --dry-run` on both the auto path (FakeBin `git` answering the per-env tag listing and log)
and the explicit `--set-version` path, so the two can no longer drift; promotion guards keep exit 4,
already pinned by `TestExitCode_PromotionGuard_E003`. Written test-first: the auto-path rows failed
with exit 3 before the change. Mutation checks, each restored afterwards: dropping the
`wrapRunErr` branch fails the three auto-path rows; replacing the sentinel with a fresh error of the
same text fails the `tagfmt` row and the three auto-path rows; making `IsBuildIDRequired` return
false fails the helper's sentinel rows and the three auto-path rows. Verification:
`go test ./...` green, `hk check` clean. This was the last open Phase 54 task, so the phase is now
Done.

---

### Phase 55 — Phase 54 follow-ups

Small items found after Phase 54 closed — most from the T309-T312 reviews and deliberately left
unfiled at the time, plus two (T317, T318) from direct user feedback after using the feature.
None blocks anything, none was a defect in what shipped, and each is independent and can be picked
up alone, in any order.

#### ✦ `[x]` T317: show the real tag in the `stay_at_v0` hold-back warning, and clearer wording

Two problems in the warning `holdMajorAtZero` builds, both raised by the user directly (not a
review finding) after using the feature: (1) "pass --allow-major to release 1.0.0" reads, on
`version next`/`changelog`, as if it were naming the `heraut release` subcommand rather than using
"release" as a verb — identical wording on all three commands invites that misreading; (2) the
versions shown are always bare (`1.0.0 → 0.69.0`), because `holdMajorAtZero`
(`internal/versioning/semver/hold.go`) runs inside the version calculator, which for
`semver-per-env` never sees `tag_format` — so the warning doesn't match the real tag
(`dev/1.0.0 → dev/0.69.0`), and even flat `semver` drops the `v` the printed tag has.

**Decided approach**: reword the static text, and compute the real tag shape one layer up, in
`internal/app`'s `warningResolver` — which already holds the fully rendered `Result.Tag` after
`inner.Resolve()` returns — via the same kind of substring heuristic `NewResolver`'s static path
already uses for stripping a configured prefix (`internal/app/resolver.go`'s "Strip any leading
`v`..." comment). `internal/versioning/semver/hold.go` and `resolver.go` gain ONE new piece of
data (the bare "would-be" major version, alongside the existing warning text) via a new
`(*Resolver).WouldBeVersions() []string`, parallel to the existing `Warnings()`; they still never
see `tag_format` and stay unchanged otherwise. `perenv.VersionCalculator` stays untouched (same
reasoning ADR-0063 already gives for not widening it). This is a refinement of ADR-0063's own
mechanism, not a new decision — amend ADR-0063 in place (no new ADR number), matching the T306
precedent of amending it for the `bumpAfterHold` rename.

Final wording (both bugs fixed together):
```
major bump held back by versioning.bump.stay_at_v0: v1.0.0 → v0.69.0 (re-run with --allow-major to release v1.0.0 instead)
```
```
major bump held back by versioning.bump.stay_at_v0: dev/1.0.0 → dev/0.69.0 (re-run with --allow-major to release dev/1.0.0 instead)
```

**Completion note (2026-09-22).** Implemented as designed. One brief inaccuracy, not a deviation:
`internal/app/resolver_warnings_internal_test.go` already existed (the brief called it a "new
file"); extended it instead of creating a duplicate. `holdMajorAtZero`
(`internal/versioning/semver/hold.go`) now returns a third value, the bare "would-be" major
version, alongside the reworded warning text; `(*semver.Resolver).WouldBeVersions()` exposes it
in parallel to the existing `Warnings()`, reset at the same two points (`Resolve`, `BumpAuto`).
`internal/app`'s `warningResolver` — which already held the fully rendered `Result.Tag` after
`inner.Resolve()` — gained a `wouldBeVersions func() []string` field and a `rewriteHeldTags`
helper that substitutes the real tag shape into each warning's **headline only** (never the
commit-subject lines below it), derived from where the bare "held" version appears as a literal
substring of the real tag, via `strings.NewReplacer` so both token replacements run in one
simultaneous pass over the original text. `perenv.VersionCalculator` is untouched, as decided.
Both `NewResolver` construction sites (`semver`, `semver-per-env`) wire the new field.
Mutation checks: (i) dropping the `wouldBeVersions` wiring at the `semver` case site made that
strategy's "shows the real tag" test fail while `semver-per-env`'s kept passing, confirming both
sites are independently covered; (ii) removing the `version == ""` guard in `rewriteHeldTags` made
the guard's dedicated test fail with visibly corrupted output (`strings.Index(tag, "")` returns 0,
not -1, so the function would proceed instead of bailing out) — a real, not theoretical, failure;
(iii) swapping the single `strings.NewReplacer` pass for two sequential `strings.ReplaceAll` calls
was **not** an unforceable mutation — a contrived but valid `tag_format` (one whose static prefix
happens to contain the wouldBe-version text, e.g. `"1.0.0-{version}"`) makes the two approaches
diverge for real: sequential replacement re-scans its own first-pass output and corrupts the
already-substituted tag. That input is now a permanent regression row in `TestRewriteHeldTags`
(`internal/app/resolver_warnings_internal_test.go`), confirmed to fail under the sequential
mutation before being restored. The pre-existing `TestWarningResolver_KeepsWarningsTheInnerResolverAlreadySet`
stub needed a `wouldBeVersions: func() []string { return nil }` field added — not a weakened
assertion, but a required consequence of the struct's new field, since `warningResolver.Resolve`
now calls it unconditionally on the non-error path. ADR-0063 amended in place (no new ADR number,
per the T306 precedent) — its "The warning" bullet's example and prose now describe the real
mechanism instead of claiming per-env warnings can only ever show bare versions; Spec 04's example
updated to match. `internal/pipeline/resolve_warnings_test.go`'s `heldBackWarning` constant needed
no change (confirmed by reading it): it feeds a synthetic `Result` directly, never through the
real resolver/app layer. Full suite green, `hk check` clean.

#### ✦ `[x]` T318: `--allow-major` wording — say "this run", not "re-run"

Direct user question after using T317's wording: "re-run with --allow-major to release v1.0.0
instead" reads as if a SECOND, later invocation of `--allow-major` can still produce the major
after a minor release has already run for real. It cannot — `resolveAuto`/`BumpAuto`
(`internal/versioning/semver/resolver.go`) check `len(commits) == 0` (commits since the *latest*
tag) before `bumpAfterHold` ever runs; once a real run creates `v0.69.0`, the commit that forced
the major is inside that tag's history, so a later invocation — with or without `--allow-major` —
fails with "no commits since v0.69.0", never reaching the hold-back logic at all. `--allow-major`
only ever takes effect on the invocation it is passed to, decided in advance (preview with
`heraut version next` or `--dry-run`, both side-effect-free, then add the flag to the real run if
wanted) — never as a reaction after a real run already tagged the minor. Also confirmed in this
discussion: `--allow-major` is not "useless" under the non-blocking design (rejected: making it
block would break unattended CI, the whole reason the hold-back warns instead of failing) — it is
a plan-then-apply flag, the same shape as `--dry-run` itself, not a react-after-the-fact one. To
get the major after a minor release has already happened, `--set-version` is the only path (it
bypasses git-history resolution entirely).

New wording: `"major bump held back by versioning.bump.stay_at_v0: %s → %s (pass --allow-major on
this run to get %s instead)"` — drops "release" as a word entirely (sidesteps T317's original
subcommand-name ambiguity too) and "on this run" replaces "re-run with", which implied a future
invocation. Spec 04 also gains one clarifying paragraph on the plan-then-apply pattern, and
ADR-0063's existing Consequences bullet about needing to "know to pass it" gains one clause
recording why (can't react after the fact; `--set-version` is the recovery path).

**Completion note (2026-09-22).** Implemented as designed, wording change only — no logic touched.
`internal/versioning/semver/hold.go`'s `fmt.Fprintf` format string is the sole production edit.
`internal/versioning/semver/stay_at_v0_test.go`'s `TestResolve_StayAtV0_WarningFormat` was the only
row anywhere asserting the literal old phrase against production output; grepped the rest of that
file first — the table-driven `wantWarn`/`notWarn` checks only assert `"--allow-major"` and bare
version pairs, unaffected. Two files were deliberately left untouched, per the brief's reasoning,
confirmed by reading each: `internal/app/resolver_warnings_internal_test.go`'s `TestRewriteHeldTags`
table uses the old phrase purely as arbitrary fixture text for a generic string-rewriting function
(`rewriteHeldTags` doesn't care what the text says) — including its adversarial
`"1.0.0-0.2.0"`-tag row, load-bearing for the `strings.NewReplacer`-vs-sequential-`ReplaceAll`
property, not for wording; and `internal/pipeline/resolve_warnings_test.go`'s `heldBackWarning`
constant feeds a synthetic `Result` directly, bypassing the real resolver/app layer (it doesn't even
carry the current "re-run" wording verbatim — further confirmation it was never meant to track
production text). `internal/cmd/allowmajor_test.go`'s end-to-end assertions all check only the
headline's version pair via `Contains` (e.g. `"! major bump held back by
versioning.bump.stay_at_v0: v1.0.0 → v0.69.0"`) — none assert "release" or "re-run" literally, so no
change was needed there; it was not part of the commit. RED: ran
`TestResolve_StayAtV0_WarningFormat` after updating only the test file — failed on the old vs. new
parenthetical, as expected. GREEN: same test after the `hold.go` edit — passed.
`go test ./internal/versioning/semver/... ./internal/app/... ./internal/cmd/...` and the full
`go test ./...` both green afterward, confirming the two untouched files still pass unchanged.
`docs/specs/04-versioning.md`'s example updated and a new paragraph added on `--allow-major` being
plan-then-apply, not react-after-the-fact (with `--set-version` named as the recovery path);
`docs/adr/0063-hold-major-at-v0.md`'s "The warning" example updated and one clause added to the
Consequences bullet about needing to "know to pass it". T317's own task body and completion note
were left untouched, as instructed — they're the historical record of what T317 itself produced.
`hk check` clean.

#### ✦ `[x]` T313: `perenv` promote hint discards a render error

`internal/versioning/perenv/promote.go:210` — `suggested, _ := tagfmt.Render(srcTF, tagfmt.Tokens{Env:
srcEnv, Version: latestDestVersion})` — builds the "you probably meant to promote from `<tag>`" hint
inside the E002 (`ErrDestinationAhead`) error and silently drops `Render`'s error. If the *source*
environment's `tag_format` contains `{build}` while the destination's does not, the hint would render
an empty or malformed tag instead of failing loudly. Found by the T309→T312 final review; no config
reaching it could be constructed at review time (every attempt failed earlier, at line 172, first),
so it is unreachable today but not provably so for every future `tag_format` combination. Fix: either
propagate the error into `ErrDestinationAhead` (it already carries other derived fields) so a failure
here degrades the hint gracefully instead of the caller silently getting `""`, or add an explicit
comment recording why it is safe to ignore if investigation shows it truly cannot fire. TDD: a test
config with a `{build}`-only source `tag_format` reaching this exact line.

**Completion note (2026-09-22).** Took the graceful-degradation direction: `resolvePromote`
(`internal/versioning/perenv/promote.go`) now captures `tagfmt.Render`'s error via `err :=`
(reusing the name is safe — this is a nested `if` block scope distinct from the outer `err`
declared at function top, so it shadows locally and is read by the very next `if err != nil`
check; the outer `err`'s last use was already checked earlier in the function, and nothing after
this block reads it again, so no behaviour changes and `hk check`'s govet pass, which doesn't
enable the shadow analyzer here, stays clean) and, on failure, replaces the suggested tag with a
placeholder — `<no suggested tag — <srcEnv>'s tag_format needs a build ID>` — instead of leaving
the E002 "How to fix" hint with an empty interpolation. New test
`TestPromotionError_E002_SourceTagFormatNeedsBuildID_SuggestionDegradesGracefully`
(`internal/versioning/perenv/resolver_test.go`) drives a `semver-per-env` config where the source
env's `tag_format` is `dev/{version}-{build}` and the destination is ahead (E002); confirmed the
`tagfmt.GlobPattern` output used in the `MockRunner` queue (`dev/*-*`) by reading
`tagfmt.GlobPattern` directly — it matches the brief as given, no correction needed. RED: run
before the fix, both `assert.Contains` (placeholder text) and `assert.NotContains` (`"git tag
<commit-sha>"` with the double space) failed, since the buggy code never produces the placeholder
at all. GREEN: same test after the fix, passes; full package (38 tests) and full suite (2039
tests) green. Mutation check: reverted `promote.go` to the original `suggested, _ := ...` line,
reran the new test — failed identically to RED — then restored the fix exactly, confirmed via
`git diff` showing only the intended 7-line hunk. `hk check` clean.

#### ✦ `[x]` T314: converge `internal/cmd` naming and exit-code-assertion conventions

Two small inconsistencies, both noted more than once across the Phase 53/54 reviews: (1) file-naming
— `internal/cmd/versionoverride.go` (no underscore) versus its test file
`internal/cmd/version_override_test.go` (underscored); the package uses both spellings elsewhere
(`skiphooks.go` vs `version_sprint.go`), so neither is wrong, but pick one pair and rename to match.
(2) test assertions — some `internal/cmd` tests assert exit codes via `cmd.ExitCode(err)`
(`exit.go`'s own exported wrapper, the package majority), others via `exitcode.Resolve(err)` directly
(`version_override_test.go`, pre-existing before that file even existed); the two are identical
(`ExitCode` is `return exitcode.Resolve(err)`) but the split persists. Pick `cmd.ExitCode` (the
package's own, more-used wrapper) and update the minority. Mechanical; no behaviour change; run the
full `internal/cmd` suite after.

**Completion note (2026-09-22).** Both items landed exactly as scoped: `internal/cmd/versionoverride.go`
was renamed to `internal/cmd/version_override.go` via `git mv` (tracked as a rename, no content change),
and the four `exitcode.Resolve(err)` call sites in `version_override_test.go` (lines ~128, ~141, ~181,
~212) were switched to `cmd.ExitCode(err)` to match the rest of the package; a repo-wide grep for
`exitcode.Resolve` in `internal/cmd` confirmed no other file needed the swap (the only other hit is
`exit.go`'s own `ExitCode` definition, which is the wrapper being converged *to*, not a call site).
Both changes are behaviourally identical to what they replaced — `go build ./...` and `go test ./...`
pass unchanged (2039 tests across 26 packages).

#### ✦ `[x]` T315: reword the `{build}`-without-a-build-ID error for the case where `--set-version` was already given

`internal/versioning/tagfmt/tagfmt.go`'s `ErrBuildIDRequired` (~line 20) always says "pass
`--set-version <version> --set-build-id <id>` to …", even when the user already passed
`--set-version` and only forgot `--set-build-id` — the common case, since the auto path never reaches
`tagfmt.Render` with a version to spare in the first place unless `bump.mode: manual` or per-env
`bump: auto` supplied one already. `tagfmt` is a pure leaf package with no knowledge of which flags
were actually given, so it cannot phrase this conditionally from inside `Render`. Two directions to
choose between before implementing: (a) leave `tagfmt`'s message generic (today's text) and instead
have EACH of the three `wrapRunErr` call sites (`internal/cmd/{release,changelog,version}.go`) append
a targeted hint only when they know `versionOverride != ""` and `buildID == ""` ("… you already passed
--set-version; add --set-build-id <id>"); or (b) reword the sentinel's own text to read naturally
either way, e.g. "pass `--set-build-id <id>` (with `--set-version <version>` if not already given) to
…". (a) is more precise but adds per-command logic outside `tagfmt`; (b) is a one-line, zero-risk
change but slightly less specific. Existing `tagfmt`/`cmd` tests assert the current text — whichever
direction is chosen, update them, never delete a row.

**Completion note (2026-09-22).** The maintainer chose direction (b): reword `ErrBuildIDRequired`'s
own text rather than adding per-command targeted hints, keeping `internal/cmd/{release,changelog,
version}.go` untouched. New wording: "tag format template contains {build} but no build ID was
provided; pass --set-build-id <id> (with --set-version <version> if not already given) to `heraut
changelog`, `heraut release` or `heraut version next`" — it reads naturally whether `--set-version`
was already supplied or not. TDD: added `TestRender_ErrBuildIDRequired_ExactMessage`
(`internal/versioning/tagfmt/tagfmt_test.go`), pinning the exact string — no test pinned the literal
message before. RED: run against the old wording, failed on a string mismatch as expected. GREEN:
same test after the fix, passes. Confirmed `TestRender_BuildRequiredButEmpty` needed no change — it
only asserts `Contains` on six substrings (`{build}`, `--set-build-id`, `--set-version`, `heraut
changelog`, `heraut release`, `heraut version next`), all still present in the new wording, and it
passed unchanged. Full `tagfmt` package (93 tests) and full suite (2040 tests) green; `hk check`
clean. Grep for the old literal phrase (`pass --set-version <version> --set-build-id <id>`) across
`*.go`/`*.md` found no stray quotes elsewhere — the only other match would have been this task's own
description above, but that phrase is markdown-backtick-wrapped there (split across two lines) so
the literal grep didn't even hit it; left untouched regardless, per precedent for historical task
text. A broader grep for `--set-version`/`--set-build-id` co-occurrence turned up unrelated hits
(`internal/cmd/version_override.go`'s distinct `--set-build-id requires --set-version` flag-validation
error, and its mentions across specs/tests/CHANGELOG) — none quote `ErrBuildIDRequired`'s text, so
none needed updating.

#### ✦ `[x]` T316: `internal/app.TestIsBuildIDRequired` should include a case built from a real `tagfmt.Render` call

Found during T312's final review: the mutation "make `tagfmt.Render` return a fresh, same-text
`fmt.Errorf` instead of the `ErrBuildIDRequired` sentinel" is caught by the `tagfmt` and `internal/cmd`
tests but NOT by `internal/app/errors_test.go`'s `TestIsBuildIDRequired`, because that table is built
entirely from hand-constructed errors (`tagfmt.ErrBuildIDRequired`, wrapped copies, unrelated errors)
and never calls `tagfmt.Render` itself. Add one row that calls `tagfmt.Render` with a `{build}`-only
template and asserts `app.IsBuildIDRequired` on its returned error, closing the gap at the layer where
the helper's actual contract (`errors.Is` against what `Render` really returns) is meant to hold.

**Completion note (2026-09-22).** Added a `renderErr` setup (a real `tagfmt.Render("{env}/{version}-{build}",
…)` call with no build ID, asserted non-nil via `require.Error`) above `TestIsBuildIDRequired`'s table,
plus one new row, `"error from a real tagfmt.Render call, not a hand-built sentinel"`, asserting
`app.IsBuildIDRequired(renderErr)` is `true`; `require` was added to the file's import block alongside
the existing `assert` import. Mutation-verified the gap: temporarily changed `tagfmt.Render`'s
`{build}`-without-build-ID branch (`internal/versioning/tagfmt/tagfmt.go`) to return
`fmt.Errorf("%s", ErrBuildIDRequired.Error())` — a fresh, same-text error, not the sentinel — and reran
`TestIsBuildIDRequired`: only the new row failed (`expected: true, actual: false`); all five existing
rows (`nil`, `sentinel`, `sentinel wrapped twice`, `unrelated`, `promotion guard`) still passed,
confirming those hand-built rows would have stayed green even if `Render` stopped returning the real
sentinel, and that only the new row catches it. Restored `tagfmt.go` exactly (`git diff` empty) before
committing — no production code changed. `go test ./internal/app/` and the full `go test ./...` suite
are green; `hk check` clean. No existing row was touched, deleted, or loosened. This was the last open
Phase 55 task, so the phase is now Done; the "Open items" sentence's parenthetical no longer needed to
carve out Phase 55 (it now has zero unchecked items), so it was trimmed to reference only Phase 53/T304.

---

### Phase 56 — Sign the raw binaries with a packslip manifest

#### ✦ `[x]` T319: publish a Sigstore-signed packslip manifest alongside each release

Triggered by an unrelated support conversation (diagnosing the 0.63.0 Homebrew cask URL
regression) that surfaced [jdx/packslip](https://github.com/jdx/packslip) — a signed release
manifest format by mise's author, with mise named as a consumer. Goal: publish
`packslip.sigstore.json` alongside heraut's own GitHub Release so a packslip-aware installer can
verify heraut's raw binaries without trusting the download channel alone.

Files: `.github/workflows/release.yml` only — no Go code, no config schema change.

**Completion note (2026-09-25).** Added two steps to the `release` job, after `Release` (which is
where the real tag/commit/binaries all exist) and before `Publish Homebrew cask`: `Capture release
commit` (`git rev-parse HEAD`, since `heraut release` commits the changelog and pushes the tag,
moving HEAD past `github.sha` — the packslip action's own docs name exactly this
manually-dispatched-workflow case as the reason to pass `commit` explicitly), then `Publish
packslip` (`jdx/packslip@9c1d4ffedc48b129fdd851c47fdd0945d5a9c8fc # v1.3.0`) with `artifacts` set to
the same five raw-binary glob patterns `.config/heraut.yml`'s `release.assets` already uses (not
`checksums.txt`, not the Pkl builtin `heraut@*` package — out of scope), `bin: heraut`, and `tag:
${{ env.VERSION }}` (`github.ref_type` is never `tag` on a `workflow_dispatch` run, so the action
cannot infer it the way a tag-triggered job would; `env.VERSION` is already correctly prefixed
thanks to the same workflow's "Normalize version override" step, added earlier this session
(untracked `ci:` commit `6302dfd`, not a roadmap task — see its own commit message for the
0.63.0 cask-URL regression it fixes). Left `attest` at its
default (`true`) rather than `link`: `link` would reuse heraut's existing `actions/attest`
`subject-checksums` step to avoid a second attestation, but that relies on an unverified assumption
that a `subject-checksums`-based attestation is queryable by the same per-file digest URL a
`subject-path`-based one is; `attest: true` is packslip's own well-tested default and degrades
safely (an unresolvable link "leaves a URL that resolves to nothing" per its docs — not worth
risking for one redundant attestation).

Verified the actual filename-inference behavior empirically rather than trusting docs paraphrase:
downloaded the real `packslip` CLI (v1.3.0, darwin-arm64) locally, generated synthetic zero-byte
files named exactly like heraut's real artifacts (`heraut_0.69.0_linux_amd64`,
`..._darwin_arm64`, `..._windows_amd64.exe`), and ran `packslip create --bin heraut` against them
with a local test key. Confirmed via `packslip show`: `os`/`arch`/`format` are all inferred
correctly from goreleaser-style filenames with no overrides needed (`linux`/`darwin`/`windows`,
`amd64`→`x86_64`/`arm64`→`aarch64`, and `raw` for every artifact including the extensionless `.exe`
— not confused with the Windows `exe`-installer format), and `bin: heraut` resolves correctly to
`{name: "heraut", path: <filename>}` for a bare executable.

One known imprecision, deliberately accepted rather than worked around: packslip always tags a
`linux` artifact `libc: "gnu"` — inferred by default, and not overridable to "absent" via any CLI
flag, override syntax, or manifest field tested (`os/arch/libc` triples, and a TOML manifest
omitting `libc` entirely, both still produced `"gnu"`). heraut's Linux binaries are
`CGO_ENABLED=0` and have no libc dependency at all — they run identically on `gnu` and `musl`
systems — so this claim is technically inaccurate. Impact is narrow (a strict consumer selecting
only `musl`-tagged artifacts could skip a binary that would have worked) and there is no clean fix
available in packslip today; revisit if a future packslip release adds a way to mark an artifact
libc-agnostic.

Verification: `hk check .github/workflows/release.yml` (actionlint, yamlfmt, typos) green. Not yet
verified against a real GitHub Actions run (packslip's `verify`/upload steps, the `commit` capture,
and the `attest: true` provenance linking all need one) — the next real `heraut release` dispatch is
the first live test. Deferred, not built: documenting mise as a verified-install path in this
project's own docs (README/`docs/guides/`) — mentioned by the user as the reason to add this, but
explicitly scoped as a follow-up ("add it to heraut first").

#### ✦ `[x]` T320: fix the immutable-release 422 T319's `gh release upload` hit on its first real run

T319's first real exercise — a manually-dispatched `v0.70.0` release — failed at the `Publish
packslip` step: `HTTP 422: Cannot upload assets to an immutable release`, from that step's own
internal `gh release upload "$TAG" "$BUNDLE" --repo "$REPO"` call (packslip's action default,
`upload: true`). Root cause was already documented, just not connected to this new step at design
time: `internal/platforms/github/platform.go`'s `CreateRelease` doc comment names this exact
GitHub behavior — a *separate* `gh release upload` after a release is published 422s once "Enable
release immutability" is on, which is why heraut bundles every `release.assets` glob into the same
atomic `gh release create` call instead (`LenientAssets`, set automatically whenever a target has
assets — `internal/config/config.go`, `internal/app/pipeline.go`). T319 placed `Publish packslip`
*after* the `Release` step specifically to capture the real post-changelog-commit HEAD for
packslip's `commit` input — directly incompatible with that atomic-upload design, since by the
time packslip's own upload ran, `heraut release` had already published (and thus locked) the
release.

**Completion note (2026-09-25).** Moved `Publish packslip` to run *before* `heraut release`,
immediately after the existing `Attest build provenance` step (both are supply-chain steps that
only need the built binaries, not a published release). Two input changes make this placement
correct instead of just early: `out: dist` writes the bundle to `dist/packslip.sigstore.json`
instead of packslip's default `packslip/` directory, and `upload: false` stops the action from
making its own `gh release upload` call at all. `.config/heraut.yml`'s `release.assets` gained
`"dist/packslip.sigstore.json"`, so `heraut release`'s own atomic upload carries the bundle exactly
like every other release asset — no separate upload, no 422. Dropped the `commit` input and the
now-unneeded `Capture release commit` step entirely rather than finding a way to compute the
post-release HEAD earlier (impossible — that commit doesn't exist until `heraut release` creates
it): the action's own default, `github.sha`, turned out to be the more defensible value anyway,
since it's the commit these binaries were actually compiled from, not the later docs-only
changelog commit the tag happens to point to. `tag: ${{ env.VERSION }}` is unchanged (still needed;
`github.ref_type` is still never `tag` on this `workflow_dispatch` job). `attest: true` and the
`artifacts`/`bin` inputs are unchanged from T319. Verification: `hk check
.github/workflows/release.yml .config/heraut.yml` (actionlint, yamlfmt, typos) green. Still not
verified against a real run — the next dispatch is the first live test of the corrected ordering.

---

### Phase 57 — SBOM generation; shell completions investigated, found not viable yet

Triggered by reviewing [charmbracelet/meta's goreleaser-vhs.yaml](https://github.com/charmbracelet/meta/blob/main/goreleaser-vhs.yaml)
as a reference for release-pipeline ideas. Two candidates: shell completions bundled into the
Homebrew cask, and SBOM generation. User approved both; asked for completions first (its own
commit), then SBOM (its own commit).

#### ✦ `[x]` T321: shell completions for the Homebrew cask — investigated, reverted, not shipped

heraut already ships `heraut completion {bash,zsh,fish,powershell}` and `heraut man` for free
(forge/cli wrapping cobra + fang — no heraut code). The question was purely how to get a Homebrew
cask install to wire them up. Tried both of GoReleaser's `homebrew_casks` mechanisms, verified each
against a real local install via a scratch `local/heraut-test` tap (not just docs), and both are
broken for heraut as currently built:

- `generate_completions_from_executable` (dynamic — Homebrew runs the *installed* binary at
  install time to generate the scripts): installs, but the completion-generation step itself hangs
  indefinitely and gets killed by Homebrew's own timeout. Root cause, confirmed directly: heraut's
  binaries are not Apple Developer ID-signed or notarized (already a known gap — see the README's
  existing Gatekeeper caveat on the "Prebuilt binary" install path), and an unsigned + quarantined
  binary hangs under Gatekeeper when executed non-interactively. Ruled out "any signature helps":
  ad-hoc `codesign -s -` on the same quarantined binary reproduced the identical hang — it's
  specifically the lack of a real notarized identity, not the absence of *a* signature.
  `HERAUT_CHECK_UPDATE=false` was also ruled out as the cause (still hung).
  - Also caught a real config bug in the same investigation, before it got anywhere near
    Homebrew: `shell_parameter_format: cobra` already constructs `completion <shell>` itself, so
    an explicit `args: [completion]` alongside it doubled up into `heraut completion completion
    bash` — harmless in this instance since the quarantine hang came first, but would have been
    its own bug had signing not been the blocker.
- `completions:` (static — reference pre-generated files, e.g. via a `before.hooks` step like
  vhs's own `go run . completion bash >...`): fails outright — `Error: ... the symlink source
  '.../completions/heraut.bash' is not there`. vhs's config works because it ships full archives
  (`archives.files: [completions/*, ...]`) that bundle the generated scripts alongside the binary
  in the same download. heraut ships a bare, unarchived binary per ADR-0013 (`archives.formats:
  binary`, deliberately, so the Homebrew cask installs the plain binary under `heraut`) — there is
  no archive for `completions:`'s referenced path to live inside.

Both paths are blocked by real constraints already on record (ADR-0013's raw-binary decision;
notarization named as a known future gap), not by anything fixable in this task's scope. Reverted
`.goreleaser.yml` to its pre-investigation state — nothing shipped. Two ways forward, neither
attempted here: (a) get heraut's binaries Developer ID-signed and notarized (real infra: Apple
Developer Program, a codesigning cert, a notarization step in CI) unlocks
`generate_completions_from_executable` cleanly with zero ADR-0013 impact; (b) reverse ADR-0013 to
ship real archives instead of bare binaries unlocks static `completions:` (and `manpages:`), but
that reopens a settled architectural decision and needs its own discussion, not a side effect of
adding completions. Recommended next step if this gets picked back up: (a), since it also unblocks
the still-open man-page ANSI-escape bug from the same conversation (separate task, forge/cli) and
is the smaller, more targeted change.

#### ✦ `[x]` T322: SBOM generation for the raw binaries (`syft`, SPDX)

**Completion note (2026-09-25).** Added `sboms: - id: binaries / artifacts: binary` to
`.goreleaser.yml` — GoReleaser's default `cmd: syft` and default SPDX JSON output needed no
overrides. `artifacts: binary` (not the `archive` default) matches ADR-0013's bare-binary shipping,
confirmed directly: a local snapshot build (`goreleaser release --snapshot --clean
--skip=publish,validate,announce`, syft 1.52.0 on `PATH`) produced one real `.sbom.json` per
platform (5 total), each listing heraut's actual Go module dependencies (51 packages, e.g.
`charm.land/bubbles/v2`) — not an empty or templated stub. One filename quirk worth recording:
GoReleaser's default `documents:` template uses `{{ .Binary }}`, which is `heraut.exe` for the
Windows build, so that one file is named `heraut.exe_<version>_windows_amd64.sbom.json` (prefix
differs from the other four's `heraut_<version>_<os>_<arch>.sbom.json`) — `.config/heraut.yml`'s
new `release.assets` entry is the broad `"dist/*.sbom.json"` specifically to catch this without a
second, Windows-specific glob. `syft` added to `.config/mise/config.toml` (`"latest"`, same tier as
`hadolint`/`pkl`/`tombi`) and `.config/mise/mise.lock` regenerated via `mise install syft` — no
`.github/workflows/release.yml` change needed, since `syft` reaches `PATH` the same way
`goreleaser`/`hadolint` already do (via the `Release setup` step's `jdx/mise-action`, which runs
before `Build binaries`). Verification: `hk check .goreleaser.yml .config/heraut.yml
.config/mise/config.toml .config/mise/mise.lock` (yamlfmt, mise fmt, tombi_format, typos) green.
Not yet verified against a real CI run.

**Fix note (2026-09-26).** The first real CI run (release for v0.71.0) failed:
`could not catalog artifact cmd=syft ... mise ERROR ... Config files in
.../.config/mise/config.toml are not trusted`. Root cause, confirmed against GoReleaser's own
source (`internal/pipe/sbom/sbom.go`): the `sboms` pipe does not inherit the caller's environment
for the `syft` subprocess — it builds `cmd.Env` from scratch out of a fixed passthrough list
(`HOME`, `USER`, `USERPROFILE`, `TMPDIR`, `TMP`, `TEMP`, `PATH`, `LOCALAPPDATA`) plus whatever
`sboms[].env:` configures, which was empty. `syft` is mise-managed; PATH resolution can land on
its mise shim instead of the real binary (confirmed happens on the real runner — the direct
install and the shim are both on `PATH`), and the shim independently re-parses
`.config/mise/config.toml` and checks trust. `jdx/mise-action` sets `MISE_TRUSTED_CONFIG_PATHS`
and `MISE_YES` for exactly this, but neither survives the sboms pipe's env reset, so the shim sees
neither and refuses. Fixed by adding both to `sboms[].env:`, rendered via GoReleaser's
`envOrDefault` template func (not `.Env.KEY` directly — that errors hard, "map has no entry for
key", when the var is unset, which it always is locally; `envOrDefault` falls back to `""`
instead). Verified with the real `goreleaser` binary, not just `goreleaser check`: reproduced the
exact failure locally by restricting `PATH` to only the mise shims dir (forcing shim resolution)
with the pre-fix config, then confirmed the fixed config succeeds under the identical restricted
PATH, and that a normal, unrestricted local run is unaffected either way. `hk check .goreleaser.yml`
green.

---

### Phase 58 — Homebrew cask: tar.gz archive for completions/man pages

Triggered by a user comparison of [charmbracelet/meta's goreleaser-vhs.yaml](https://github.com/charmbracelet/meta/blob/main/goreleaser-vhs.yaml)
and [charmbracelet/homebrew-tap's `vhs.rb`](https://github.com/charmbracelet/homebrew-tap/blob/master/vhs.rb)
against T321's dead end.

#### ✦ `[x]` T323: bundle completions/man pages into the Homebrew cask via a dedicated tar.gz archive

**Completion note (2026-09-26).** Landed, but not the shape first proposed. The initial plan (see
git history of this entry) was to switch `homebrew_casks:` to `brews:` (Formula), following vhs's
config verbatim. That plan was wrong on inspection: `goreleaser check` on the real installed
`goreleaser` (2.16.0) reported `brews` as a hard-removed deprecation — GoReleaser's own docs say to
use `homebrew_casks:` instead, specifically because Cask picked up Linuxbrew support that Formula
used to be the only way to get. vhs's config predates that deprecation. So the "Cask is macOS-only,
Formula also gets us Linux" reasoning in the original proposal was backwards — corrected here rather
than shipped as a mistake.

The actual fix is smaller than proposed: `homebrew_casks:` already has static `completions:`
(bash/zsh/fish) and `manpages:` fields — the same fields T321 tried and hit "symlink source ...
is not there" on, purely because there was no archive for the referenced paths to live in. Added a
second `archives:` entry (`id: homebrew`, `formats: tar.gz`, `files: [LICENSE.md, completions/*,
manpages/*]`) alongside the existing raw-binary one, fed by four new `before.hooks` entries running
`go run ./cmd/heraut completion {bash,zsh,fish}` and `go run ./cmd/heraut man | gzip`.
`homebrew_casks[].ids: [homebrew]` points the cask at that archive; `completions:`/`manpages:`
reference the bundled files directly — confirmed against the installed `goreleaser` JSON schema
(`goreleaser jsonschema`) rather than guessed, since the docs site returned 404s for the exact page.
The raw-binary `archives:` entry (`id: default`) is untouched, so the direct curl/mise install path
doesn't change; ADR-0013 gained a note on both the archive addition and on why its self-update
rationale no longer applies (`internal/selfupdate` was already removed, per ADR-0014).

Verified with a real local install, not just a snapshot build: `goreleaser release --snapshot
--clean --skip=publish,validate,announce,sign,sbom` produced the tar.gz with the right file layout,
then `brew tap-new` plus a hand-built cask pointing at a `file://` URL for the local archive was
installed via `brew install --cask` against a scratch tap (renaming the binary/zsh-completion
targets to avoid colliding with this machine's real, already-installed `heraut` cask). Binary,
manpage, and all three completions linked in well under a second — no hang, confirming the static
fields never execute the installed binary, unlike `generate_completions_from_executable`. Separately
confirmed *why* T321's dynamic-completions attempt hung: the installed binary still carries
`com.apple.quarantine` (`xattr -l`), and actually running it (`heraut-local-test --version`) hung
until the flag was removed. That's the pre-existing, unrelated Gatekeeper/notarization gap already
called out in the README's "Prebuilt binary" caveat — this task doesn't touch it, only the install
step, which never runs the binary. Test cask, scratch tap, and `dist/` output were all cleaned up
afterward; the real production `heraut` v0.69.1 install was untouched throughout. `completions/` and
`manpages/` (the `before.hooks` output dirs) added to `.gitignore`. README gained one line noting the
cask also installs completions/the man page now. Not yet exercised by a real CI release run.

**Fix note (2026-09-27).** First real CI release (v0.71.0) exposed a second, independent bug:
`.config/heraut.yml`'s `release.assets` globs (`dist/heraut_*_<os>_<arch>`, no extension) never
matched the new `homebrew`-id archive's `.tar.gz` filenames, so `heraut release` never uploaded
them — the cask's `url.template` pointed at an asset that didn't exist, and `brew install --cask`
failed with a download 404. Fixed by adding the four `.tar.gz` globs (linux/darwin ×
amd64/arm64) to `release.assets`; verified the globs match real `dist/` output from a local
snapshot build. Also revisited cask vs. Formula per user pushback, citing Homebrew's own
`Acceptable-Casks.md`: *"Open-source command-line-only software normally belongs in
`homebrew/core` as a formula built from source."* Confirmed this is real, official guidance (not
a GoReleaser mischaracterization) — but it's a policy for the central curated taps, not enforced
for a private one, and GoReleaser removed automatic Formula generation (`brews:`) in v2.16
entirely, so getting a real Formula now means hand-writing the template and generation step
ourselves, not a config change. User's call: stay on Cask for now: it is the actively-maintained,
Linux-capable path GoReleaser recommends today, and it works after this fix. A hand-rolled
Formula remains a live option, deliberately deferred — pick it up as its own roadmap task if the
convention mismatch still matters later.

**Fix note (2026-09-27, quarantine hook).** Added `homebrew_casks[].hooks.post.install` per
[GoReleaser's documented workaround](https://goreleaser.com/customization/publish/homebrew_casks/#signing-and-notarizing):
`xattr -dr com.apple.quarantine` on the staged binary, gated `if OS.mac?`. This is the stopgap for
the Gatekeeper hang T321 found and the README's existing "Prebuilt binary" caveat already named —
not a fix for the underlying gap (heraut's binaries still aren't Developer ID-signed/notarized),
just removes the attribute that makes it manifest as a hang. Verified with a real local install,
not just the generated Ruby: a scratch tap cask (binary-only, no completions/manpage, to dodge
colliding with the real production `heraut` cask's identically-named artifacts) confirmed
`com.apple.quarantine` absent after install and the binary running in well under a second, versus
the multi-second hang and later-confirmed quarantine flag from T321/T323's earlier local tests.
Drop this hook once signing + notarization ships — tracked nowhere yet; add it as its own task if
that work gets scheduled.

---

### Phase 59 — SemVer v2 compliance and pre-release lifecycle

heraut only understood bare `MAJOR.MINOR.PATCH`: pre-release and build-metadata tags were skipped,
tag order came from git's `version:refname` sort, the documented `{version}-{build}` form produced
SemVer *pre-releases*, and heraut could not mint a pre-release at all. Phase 1 makes heraut
strictly SemVer v2 compliant (strict parser, §11 comparator, `+`-only `{build}`, `--set-build-id`
on plain `semver`, `version current --include-pre-release`); Phase 2 adds `--pre-release <label>`
for plain `semver`. New ADR-0064. The task breakdown and live `[ ] / [x]` status live in a
dedicated roadmap:

→ **[SemVer v2 Roadmap](semver-v2-roadmap.md)** — T324+

Design: [`docs/superpowers/specs/2026-09-28-semver-v2-compliance-design.md`](../superpowers/specs/2026-09-28-semver-v2-compliance-design.md).

---

### Phase 60 — End-to-end smoke tests against real GitHub/GitLab sandboxes

Triggered by a user question after SemVer v2 Phase 2: is it worth running end-to-end tests against
the private GitHub and GitLab sandbox repos already approved for T332's manual smoke test?

Design: [`docs/superpowers/specs/2026-10-07-e2e-smoke-suite-design.md`](../superpowers/specs/2026-10-07-e2e-smoke-suite-design.md)
(two lanes: a hermetic binary lane that gates every PR, and an opt-in forge-sandbox lane;
[ADR-0066](../adr/0066-e2e-test-lanes.md)). T345 is split into four tasks, one per session:

#### `[x]` T345a: ADR-0066, harness, test clock, SemVer / `stay_at_v0` / pre-release scenarios (Lane A)

**Completion note:** executed from `docs/superpowers/plans/2026-10-07-e2e-lane-a-foundation.md`. Landed:
ADR-0066 plus the testing-rule amendment, the `internal/app` `clock()` seam (default `time.Now`;
`-tags heraut_testclock` reads `HERAUT_TEST_NOW`, parsing unit-tested in the default build), the
`e2e/harness` package (`Binary`, `NewRepo`, `Run` with a from-scratch environment) and 39 table-driven
scenarios (plus a few standalone checks) through the real binary (bump matrix, `v1.9.0` → `v1.10.0`, `stay_at_v0`, pre-release
lifecycle and guards, overrides, `version current`, `--version`, CalVer simulated clock). Every
scenario passed on its first run, so no heraut defect surfaced beyond T357 (the error panel
re-casing identifiers). Deviations: scenario subtests run with `t.Parallel()` (package about 4 s; `go test ./...` wall time
unchanged, so no `-short` gate); the harness sets `HERAUT_CHECK_UPDATE=false` because the final review
found the binary's post-run update check hit the GitHub API on every successful scenario (it also
inflated the first 16 s serial timing); exit codes are asserted as literals, not via
`internal/exitcode`, since `e2e/` imports no `internal/` package (the testing rule and spec were
reworded). Manual mode with `--set-version`, manual mode with `--pre-release` and an empty SemVer
`tag_prefix` were added after review. Deferred to T345b as planned: the `native` generator clock (its `GeneratedAt` is not rendered by
anything T345a drives) and per-env `stay_at_v0`.

#### `[x]` T345b: remaining Lane A scenarios (split into five parts)

Also: add an `e2e/` row to the layer table in `.claude/rules/coding.md` (imports `e2e/harness` and
testify only), done in whichever part touches the harness next.

- `[x]` **T345b1**: CalVer end to end with the simulated clock (every format's period boundary,
  `PATCH` reset, tokens, `version sprint bump`, `calver-per-env`, prefix) plus `native.WithClock`
  so `.Heraut.GeneratedAt` and the default footer follow the clock.
  **Completion note:** executed from `docs/superpowers/plans/2026-10-07-e2e-calver-t345b1.md`.
  31 new scenarios in `e2e/calver_test.go` (22 period-boundary rows covering `MM`, `DD`, `WW`,
  `QQ`, `SS`, `YYYY`-only, a year rollover, a prefix and "commit messages are ignored"; the sprint
  rows plus a `version sprint bump` / `--dry-run` round trip; six `calver-per-env` rows including
  the E001 guard exiting 4), and `TestCalVer_ChangelogFollowsTheSimulatedClock`; `e2e` now runs 72
  subtests. `native.WithClock` landed and `buildGenerator` always passes the `app` clock. Deviation:
  the changelog section heading date is the newest commit's date (`commits.go`), not a clock read,
  so the e2e asserts that `.Heraut.GeneratedAt` and the default footer follow the clock and leaves
  heading-date coverage to T345b4 (which controls commit dates). The ISO-week year edge is not
  asserted (T358). No heraut defect surfaced beyond T358.
- `[x]` **T345b2**: per-env SemVer: promotion (E001/E002/E003, `--force`, `tag_format`) and
  `stay_at_v0` under `semver-per-env`.
  **Completion note:** executed from `docs/superpowers/plans/2026-10-07-e2e-semver-per-env-t345b2.md`.
  38 new scenarios in `e2e/semver_per_env_test.go` (the e2e package now runs 113 subtests): auto
  bumps with namespace isolation, pre-release and build-metadata handling; promotion including a
  chain and E001/E002/E003 with and without `--force` (E003 never bypassed, all exit 4); every
  `tag_format` shape plus a shared `{env}` format; `stay_at_v0` on auto but not promote
  environments; `{build}` handling; `--env auto`; the branch guard and its `--force` bypass; two
  config errors. `Repo.Checkout` was added to the harness and `scenario` gained a `branch` field.
  Deviation: the plan assumed a variadic `tag()`, so multi-tag rows repeat `tag()`. The missing or
  unknown `--env` exit code is not asserted (T359).

- `[x]` **T345b3**: maintenance branches (ADR-0065): range resolution, unlisted-branch refusal,
  collision guard, same-commit tag bounds.
  **Completion note:** executed from `docs/superpowers/plans/2026-10-09-e2e-maintenance-branches-t345b3.md`.
  29 new subtests in `e2e/maintenance_test.go` plus a `changelogOutline` unit test (the e2e package now runs 142 subtests): line
  resolution (a fix on the line, the out-of-range `feat:` with the range in the message, collisions
  with a tag cut elsewhere including a build-metadata tag, a line with no in-range release, `version
  current`, `main` and unlisted branches, a pre-release on the line), the ambiguous / underivable /
  calver config errors, the `--set-version` escape hatch and its collision probe, detached-HEAD
  detection from `CI_COMMIT_BRANCH`, `BUILD_SOURCEBRANCH` and `GITHUB_REF_NAME` (branch refs only),
  the unlisted-branch `release` refusal and `--dry-run` preview (both assert tags, HEAD and the tree are unchanged), and three changelog-bound
  cases (unmerged tags get no section, forward merge, two tags on one commit). The harness gained
  `Switch`, `Detach` and `MergeNoFF`, and the runner's `step` gained branch operations. Deviations:
  the `mergeNoFF` constructor landed with its first user (the unused-code lint blocked an earlier
  commit), and the forward-merge row expects the harness's merge subject `Merge release/1.3`.
  `release --force` on an unlisted branch is not run (it proceeds to push and publish, T345b4's fake
  `gh`/`glab` territory). No heraut defect surfaced.

- `[x]` **T345b4**: changelog and release local flow, split into three parts:
  - `[x]` **T345b4a**: `changelog` flows against a bare remote (commit, tag, push, `--no-push`,
    splice vs `--regenerate`, pre-release and disabled-changelog tag-only runs, failing push,
    `--offline`).
    **Completion note:** executed from `docs/superpowers/plans/2026-10-09-e2e-changelog-flow-t345b4a.md`.
    12 standalone tests (14 with subtests) in `e2e/changelog_flow_test.go`; the e2e package now runs
    144 subtests. The harness gained a bare remote (`AddRemote`, `RemoveRemote`) and `Git`,
    `GitRemote`, `WriteFile`. Every documented flow behaved as documented on the first run, but the review found one defect next to the failing-push test (T360); the tests assert
    local and remote state (HEAD, tags, branch arrival, tag target, file presence) rather than output
    text alone.
  - `[x]` **T345b4b**: hooks: the four points that fire under `changelog` and their order,
    `--no-hooks`, `--skip-hook`, `HERAUT_SKIP_HOOKS`, a failing hook aborting the run, hook file
    staging (`pre_release`/`post_release` move to T345b4c with the publish).
    **Completion note:** executed from `docs/superpowers/plans/2026-10-09-e2e-hooks-t345b4b.md`.
    9 tests (24 entries with subtests) in `e2e/hooks_test.go`; the e2e package now runs 165 subtests (including T345b4c).
    No harness or production change was needed (hooks append to log files the tests read back).
    Covered: order and `{{ .Version }}`/`{{ .Tag }}`/`{{ .PreviousTag }}`/`{{ .Env }}`; `pre_tag`
    sees the changelog commit and no tag, `post_tag` sees the tag on the remote; a failing `pre_tag`
    leaves the pushed changelog commit and no tag (no rollback); the first failing step stops its
    list; `stage` lands in the changelog commit, a zero-match pattern fails before any commit, and
    without a commit the file stays untracked; `--no-hooks`, `--skip-hook` (comma and repeated),
    `HERAUT_SKIP_HOOKS`, ADR-0062's precedence rules (flag wins over the variable; `--no-hooks` wins over the variable; `--no-hooks` with `--skip-hook` and a release-only point under `changelog` are exit-2 errors), an unknown point (exit 2), `--dry-run` rendering the substituted command; the `stage`-scope and bare-string
    config errors (exit 2). Exit codes for a failing hook are not pinned (the spec says only that
    the run aborts). Observation, not filed: a failing hook's error panel is headed `Changelog
    generation failed.` even when the failing hook is `post_bump` or `pre_tag`, which is misleading
    copy.
  - `[x]` **T345b4c**: the full `release` with fake `gh`/`glab` recording argv: notes file, release
    flags per forge, asset upload, `--dry-run` calling nothing, `release --force` on an unlisted
    branch.
    **Completion note:** executed from `docs/superpowers/plans/2026-10-09-e2e-release-fake-clis-t345b4c.md`.
    11 tests (17 entries with subtests) in `e2e/release_flow_test.go`; the e2e package now runs 199
    subtests (including T345b5). The harness gained recording fake CLIs (`FakeCLI`, `FailReleases`, `CLICalls`, and a
    fake directory first on `PATH` in `Run`). Covered: the GitHub argv incl. the `--version` and
    `api` probes, the tag pushed before the release is created; two targets probed first and
    published in declared order with `--draft` GitHub-only; `--prerelease` from a SemVer
    pre-release; assets passed after the flags and a zero-match pattern publishing without
    assets; a failing `gh` aborting before `glab` with the tag staying; `--dry-run` calling neither
    CLI and creating nothing; `pre_release`/`post_release` per target in order and a failing
    `pre_release` skipping only its own target (run still exits non-zero); a missing token refused
    in preflight with nothing written; a failing `post_release` warning while the loop continues and the
    run exits non-zero; GitLab ignoring the pre-release flag; `release --force` lifting the unlisted-branch refusal
    (deferred from T345b3). A failed publish and a skipped target assert only "non-zero" (the
    spec does not pin their code); a missing token pins exit 3 (Spec 01).
- `[x]` **T345b5**: CLI surface: `check config`/`check runtime` exit codes, `~` expansion in
  `--config` and `HERAUT_FILE`, `commit verify`, unknown config key reports a line number.
  **Completion note:** executed from `docs/superpowers/plans/2026-10-09-e2e-cli-surface-t345b5.md`.
  40 entries (6 tests with subtests) in `e2e/cli_surface_test.go`; the e2e package now runs 199
  subtests. The harness gained `Home`, `WriteHomeFile`, `BinDir` and `RunStdin`. Covered:
  `check config` (valid, invalid value with the valid choices, unknown key with its line, malformed
  YAML, no file); config discovery precedence (`--config` > `HERAUT_FILE` > `.config/heraut.yml`)
  and `~` expansion for both `--config` and `HERAUT_FILE` (regression for `4d17b19`); `check
  runtime` failing one cause at a time (gh missing, token unset, git identity unset), the no-config
  degrade requiring every tool, and a PATH holding only a `git` symlink so the real `gh`/`glab` can
  never be found; bare `check` exiting 3 for a runtime-only failure and 2 when the config is broken;
  `commit verify` (valid with scope, breaking, malformed header, disallowed type, merge and `fixup!`
  skipped, neither/both/missing `--file`, `--file`, `--file -`); `commit check` (full history,
  `--from-latest-tag`, a clean range, mutual exclusion, an unresolvable range). Deviations: two
  expectations were corrected to real output (the error panel wraps long paths mid-token, and
  without a config the missing binaries read `gh: not found on PATH`). With this part T345b is done.

#### `[x]` T345c: forge harness and scenarios B1-B4 (Lane B)

`e2e_forge` build tag, sandbox configuration and safety guards, per-run branch and tag namespace,
cleanup plus sweeper; final release, pre-release, build metadata and per-env-with-asset scenarios on
GitHub and GitLab (the per-env one is T335's regression test).

**Completion note:** executed from `docs/superpowers/plans/2026-10-09-e2e-forge-lane-t345c.md`. New
package `e2e/forgeharness` (every file behind `//go:build e2e_forge`): configuration from
`HERAUT_E2E_GITHUB_REPO`, `HERAUT_E2E_GITLAB_PROJECT` and `HERAUT_E2E_REPO_PATTERN` (default
`*testing*`), token lookup (dedicated variable, then `GH_TOKEN`/`GITLAB_TOKEN`, then the local
`gh`/`glab` login, never printed), run ids (`e2e-<unix>-<hex>`), `Forge` clients for GitHub and
GitLab that shell out to the real `gh api`/`glab api`, a `Workspace` (clone of the sandbox onto an
`e2e/<run-id>` branch with an `http.extraheader` living only in the test's temp dir) whose
`t.Cleanup` deletes the run's releases, tags and branch and fails the test on any cleanup error, and
`e2e/cmd/sweep` (`go run -tags e2e_forge ./e2e/cmd/sweep [-older-than 24h] [-dry-run]`). Guards: the
repository base name must match the pattern, the repository must be private, and deletions are
refused unless the name carries the run id. `.golangci.yml` gained `build-tags: [e2e_forge]` so the
tagged files are linted, and `mise run test:e2e` runs the scenarios. Offline: 9 harness tests (fake
`gh`/`glab`, a local bare repo as the "sandbox"). Live: `TestForge_B1`-`B4`, each once per forge, 8
passing subtests in about 100 s against the two private sandboxes, which were left empty. Findings
and deviations: GitHub's release list is eventually consistent (a new release is not listed for
several seconds), so releases are looked up and deleted by tag, and cleanup deletes a tag's release
before the tag (deleting the tag first turns the release into a leaked draft; the first live run
leaked four drafts, removed by hand); the fakes reply from an ordered list (specific keys first).
GitLab's release API has no pre-release flag, so B2 asserts the flag only where the forge has one.

#### `[x]` T345d: scenarios B5-B10, workflow, guide

CalVer, cross-forge GitLab-to-GitHub, draft, maintenance branch, PR/MR enrichment, dry-run;
`.github/workflows/e2e.yml` (`workflow_dispatch` + nightly, advisory), `mise run test:e2e`,
`docs/guides/e2e-tests.md`.

**Completion note:** executed from `docs/superpowers/plans/2026-10-09-e2e-forge-lane-t345d.md`.
`forgeharness` gained `OpenAndMerge` (a pull request on GitHub, a merge request on GitLab, merged
with a merge commit), the second sandbox pair for B9 (`HERAUT_E2E_GITHUB_ENRICH_REPO`,
`HERAUT_E2E_GITLAB_ENRICH_PROJECT`, `RequireEnrich`), `Workspace.AlsoClean` for the cross-forge
mirror, and `WaitForRelease` for the eventually consistent listings. New scenarios in
`e2e/forge_flows_test.go`: B5 CalVer, B6 GitLab source published to GitLab and GitHub, B7 GitHub
draft, B8 maintenance line with a taken version, B9 PR/MR enrichment, B10 dry-run; with B1-B4 that is
all ten (18 passing tests, 16 of them per-forge subtests) in about 4 minutes against two private sandboxes and the private
enrichment pair, all left empty (merged requests of B9 remain as closed history). The workflow
`.github/workflows/e2e.yml` (new file; `ci.yml` and `release.yml` untouched) runs the harness's
offline tests, the sweeper and the scenarios on dispatch and nightly, never on pull requests, with
`gh`/`glab` versions read from the Dockerfile; setup, variables, token scopes and safety rules are
in `docs/guides/e2e-tests.md`. Findings and deviations: each target's notes link commits on its own
forge, so B6 compares the bodies with link targets stripped and asserts each links to its own host
(the spec said identical); GitHub's commit-to-PR association appears about 10 seconds after the
merge, so B9 polls (up to 120 s). Review fixes: `-timeout 40m` in the workflow and the mise task
(Go's default 10 minutes could be exceeded by the bounded waits and would skip `t.Cleanup`), the sweeper
also visits the enrichment pair, B9 matches the exact request number, B8 pins heraut's own collision
message, the workflow scopes secrets to the steps that need them. One B8 failure appeared once in an earlier full run and
did not reproduce in three later runs (the first release exited non-zero; the cause was not
captured), so a nightly failure of B8 should be rerun before it is investigated.

#### `[x]` T357: error panel mangles identifiers in messages

Surfaced while writing T345a: the CLI error display re-cased message text, e.g. `V1.4.0-Beta.1
would sort below …`, `--Pre-Release cannot be combined with --set-version`. Flags, tags and config
keys must render verbatim.

**Completion note:** the owner was neither `internal/ui` nor heraut: fang's default `ErrorText`
style title-cases the first whitespace-delimited word, and `forge/cli.Run` wraps fang without
overriding it. Fixed in forge (M21, ADR-0010 amendment, `cli.Run` now passes an error handler that
capitalises only a plain-letter leading word), released as forge v0.19.4; heraut bumps to it. The
regression test is `TestCLI_ErrorTextKeepsIdentifiersVerbatim` in `e2e/cli_test.go` (a leading flag
and a leading tag, case-sensitive); it failed on forge v0.19.3 and passes on v0.19.4. Left as is:
the other e2e scenarios still lower-case error text before matching, which stays valid and keeps
them independent of capitalisation. The wrapped continuation lines of the panel are unchanged
(a long message still wraps at about 115 columns, even inside a hyphenated flag).

#### `[x]` T358: `YYYY.WW` pairs the calendar year with the ISO week and can mint a duplicate tag

Found while preparing T345b1; confirmed by the T345b1 review. Under `format: "YYYY.WW.PATCH"` the
year token is the calendar year and `WW` is the ISO week, so the days around New Year that belong
to the *other* ISO year render a pairing that does not exist, in both directions:

- **January side:** clock at 2027-01-01 (ISO week 53 of 2026), latest tag `2026.53.1` → next
  version `2027.53.0`; 2027-01-04 → `2027.01.0`.
- **December side, a duplicate tag:** tags `2025.01.0` and `2025.52.3`, clock at 2025-12-29 (ISO
  week 1 of 2026) → `version next` prints `2025.01.0`, a tag that already exists, so a release on
  those days collides with January's tag or goes backwards.

Spec 04 documents `YYYY` as the calendar year and `WW` as the ISO week, so this conforms literally,
but a tag collision is a defect by any reasonable reading. Decide first (ADR or spec amendment):
add an ISO-year token and make `YYYY.WW` use it, or pair the ISO year with `WW` implicitly. Then fix
with tests and add the year-edge week rows to `e2e/calver_test.go` (both directions); they were
left out of T345b1 on purpose so a test does not cement the ambiguous behaviour.

**Completion note:** `valuesFromTime` now takes the ISO year when the parsed format has a `WW`
token (`hasWeekToken`); every other format keeps the calendar year. Decided with the user as "ISO
year fix", recorded in [ADR-0067](../adr/0067-calver-iso-year-with-week.md) and Spec 04 (token and
period tables). Tests first: `TestBumpFromDate_ISOYearPairsWithWeek` (six rows) failed on exactly
the three edge rows before the fix; e2e rows in `e2e/calver_test.go` pin both New Year directions
through the real binary, including the December duplicate-tag case. Left as is: a format mixing
`MM` and `WW` follows the same rule (`2026.01.53.x` on 2027-01-01), which is odd but consistent.


#### `[x]` T359: an unknown or missing `--env`, and the branch guard, exit Runtime (3)

Found while preparing T345b2. With a per-env strategy, `heraut version next` (no `--env`) and
`heraut version next --env nope` fail with `Environment "…" not found in config` and exit **3**
(runtime), while `--env auto` mistakes (unlinked branch, non-per-env strategy) exit **2**. Spec 01
reserves 3 for binary/token/network/git failures and 2 for configuration problems, and the missing
or misspelled environment is a usage/config problem. Decide the intended code (2 or 1), fix the
resolver error classification (`perenv.Resolver` / `app.current`), and add the two rows to
`e2e/semver_per_env_test.go` (they were left out of T345b2 on purpose so a test does not cement the
current code).

The per-env branch guard (`Environment "prod" must be operated from branch "main"…`) takes the same
default (3) through `wrapRunErr`, and Spec 01/02 do not pin its code either. Decide it together
with the above; the guard's e2e row asserts only "non-zero" until then (`exitAnyFailure`).

**Completion note:** decided with the user: all three cases exit 2 (config), recorded in
[ADR-0068](../adr/0068-env-selection-and-branch-guard-exit-code.md) and Spec 01's exit-code table.
`perenv.ErrEnvNotFound`/`ErrEnvRequired` (their texts complete the existing messages, so the
output is unchanged) and `app.BranchMismatchError` are classified by `app.IsEnvSelection`/
`IsBranchMismatch`; `wrapRunErr` and the new `wrapBranchErr` map them, at all four `CheckBranch`
call sites and in `version current`. A git failure while reading the branch stays 3. The pinned
assertion in `TestVersionNext_SetVersion_StillEnforcesBranchGuard` moved from 3 to 2 (hence the
ADR); the e2e branch-guard row now asserts `exitConfig` and four rows cover missing/unknown `--env`
for `version next`/`current`. `exitAnyFailure` keeps one remaining user (`commit verify --file`).

#### `[x]` T360: a retry after a failed push claims "committed and pushed" without pushing the branch

Found by the T345b4a review and reproduced by hand. `heraut changelog --commit --tag` with the
remote unreachable commits the changelog locally and fails at `git push` (exit 3). Re-running it
after the remote is back finds the changelog identical, so `commitChangelog`
(`internal/pipeline/git.go`) returns at "nothing to stage" **before** `git push origin HEAD`: the
run then tags, pushes the tag, and prints `CHANGELOG.md committed and pushed`, yet remote `main`
still lacks the release commit, and the remote tag points at a commit that is on no remote branch.
Fix at the root: push HEAD even when nothing new is staged (or compare local and remote), and never
print "pushed" for a push that did not happen; also reword the "nothing to commit … continuing to
tag and release" warning, which `changelog` reuses. Then add a two-run e2e test (fail, restore the
remote, re-run) to `e2e/changelog_flow_test.go`; it was left out of T345b4a so a test does not cement
the current behaviour.

**Completion note:** `commitChangelog` now commits only when something is staged but also
pushes `HEAD` when a push was requested and `HEAD` is ahead of its upstream (`git rev-list --count
@{u}..HEAD`), so a retry after a failed push delivers the release commit before the tag is pushed.
The review caught that an unconditional push would fail on a detached HEAD (the norm in CI) and on
a stale branch, so an unreadable upstream counts as "nothing to push", as before. It
still reports `committed=false` for a no-op run, and the changelog summary now says `unchanged,
HEAD pushed` / `unchanged, nothing committed` instead of `committed and pushed`. The "nothing to
commit … skipping commit, continuing to tag and release" warning was already accurate once the
push runs, so it is unchanged. Spec 03 step 4 records the behaviour. Four pipeline tests that
asserted the skipped push were updated to expect `push origin HEAD` (the previous behaviour was
the bug, not a contract); the no-push row of `TestCommitChangelog_NothingStagedSkips` keeps the
skip assertion. New e2e test `TestChangelogFlow_ARetryAfterAFailedPushPushesTheReleaseCommit`
(with a `Repo.RestoreRemote` harness helper) fails against the old code. No ADR: it fixes a
defect against the documented intent.

#### `[x]` T361: T359/T360 review follow-ups (minor)

Surfaced by the Opus review of T359/T360; none blocks them.

- `version next` without `--env` reports `environment "" not found in config` while `version
  current` says `--env is required for …`: return `perenv.ErrEnvRequired` from the resolver when
  `env == ""`, then update the e2e row that pins the current text.
- Cover the unknown `--env` on `release`, and the branch guard on `release`/`changelog` without
  `--dry-run`, in `TestExitCode_EnvSelection_Config` (the `wrapBranchErr` call sites).
- Optionally replace the sentence-completing `ErrEnvNotFound`/`ErrEnvRequired` texts with a typed
  `EnvSelectionError{Env, Strategy}` that owns its message.
- ADR-0068's Consequences should mention that `version current` is covered too.

**Completion note:** `perenv.Resolver.Resolve` returns `ErrEnvRequired` ("--env is required for
<strategy> strategy") for an empty env, so `version next` matches `version current`; the e2e row
now pins that text. `TestExitCode_EnvSelection_Config` gained rows for `release` with an unknown
`--env` and for the guard on `changelog`/`release` without `--dry-run` (they already passed, so
they only pin the `wrapBranchErr` sites). ADR-0068 mentions `version current`. The optional typed
`EnvSelectionError{Env, Strategy}` replaced the sentence-completing `ErrEnvNotFound`/`ErrEnvRequired`
sentinels later (messages unchanged; `app.IsEnvSelection` uses `errors.As`).

#### `[x]` T362: failing-hook panel heading and the B6 nightly flake

Two leftovers of the e2e epic. (1) `heraut changelog` headed every pipeline failure
`Changelog generation failed.`, including a failing `post_bump`/`pre_tag` hook (observed in
T345b4b); the summary is now `changelog failed`, matching `release failed`, and the hooks e2e test
asserts it. (2) The first scheduled forge run failed in B6: the two targets' notes are rendered at
different moments and the footer's `at HH:MM on DATE` differed across a minute boundary; the
comparison now ignores the generation time (`withoutLinks`, covered by an offline test runnable with
`go test -tags e2e_forge -run TestWithoutLinks ./e2e/`). The earlier one-off B8 failure is
unexplained and has not recurred.

#### `[x]` T363: pin the exit code of failing hooks and failed publishes

Spec 01 now lists a non-zero hook command and a failing publish CLI (including the run that skipped
a target after a failed `pre_release`) under code 3, which is what the binary already returned; the
six e2e rows in `hooks_test.go` and `release_flow_test.go` that asserted only "non-zero" now assert
`exitRuntime`. No production change, so no ADR. Also in this change: `.config/heraut.yml` gained a
`subject-max-72` rule (`commits.rules`, `target: header`, ADR-0056), which makes the commit-msg hook
enforce the 72-character limit of `.claude/rules/workflow.md`. Nothing else runs `commit check`
over history, so already-pushed long subjects (e.g. `4346292`) do not affect the next release.

### Phase 61 — GitLab publish driver follow-ups from T335

Two items surfaced while designing T335 (see its completion note in
[`semver-v2-roadmap.md`](semver-v2-roadmap.md)).

#### `[x]` T346: remove the unreachable `UploadAssets` package-registry path

`app.buildTargetPlatforms` sets `LenientAssets = len(Assets) > 0` for every target, so both
drivers always attach assets on `release create` and `UploadAssets` never reaches `gh`/`glab`:
`platforms/gitlab`'s `glab release upload --use-package-registry` call (and GitHub's `gh release
upload` counterpart) is dead code that still misleads (T332 smoke-tested it as "heraut's exact
argv"). Scope to settle first: whether `LenientAssets` and `port.Platform.UploadAssets`/`HasAssets`
go too, which touches the port contract, both drivers, `testutil.MockPlatform`, and
`pipeline/release.go`'s upload step in one commit, per the port-change rule.

**Completion note:** scope agreed with the user: `port.Platform.UploadAssets`, `config.Platform.
LenientAssets` and the strict `platforms.ResolveGlobs` are gone; `HasAssets` stays because it is
live (it drives the publish step's `assets uploaded` sub-result and the `[dry-run] would upload
assets` line, both unchanged). Both drivers now attach assets on `release create` whenever
`cfg.Assets` is non-empty, always leniently via `ResolveGlobsLenient`, which is now the only
resolver. `port.Platform`'s doc comment records why there is no separate upload step (GitHub's
HTTP 422 on uploads to a published release). No user-visible behaviour change, so no ADR — the
user chose a roadmap note over one, despite `testing.md`'s "ADR before dropping a row" rule, since
every dropped row asserted a path production never reached. Retargeted rather than dropped:
the driver glob tests (`TestCreateRelease_Assets_GlobInOneCall`/`_GlobSkipsDirectories`/
`_NoMatch_StillCreates` in both drivers; `_LenientAssets_IncludesFilesInCreate` renamed to
`_Assets_…` without the flag), the strict `ResolveGlobs_MultiplePatterns`/`_SkipsDirectories`
units (now on the lenient resolver), `internal/app`'s `TestBuildTargetPlatforms_TargetOwnAssetsAreLenient`
(previously called the no-op `UploadAssets`, so it could never fail; now asserts on the `gh
release create` argv), `pipeline`'s `TestRun_WithAssets` (asserts one `CreateRelease` call) and
the hooks test, renamed `TestRun_PostReleaseHook_FiresAfterCreateRelease`. Dropped as unreachable
or duplicate: the `gh release upload`/`glab release upload --use-package-registry` argv tests
(`UploadAssets_SingleFile`/`_Glob` in both drivers), the strict no-match error tests (driver
`UploadAssets_GlobNoMatch` ×2, `ResolveGlobs_NoMatches`), the `UploadAssets` no-op tests
(`_LenientGlobs_IsNoop`/`_NoMatch_Warns`/`_WithMatch_IsNoop`), the `UploadAssets` env tests whose
`CreateRelease` twins already exist (`_TokenForwarded`, `_SelfHosted_*`, GitLab `_InCI_NoEnvInjection`),
`ResolveGlobs_SinglePattern`/`_InvalidGlobSyntax` (duplicated by the lenient tests) and
`pipeline`'s `TestRun_UploadAssetsError` (`TestRun_CreateReleaseError` covers the live failure
path). Also fixed Spec 05's `Platform` listing, which still showed `UploadAssets` and T337's
pre-`prerelease` `CreateRelease` signature. ADR-0011/0017's `UploadAssets` mentions are left as
historical record. No deferred items.

#### `[x]` T347: design spike — GitLab publishing over native `net/http` instead of `glab` (needs design)

ADR-0043's P3 deferred the publish transport ("stdlib vs SDK") to its own ADR, and P3 shipped as
config unification only, so the question is still open. Motivation: drop `glab` as a runtime
dependency (`heraut check runtime`, the bundled Docker image), use the same `JOB-TOKEN`/
`PRIVATE-TOKEN` auth as `internal/forge/gitlab`, and gain control `glab` doesn't expose (e.g. a
package-registry version without `/` for per-env tags — `glab` has `--package-name` but no package
version flag). Precedent (ADR-0034, ADR-0035, ADR-0043) favours extending the existing
`internal/forge/gitlab` `net/http` client over adding `gitlab.com/gitlab-org/api/client-go`; the
ADR should still weigh both, plus the GitLab/GitHub asymmetry (`gh` stays) and the scope of
porting create-release, asset links, `Check()`, CI-autologin and self-hosted behaviour along with
their contract tests. Output: an ADR plus a phased task breakdown, no implementation.

**Completion note:** ADR-0069 records the probe and weighs native `net/http`, `client-go`
and staying on `glab`; T364 settled it (client-go). Live probe on
gitlab.com: `glab release create` = tag (unused in heraut), project upload, release, asset links;
the same two REST calls with `PRIVATE-TOKEN` reproduce it, including a stable download URL via
`filepath` and `/` in tags. Two things were unverified and gated the work (answered by T364): whether
`POST /uploads` accepts `CI_JOB_TOKEN` (GitLab's docs do not list it; `glab` uses the same
endpoint, so a port is no worse than today), and whether the current path even autologins in CI
(`glab` documents `GLAB_ENABLE_CI_AUTOLOGIN=true`, which heraut never sets). Correction to the
task text: `platforms/*` and `forge/*` cannot import each other, so the client cannot just extend
`internal/forge/gitlab`. The package-registry motivation is moot since T346. GitHub (`gh`) is left
out of scope. Breakdown below.

#### `[x]` T364: gate — measure `client-go` and probe the CI job token

Decided ADR-0069. Scratch worktree: `client-go` v1.46.0 adds 3.5 MB (19.6 to 23.1 MB stripped,
+18%), five indirect modules and 23 `go.sum` lines. Throwaway CI pipeline in the gitlab.com
sandbox (shared runner): under `CI_JOB_TOKEN`, `POST /uploads`, `GET /user` and `GET /projects/:id`
fail (401/401/404) while Generic Packages `PUT` (201), release create with a slash tag (201) and
release links with `direct_asset_path` (201) work; a `/` in the package version is rejected (400).
`glab` 1.99.0 and 1.121.0 behave identically: with `GLAB_ENABLE_CI_AUTOLOGIN=true` the release is
created and the asset upload then 401s (exit 1); without it, which is what heraut runs, everything
404s. So GitLab CI publishing with assets is broken today, and the port fixes it via Generic
Packages. Sandbox restored to a bare `main` (no releases, tags, packages, pipelines or probe
branch). Untested and carried into T365/T366: the allowed package-version characters beyond `/`,
`Check()` via the Releases list, and `glab` with a PAT in `GITLAB_TOKEN` in CI.

#### `[x]` T365: GitLab publish client on `client-go` (create release, assets, links)

Add `gitlab.com/gitlab-org/api/client-go` and a client inside `platforms/gitlab`. Auth per ADR-0069:
`NewJobClient(CI_JOB_TOKEN)` under CI autologin, `NewClient(token)` otherwise, base URL via
`resolveBaseURL`. Assets go through Generic Packages plus a release link with `direct_asset_path`;
verify the package-version character set first and sanitize `/` (per-env tags); upload before
creating the release so a failure leaves nothing behind. `httptest.Server` contract tests port the
current argv assertions row by row (globs, notes, slash tags, missing project, lenient assets) and
add the sanitizer rows.

**Completion note:** `platforms/gitlab/client.go` adds `Client` (`NewClient(baseURL, token,
jobToken)` over `client-go` v1.46.0, now a direct dependency) with `CreateRelease(project, tag,
notes, files)`. It is not wired in: the driver still shells out to `glab` until T366. Files are
validated first (missing file, duplicate basename: both fail before any request), uploaded one by
one to Generic Packages package `release-assets`, then one release call carries the links
(`link_type: package`, `direct_asset_path: "/<file>"`), so a failed upload leaves no asset-less
release. `packageVersion` replaces only `/` with `-`: a live check against the sandbox accepted
`+`, `.`, `_`, `-` and rejected `/` (resolves the first open item of T364). Contract tests run on
`httptest.Server` (auth header per token kind, request order and bodies, slash and `+` tags,
no-asset release, upload and release failures with `errors.As` on `*gitlab.ErrorResponse`,
1 MB notes, a relative URL root). A live run against gitlab.com created a release with a package
asset on tag `uat/0.0.1+live`; both the raw package link and the `/downloads/` URL returned the
file (200), and the sandbox was restored. Findings carried to T366: `client-go` percent-encodes
`.` as `%2E` in the link `url` (equivalent once decoded, verified); the release call needs the tag
to exist (422 `Ref is not specified` otherwise), which holds because heraut tags and pushes before
publishing, but the message is cryptic if a push were skipped; the lint hook must run under
`mise exec` (the shell's golangci-lint 2.13.1 cannot read go1.27.2 export data). The package
registry now holds assets, so Spec 02/05 wording changes stay with T367.

#### `[x]` T366: swap the GitLab driver onto the client; port `Check()`, CI auth, self-hosted

`platforms/gitlab` stops using `port.Runner`. `Check()` validates with a job-token-reachable call
(Releases list; verify) instead of `glab api`; `inCIAutologin()` selects the job-token client;
self-hosted `base_url` replaces `GITLAB_HOST`. Port the `Check`/self-hosted tests (T215 semantics:
same-host `base_url` as `CI_SERVER_URL`). Touches `app` wiring and the platform constructor
signature in one commit.

**Completion note:** `platforms/gitlab` no longer takes a `port.Runner` (`New(cfg)`; `app` ignores the
runner it still passes to the shared builder signature). Auth is one rule (`credentials()`): under
CI autologin with a `CI_JOB_TOKEN` it sends the job token (`JOB-TOKEN`), otherwise the configured
`token_env` (`PRIVATE-TOKEN`). The user confirmed two choices: same-host CI keeps preferring the job
token over a configured one (the old glab-era ADR-0025 §4 precedence, unchanged), and a CI run with
no `CI_JOB_TOKEN` falls back to the configured token and fails like a local run when that is missing
too. `Check()` validates a personal token with `GET /user` and a job token with the releases list
(`CI_PROJECT_ID`, else the project path; the old code fell back to `/user` with the configured token
when the ID was absent, which a job token cannot do), keeps the old hints, and no longer probes the
`glab` binary. The client gained `VerifyUser` and `VerifyReleasesAccess` (separate commit).
`CreateRelease` keeps lenient glob resolution, drops the notes temp file, and wraps errors as
`gitlab release create: …`. `GITLAB_HOST`, `tokenEnvSlice` and `hostEnv` are gone; self-hosted is the
`base_url`. Tests: the gitlab platform tests moved from `MockRunner` to a stub server row by row (the
glab-missing row is obsolete; the no-project-ID CI row now asserts the project-path fallback; new
rows for the job-token and personal-token headers, the per-env package version, a refused release);
two `app` check tests lost queued `glab --version` responses that the GitLab target no longer
consumes. Lane A: `harness.Repo.FakeGitLab()` is a loopback stand-in for the API that logs
`gitlab [METHOD] [/path]` into the same call log as the fake CLIs, so the "probe every target, then
publish in declared order" assertion survives; the six GitLab scenarios in `release_flow_test.go` use
it (forge `base_url` points at it), plus two new ones: assets uploaded before the linking release,
and a refused release exiting 3. Whole suite checked behind a logging proxy: no test reaches
gitlab.com (one did, `TestCheck_ProjectMissing`, and now uses the stub). Not done here, left for
T367: the binary-only `glab`/`gh` fallback probe in `app/check.go`, `FakeCLI("glab")`, the Dockerfile,
`CLAUDE.md`, the specs and Lane B's own use of `glab`. The CI job-token `Check()` call (releases list)
was unproven when T366 landed, see the live validation below.

Live validation (2026-10-12, gitlab.com sandbox, driver at 3678835): Lane B's GitLab scenarios B1, B2,
B3, B4 (per-env tag with an uploaded asset), B5, B8 and B10 pass (B6, B7, B9 need the GitHub
sandboxes and were skipped). A throwaway pipeline then ran the real linux binary with only
`CI_JOB_TOKEN`: `heraut check runtime` passed (the releases-list check works with a job token) and
`heraut release --set-version` published release `v9.9.9` with two package assets; both
`/-/releases/v9.9.9/downloads/<file>` URLs served the files. The job could not push to the
repository, so it pushed to a local bare remote and the tag was pre-created on the sandbox through
the API; that is a limit of the probe, not of the driver. Finding: Lane B's cleanup removes releases
and tags but not the Generic Packages assets now live in the package registry, so one
`release-assets` package was left behind (removed by hand); see T368.

#### `[x]` T367: drop `glab` from the runtime checks, image and fake-CLI harness

`heraut check runtime` stops requiring `glab` (`internal/app/check.go`), the Dockerfile drops
`GLAB_VERSION`, the Lane A `FakeCLI("glab")` scenarios move to an HTTP stub or are retired, and
Spec 02, Spec 05, CLAUDE.md and the guides lose their `glab` wording. Needs the user's OK before
touching the Dockerfile / CI.

Done. The `heraut check runtime` fallback probes `gh` only (nil config: `gh` is the one required
tool), the Dockerfile drops `GLAB_VERSION`/`glab`/`GLAB_*` env, and the glab fakes and the unused
`testutil.GLab` are gone. The Lane A GitLab scenarios already ran on the loopback stub (T366); the
generic `FakeCLI` harness test now uses a placeholder CLI name. Spec 01/02/03/05/06, CLAUDE.md, README,
the guides and `testing.md` describe the REST transport (token precedence, Generic Packages assets,
`httptest` contract tests); the stale "64 ADRs" count is now 69. Deviation: Lane B's own harness
(`e2e/forgeharness`) still shells out to `glab` to manage sandbox fixtures, so `e2e.yml` keeps
installing it, now with a version pinned in the workflow (Renovate regex retargeted there) instead
of read from the Dockerfile. Replacing that with direct API calls is left to T368. Historical ADRs,
plans and archived roadmaps keep their `glab` wording.

#### `[x]` T368: Lane B and CI validation of the swap

Lane B's GitLab scenarios and a job-token CI run already passed by hand after T366 (see its note), so this task is the repeatable version: teach `e2e/cmd/sweep` and the per-test cleanup to delete the Generic Packages a run created, re-run Lane B for GitLab, and decide whether to keep the CI job as a regression. Original scope: run Lane B's GitLab scenarios (B1–B8, B10) against the sandbox, plus a GitLab CI job (the T364
probe, reworked) against the real swapped driver. Records the observed job-token behaviour in the guide. Advisory workflow
changes need the user's OK.

Done. The GitLab forge helper in `e2e/forgeharness` now deletes the `release-assets` package of a tag
together with its release (idempotent when the release never got created), which covers the
per-test cleanup and `e2e/cmd/sweep` since both go through `DeleteRelease`. Lane B re-run for GitLab:
B1–B5, B8, B9 (no-op) and B10 pass in 91 s and the sandbox ends with no packages, releases or tags
(B6/B7 skipped, no GitHub sandbox). Decision on the CI job: not kept. A GitLab pipeline would need a
runner, a project token and a way to push tags from the job, none of which exist for this repo, and
the job-token path is covered by the header assertions in the unit and loopback tests plus the one
real-pipeline run recorded in T366. The job-token behaviour is written up in the e2e guide.
Deviation: the harness still shells out to `glab`/`gh` to manage sandbox fixtures; that is test
tooling, not a heraut dependency, and rewriting it over HTTP is not worth a task unless `glab`
drift starts to bite.

### Phase 62 — Version branches

#### `[x]` T348: `versioning.branches` "version branch" type — version from the branch name

A real mobile-project workflow: the client fixes the version up front, a `release/7.8.0` branch
is cut, and `feat`/`fix` commits land there for stabilisation without ever changing the version —
the branch *is* the version (GitVersion's "release branch", version read via
`version-in-branch-pattern`; semantic-release has no equivalent). Today this works manually with
`heraut release --set-version 7.8.0` (repeat store builds via `--pre-release rc` or
`--set-build-id`), and T344's design keeps it working even when `release/*` is also declared as a
maintenance glob (no range-derivation error under `--set-version`). This task would automate it as
a third `versioning.branches` entry type: the version comes from the branch name, commits never
bump it, and a re-release goes through `-rc.N` / `+build` instead of colliding. Depends on T344's
`versioning.branches` landing first. Design questions: how an entry declares the type (a `version:
from-branch` field vs. a separate key), how it coexists with maintenance globs on the same
`release/*` namespace, and what a re-release does by default.

**Completion note:** Design and plan: `docs/superpowers/specs/2026-10-13-version-branches-design.md` and
`docs/superpowers/plans/2026-10-13-version-branches-t348.md`. No new config key: a glob entry whose
matched branch ends in `N.N.N` (`release/7.8.0`, `release/v7.8.0`) is a version branch
(`config.DeriveBranchVersion`, `app.BranchVersion`); `N.N` / `N.x` still derive maintenance lines and an
explicit `range:` still wins. The semver resolver gets `SetFixedVersion`: the final, or `-label.N` via the
existing counter, with `Bump: none`; a plain re-release returns `ErrTagExists` with a hint (a
build-metadata tag counts as released), `--pre-release` after the final returns
`ErrPreReleaseRegression`, and a repeat build is `--set-version X --set-build-id N` (`--set-build-id`
still requires `--set-version`; the spec table was corrected). Warnings, never errors: a higher SemVer
release already merged into HEAD, and `--set-version` naming another version than the branch.
`version current` reports the highest tag of the branch version reachable from HEAD. ADR-0065 amended
rather than a new ADR; schema description, sample, Spec 02 and the maintenance-branches guide updated.
Deviations: four existing tests used `release/7.8.0` as the "underivable" example and now use
`release/legacy`; three `MockRunner` tests gained the extra `rev-parse` call of the mismatch check.
Review fixes: commit linting (`commit check --from-latest-tag`) on a fresh version branch ranges from
the highest tag in HEAD's history, a final's previous tag skips pre-releases, and re-cutting the same
rc label needs a new commit (ADR-0064). Not done: a check that commits imply a larger bump than the
branch version; the changelog-only path on a released version branch still ends in the re-release
error (use `--set-version`).

### Phase 63 — CalVer history-aware changelog bounds

#### `[x]` T356: history-aware changelog bounds for CalVer

Follow-up to ADR-0065 (SemVer v2 Phase 3, T352). Under `semver` and `semver-per-env`, changelog
and release-notes bounds now come from each section's own ancestry (`--merged <tag>`) and the
walk lists only tags reachable from `HEAD`. CalVer (`calver`, `calver-per-env`) was left
byte-for-byte unchanged, so a CalVer tag cut on a branch that never merged back still gets a
section and can bound a later one. Apply the same rule when no tag order is set. CalVer's
zero-padded tags (`2026.05.0`) do not parse as SemVer, so the ancestor pool needs its own ordering
(the lenient dotted-integer comparison CalVer already uses) rather than `semver.Compare`. Needs
only a small design note: the generator already takes the order as a function.

Done. `tagOrderFor`/`notesTagOrderFor` now return an order for `calver` and `calver-per-env`, so the
existing T352 machinery applies unchanged: reachable tags only (`--merged HEAD`), per-section ancestry
bounds, and rotation's previous-tag lookup limited to HEAD's history. The order sorts newest first by
`calver.CompareVersions` (the lenient dotted-integer comparison, moved out of `perenv` so both share
it; `perenv` calls it), reading the version through `tag_prefix` for `calver` and the effective
`tag_format` for `calver-per-env`; it keeps every tag (no pre-release) and puts an unreadable tag last.
Behaviour change for CalVer repos: a tag outside HEAD's history no longer gets a section or bounds
one; linear histories are unchanged. The two `ReturnsNil` tests were replaced by ordering tests (the
nil-order argv rows of `TestLatestMatchingTag_Argv`/`TestBuildGenerator_*` stay, nil is still valid).
New real-git test `TestHistoryBounds_RealRepo_CalverUnmergedTagGetsNoSection` (red first). Spec 05
and ADR-0065 (Consequences) updated rather than a new ADR, since ADR-0065 anticipated this.

---

### Archived task detail

### Phase 64 — Version branch follow-ups

#### `[x]` T369: version branch edge cases found in the T348 review

Three rough edges left on `release/N.N.N` branches (Phase 62), none of which blocks the feature:

1. **Changelog-only run on a released version branch** (`heraut changelog --tag`) ends in the
   re-release `ErrTagExists`. A changelog run should not trip the version-exists guard, or it
   should fail with a hint that fits it.
2. **Re-release hint** always suggests `--pre-release`, which is refused once the final exists.
   When a final of the core exists, the hint offers only `--set-version X --set-build-id <id>`.
3. **`version current`** on a version branch with no tag of its version yet errors
   (`errVersionBranchUntagged`). Decide what it reports (the highest merged tag, as
   `commit check` already falls back to, or a clear message) and implement it.

Also document in Spec 04 that `stay_at_v0` does not stop `release/1.0.0` from cutting `v1.0.0`:
the branch name is an explicit choice. Left alone on purpose: the ordering warning not extending
the parallel `wouldBeVersions` slice (nothing reads it), and two comment nits.

**Completion note:** `semver.Resolver.SetAllowReleased` (set by `applyBranchRule` when the run never
tags, i.e. `heraut changelog` without `--tag`) lets a released version branch resolve to its own
version again, with the previous final as the section's lower bound; a run that tags still gets
`ErrTagExists`. The re-release hint now offers only `--set-version X --set-build-id <id>`, since an
rc is refused once the final exists. `CurrentTag` on a version branch with no tag of its version
returns the highest merged tag (pre-releases only with `--include-pre-release`), which made the
`errVersionBranchUntagged` sentinel and `commit check`'s special case redundant, so both were
removed. Spec 04 (rows 12b/12e/12f, error row), the maintenance-branches guide and ADR-0065 updated.
Deviation: `version current` on a fresh version branch reports the base release rather than an
error, a change to what T348 shipped but not to anything released.
Follow-up in the same phase: the ordering warning now keeps `WouldBeVersions` parallel to `Warnings`, and the
`CurrentTag` / `applyBranchRule` comments were brought up to date.

### Phase 65 — Lane B resilience

#### `[x]` T370: retry a Lane B heraut run after a transient `[remote rejected]` push

The forge lane failed on GitHub only, on three separate days (Oct 12 scheduled, Oct 13 manual), with a
different scenario each time: `git push <tag>` answered `! [remote rejected] … (missing necessary
objects)` or `(failed)` while GitLab passed and a rerun went green. The rejection is on the sandbox
side, not heraut's, so the fix belongs in the harness. `forgeharness.Workspace.Run` wraps a heraut
invocation: when the run fails with `[remote rejected]` in its output it rolls the local repository
back to the pre-run HEAD and tag set, deletes the run's remote tags and branch that the failed attempt
left behind, and tries again (three attempts, short backoff). Any other failure, and a run that
succeeds, is returned untouched, so a real regression never hides behind a retry. The forge scenarios
call it instead of `Repo.Run` for the heraut runs that push.

**Completion note:** as designed, in `e2e/forgeharness/retry.go`. The rollback resets to the pre-run HEAD,
deletes the local tags the attempt created, and deletes only the run-id tags and branch that appeared on
the forge during the attempt (compared against a snapshot taken before it). Backoff is 5 s, a package
variable so the offline tests run instantly; those tests drive a fake binary that rejects its first
push (rolled back and retried), rejects every push (three attempts, last output returned) or fails for
another reason (not retried). Used by the release runs of B1–B5 and the mirror scenario; the dry-run,
changelog and expected-failure runs keep `Repo.Run`. Not done: the mid-run failure of a *release* creation
is not retried, only push rejections. Unverified until a real Lane B run hits the flake.

### Phase 66 — heraut notes

#### `[x]` T371: `heraut notes` command

A read-only command that prints the release notes of one tag for any consumer, first an app store
submission: `heraut notes <tag> [--from <tag>] [--format markdown|text] [--template <file>]
[--output <file>]`. By default it prints the changelog's groups and commit lines, without the release
heading and without each commit's hash, author and PR reference; a `notes:` block (template file and
inline `rendering.templates`) reshapes that, and `--format text` converts the Markdown to plain text with a
CommonMark parser. Design: `docs/superpowers/specs/2026-10-13-notes-command-design.md`; plan:
`docs/superpowers/plans/2026-10-13-notes-command.md`.

**Completion note:** as designed (ADR-0070). New: `config.Notes` (a dedicated struct, so strict parsing
rejects `output`/`tag_pattern`), `native.ModeNotes` seeding an empty `release.section` and a lean
`commit.message` as the lowest inline snippets, `native.PlainText` (a goldmark AST walk; goldmark is now a
direct requirement), `app.GenerateNotes`, `pipeline.LinkContext`, `heraut notes`. Two deviations from the
spec: the bound is the previous release reachable from the *requested tag*, not from `HEAD`, and the tag
order depends on whether the requested tag is a pre-release. Left out on purpose: per-store character limits,
locales, a `notes.format` key, named profiles. The default output keeps the changelog's blank-line spacing between
commits (text mode normalises it).
Follow-up fixes of the review minors: a tag must exist as a ref (no `v1.1.0^`) and be a release tag of the
strategy and `--env`, git failures keep their message, an empty range with `--output` writes an empty file, and
text mode keeps ordered lists, item continuations, code blocks and entities.
Review fixes: a failure now shows its cause (no summary-only "notes failed"), a missing `--env` exits with the
configuration code, inline and block HTML survive the text conversion, and a tag or ref named like an option
is never passed to git as a bound.

### Phase 67 — Option-shaped refs

#### `[x]` T372: stop a tag named like an option from reaching git as one

`git tag` refuses a name starting with `-`, but `git update-ref refs/tags/--output=x` or a fetch from a hostile
remote creates one. The T371 review reproduced it: under CalVer an unparsable tag sorts last, becomes the
predecessor of the oldest release, and `git log --output=x..<tag>` wrote a file. `heraut notes` now filters
such refs and rejects them as arguments, but the changelog and release paths (`commitRange`, `listTags` and
the previous-tag helpers in `internal/generators/native`, the `merge-base` and `log` calls in `internal/app` and
`internal/pipeline`) still pass tag names raw. Pass `--end-of-options` (git 2.24+; check the minimum git heraut
supports) or reject `-`-prefixed names once, at the point tags are listed, with a test per call site.

**Completion note:** the second option. `port.TagNames` parses `git tag -l` output and drops names starting with
`-`; the tag listings of the semver, calver and per-env resolvers, the native generator (`listTags`,
`listMergedTags`, `listAncestorTags`) and the app (`globalCurrentTag`, the version-branch and merged-tag
listings, the rotation's `latestMatchingTag`) all go through it, so a hostile ref is never a predecessor, a
bound or a previous tag. The two `git describe` sites (`previousTag`, the no-config `commit check` fallback)
refuse such a result with an error, since describe can return the nearest tag. A Lane A scenario creates the
ref with `git update-ref` under CalVer and checks that `changelog`, `notes` and `version next` write no file
named after it (it failed before the change: `changelog` wrote one). Not done: `--end-of-options` on the
`git log`/`merge-base` calls, which the filtering makes unnecessary for tags that come from a listing.

### Phase 68 — Notes e2e coverage

#### `[x]` T373: Lane A scenarios for the notes range bounds and per-env

T371 shipped with e2e scenarios for formats, `--output` and errors, but the range logic was covered only by
unit and real-repo tests.

**Completion note:** `TestNotes_Bounds` drives the built binary over a final with two release candidates
(the final spans them, a pre-release stops at the previous tag, `--from` spans several builds), a maintenance
line forked from `v1.0.0` (each line sees only its own commits, `--from` outside the tag's history is refused)
and `TestNotes_PerEnv` (the env's previous tag bounds the range, a missing `--env` exits 2, another env's tag
is refused). All assert the exact stdout. No production change. Still unit-only: template precedence, the empty
range notice and forge enrichment.

### Phase 69 — Agent-friendly CLI

Goal: an AI agent driving the `heraut` binary gets structured output, stable error codes and a
built-in usage guide, without scraping text. An MCP server is deliberately out of scope: revisit it
once these land and a client without a shell needs it. Order matters: T374 settles the contract the
others reuse.

#### `[x]` T374: ADR and spec for machine-readable output

Write the ADR (next free number) and the Spec 03 section: a global `--json` flag declared locally on
each command that supports it (not inherited, per T266), one envelope shape (`{"ok": bool, "data": …,
"error": {"code", "message", "hint"}}`), stdout carries only the JSON, warnings move into a
`warnings` array, and the process exit code is unchanged. Decide the `error.code` vocabulary (map from
`internal/exitcode` plus the existing sentinels). No code change beyond a shared `internal/cmd` helper
with its unit tests.

**Completion note:** ADR-0071 and Spec 03 § Machine-readable output. The code vocabulary is the five exit-code
classes (`usage`, `config`, `runtime`, `promotion`, `internal`), with a promotion guard reporting `E001`–`E003`
instead (`app.PromotionGuardID`). `internal/cmd/jsonout.go` `writeJSON(w, data, warnings, err)` prints the
single-line envelope without HTML escaping and returns `err` unchanged, so the exit code is kept; a hint comes
from an error exposing `Hint() string`. Decided: on failure stderr keeps the usual panel (no silent-error
mechanism), and errors raised by cobra before `RunE` are not enveloped. No command uses it yet, so there is no
e2e; T375 adds the first.

#### `[x]` T375: `--json` on `version next` and `version current`

Prints the tag, version, bump kind and, for `next`, the commits that decided it. Lane A e2e asserts the
literal JSON and the exit code for success, "no tags" and a per-env run without `--env`.

**Completion note:** `next` returns `{tag, version, current_tag, bump}` (the last two omitted when empty); the
"commits that decided it" in the task text were left out, since the resolvers do not expose them and the bump
already says what they decided. `current` returns `{tag, version}`; `--bare` is ignored with `--json`. Both
bodies moved into `resolveNext` / `resolveCurrent` (with a shared `loadValidatedConfig`) so the text and JSON
paths share one resolution; warnings go to the envelope in JSON mode. `BumpType.String()` added. Text-mode
output and its git calls are unchanged (`current` still looks up only what it prints).

#### `[x]` T376: `--json` on `check` and `commit verify`

`check config|runtime` returns each finding with its path and hint; `commit verify` returns the
parsed type, scope, breaking flag and the failure reason. e2e: valid and invalid input of each.

**Completion note:** `--json` on bare `check`, `check config`, `check runtime` and `commit verify`. Findings use
the config's own `{path, message, hint}` and a per-check `{section, name, status, detail}` (`ok`/`warn`/`fail`),
collected by `collectRuntime` through `app.RuntimeCheck` without the spinner. Deviation from T374: a failing `check`
sends `data` with `ok:false` so the findings are readable (`writeJSON` now always includes `data`; ADR-0071 and
Spec 03 amended); malformed YAML has no `data`. The runtime e2e does not pin the exit code since `gh` being
installed is machine-dependent.

#### `[x]` T377: `release --dry-run --json` plan

Lists the ordered actions a real run would take (resolved version, files written, commit, tag,
push, publish targets, assets) with nothing executed. This is the review step an agent shows the user
before the real `release`. Depends on T374; check how much the existing `[dry-run]` lines already carry
before adding structure.

**Completion note:** the existing dry-run only prints prose (and a reporter path), so the plan is computed
separately: `Pipeline.Plan()` (`internal/pipeline/plan.go`) resolves the version and returns ordered `PlanStep`s
(`hook`, `changelog`, `commit_changelog`, `tag`, `push_tag`, `notes`, `publish`), rendering hooks through the same
templates and honouring `--no-hooks`, `disable_changelog` and the single/multi-platform notes rule; the
pre-release flag follows the SemVer-strategy gate of a real publish. `release --json` requires `--dry-run`
(Usage error otherwise; a JSON result of a real run is not part of this task). The command body now runs in an
inner closure so every error, including config and resolution ones, is enveloped; the pipeline's own output is
discarded in JSON mode. Not covered: the changelog/notes content itself (the plan names the actions, it does not
render the text).

#### `[x]` T378: fail fast on prompts without a terminal

`heraut init` and `heraut commit create` must exit with a usage error and a hint naming the
non-interactive alternative (flags or `.heraut.yml`) when stdin is not a terminal, never block. Verify
current behaviour first; if it already fails, this task reduces to the test. e2e covers both commands.

**Completion note:** checked first: `commit create` already exited 1 without a terminal (the wizard tests it), but
with no pointer to anything else, and `init` failed late with a bubbletea "could not open TTY" message after an
exit code it never chose. `init` now refuses up front when stdin or stdout is not a terminal and `--defaults` is
absent (Usage, exit 1, message naming `--defaults`, `--overwrite` and the sample), including the "Update it?"
prompt path; `commit create`'s message names `heraut commit verify` and `git commit -m`. The wizard's own TTY
check on stdout is unchanged. Lane A scenarios cover `init` with and without an existing config and `commit create`.

#### `[x]` T379: bundled agent skill and `heraut skill install`

Embed a `SKILL.md` with `//go:embed`: command map, the safe order (`check`, `version next`,
`release --dry-run --json`, then `release` only on the user's approval), exit-code table, config
location, and the `--json` contract. `heraut skill install [--dir <path>]` writes it to
`.claude/skills/heraut/` by default; `heraut skill print` writes it to stdout for other agents. A
test keeps the skill's command list in sync with the cobra tree so it cannot drift. Open question for
the task: whether packslip can ship the file alongside the binary; do not depend on it.

**Completion note:** `internal/skill/SKILL.md` embedded via `//go:embed` (pure leaf package, added to the layer
table), `heraut skill print` and `heraut skill install [--dir .claude/skills] [--force]`; an installed file that
differs needs `--force`, an identical one is reported up to date. ADR-0072 records the decision. The drift test
walks the cobra tree and fails when a runnable command is missing from the skill (checked by removing one).
The skill states the rule that `release` and `changelog --commit/--tag` need the user's approval, the safe
order (`check`, `version next`, `release --dry-run --json`, then `release`), the JSON envelope, exit codes and
the plan steps. packslip: not investigated, the file ships in the binary and nothing depends on it. Not done:
an MCP server (out of scope for the phase), installing for agents other than via `skill print`.

### Phase 81 — GitLab asset read from the descriptor

#### `[x]` T431: the GitLab client reads assets through the open-once helper (NEW-002 for GitLab)

`internal/platforms/gitlab/client.go` opens each asset by path (`os.Open` in `upload`) after the confinement
check, so the symlink swap of NEW-002 still applies there once GitHub is fixed. Switch it to the helper T425
adds in `internal/platforms` (ADR-0077). Kept out of Phase 80 on purpose: that epic does not touch the GitLab
driver. Depends on T425; schedule only with the user's go. Tests: the existing GitLab contract rows keep
passing, plus the swap row from T425 through the GitLab client; then mark NEW-002 fully resolved in
`docs/audit/SECURITY_FINDINGS.md`.

Done 2026-10-27. `Platform.CreateRelease` resolves assets with `platforms.OpenAssets` (closed with
`CloseAssets` on return) and `Client.CreateRelease` takes `[]platforms.Asset`, uploading each `File` under its
`Name`; the client's own `checkAssets` (missing file, duplicate basename) is gone, since `OpenAssets` refuses
both before the client runs. GitLab and GitHub now share one asset path end to end. Tests: the client rows
open their files (`opened` helper), the client's missing-file and duplicate rows moved to the platform (two
files sharing a basename, one file matched twice, both refused before any request), and two new rows: the
swap row through the client (the path becomes a symlink to an outside file after the open; the upload still
carries the checked bytes) and a Unix-only FIFO row behind a 5 s watchdog, which hung on the old driver.
Mutation: reopening by `a.Path` in the client uploads the outside file and fails the swap row. Deviation:
`ResolveGlobsLenient`, `requireInside` and `optionSafe` lost their last caller and were removed with their
tests; the one rule `OpenAssets` did not test yet (a no-match outside the repository only warns) moved to
`assets_test.go`. NEW-002 is marked resolved in `SECURITY_FINDINGS.md`. Lane B not rerun (not asked); B4 and
B6 exercise GitLab uploads.

### Phase 82 — Last open security findings

The two Info items still open in `docs/audit/SECURITY_FINDINGS.md` after T431, scheduled by the user on
2026-10-27.

#### `[x]` T434: no leftover changelog temp file after a crash (NEW-005 residual)

`writeFileAtomic` (`internal/generators/native/generator.go`) writes the changelog to
`.<name>.tmp-*` next to it and renames it over the target. It removes the temp file on every error it sees,
but a process killed between the create and the rename leaves the temp file behind, and a hook that stages
everything (`git add -A`) can then commit it. Proposed fix: before creating its temp file, remove any
`.<name>.tmp-*` sibling, which only an interrupted earlier write can have left (only one heraut run writes a
repository's changelog at a time). Rejected alternative: a temp file outside the directory (for example under
`.git/`), because the rename is atomic only within one filesystem and a worktree's git directory can sit
elsewhere. Tests first: a leftover is removed and the write succeeds; an unrelated file with a similar name
(`<name>.tmp-x`, no leading dot; another target's leftover) is kept. Then mark NEW-005 fully resolved.

Done 2026-10-27, as written (the user weighed the OS temp directory and kept the same-directory file, since a
rename across filesystems would fail in Docker CI and on tmpfs). `writeFileAtomic` calls `removeLeftovers` on
the resolved target's directory before `CreateTemp`: it deletes regular files whose name starts with
`.<name>.tmp-`, best effort (a failure to remove does not stop the write). Exact-case prefix match, so
`.changelog.md.tmp-*` is not touched for `CHANGELOG.md`, even on a case-insensitive filesystem. Tests first:
one row with two leftovers removed and five similar names kept (no leading dot, no dash, another target, other
case, a directory), and one for a symlinked changelog, whose leftovers are named after the target. Three
mutations fail them: no regular-file check, the prefix without its dash, the prefix taken from the link name.
Spec 05 § Atomic write describes the rule, and its stale "mode `0644`" now says an existing file keeps its
mode (T420). NEW-005 is resolved in `SECURITY_FINDINGS.md`.

#### `[x]` T435: decide and apply the rule for operator-chosen output paths (SEC-002)

Four writes take their path from the operator and are not confined to the repository: `heraut notes
--output`, `heraut skill install --dir`, `heraut init`'s output path, and `heraut version sprint bump`
rewriting the config file it was given. A person at the shell can already write anywhere, so the finding is
Info; the case that matters is an agent driving heraut (the bundled skill, ADR-0072) being talked into
`--output ~/.bashrc`. **Starts with a decision for the user**, between: (a) accept and document the risk in
Spec 01 and the skill, no code change; (b) refuse to overwrite an existing file that heraut did not write
(for `notes --output`: an existing file only with `--force`), the paths themselves staying free; (c) confine
every such path to the repository, which breaks installing the skill outside it. Recommendation: (b), since
it stops the overwrite case without breaking a legitimate path. Tests first for whichever is chosen, then
close SEC-002 in `SECURITY_FINDINGS.md`.

**Decision (user, 2026-10-28): (b), narrowed to `notes --output`.** A re-read showed the other three writes
already refuse to replace a file without an explicit choice: `skill install` only writes `<dir>/heraut/SKILL.md`
and refuses a different one without `--force`; `init` asks, or refuses under `--defaults` without
`--overwrite`; `version sprint bump` rewrites only a file that loads as a heraut config with a `versioning:`
block. `notes --output` overwrites anything silently, and the skill lists `notes` as safe to run without
approval. So `notes` gains `--overwrite` (the name `init` uses; `--force` already means something else on
`notes`), refuses an existing path without it (Usage, exit 1), and the skill says an agent asks before
passing `--overwrite`. A small breaking change for scripts that rerun `notes --output` onto the same file.

Done 2026-10-28. `writeNotes` in `internal/cmd/notes.go` opens the file with `O_CREATE|O_EXCL`, or
`O_TRUNC` under `--overwrite`; `fs.ErrExist` becomes a Usage error naming the path and the flag. One open does
the check and the create, so nothing can be planted in between, and a dangling symlink counts as existing
(an `os.Stat` check would have followed it). Tests first: three in `internal/cmd/notes_test.go` (existing
file refused and untouched, `--overwrite` replaces it, dangling symlink refused and its target not created)
and one e2e row (exit 1, file untouched, then `--overwrite` writes it). Three mutations fail them: always
truncate, an `os.Stat` check before a plain open, the refusal mapped to Runtime. Committed as `feat(cmd)!`
with a `BREAKING CHANGE` footer (`stay_at_v0` keeps it a minor bump). The skill's table and rules say an
agent never passes `--overwrite` or `--force` unless the user asked; Spec 03 § notes and the app-store guide
document the flag and the exit code. SEC-002 is resolved in `SECURITY_FINDINGS.md`, which leaves no open
finding. Nothing changed for `skill install`, `init` or `version sprint bump`.

### Phase 83 — Code review follow-ups

A read-only review of the 34 commits of Phases 80–82 (`origin/main..main` on 2026-10-28, run as an Opus
subagent at the user's request) found no critical or high issue. The user chose to fix its four small items
at once (T436) and to schedule the other three, one per session.

#### `[x]` T436: small review fixes (test gap, error wrapping, flag check, spec wording)

Done 2026-10-28. (1) `TestOpenAssets_SwapOfALaterAssetClosesTheEarlierOnes` only checked the open order, so
removing `CloseAssets` from `OpenAssets`' error path still passed: an `afterOpen` hook, beside `afterStat` and
`beforeOpen`, hands the test each opened file, and it asserts the first returns `os.ErrClosed`; removing the
call now fails it. (2) The `notes --output` refusal wraps `fs.ErrExist` (`%w`), pinned with `ErrorIs`. (3)
`--overwrite` without `--output` is a Usage error instead of being ignored. (4) Spec 05's pre-release bullet
no longer says "`--prerelease` is passed" (`gh`'s flag); Spec 03 lists the new usage error.

#### `[x]` T437: `heraut init` keeps the default GitHub token chain

The wizard's only GitHub token choices are `GH_TOKEN` and a custom name (`platformTokenOptions` in
`internal/scaffold/decisions.go`), and it writes the choice as `token_env`. An explicit `token_env` turns off
the chain ADR-0077 introduced (`GH_TOKEN` then `GITHUB_TOKEN`; the enterprise names on GHES), so a config made
by `heraut init` fails in GitHub Actions with only `GITHUB_TOKEN` set, against the ADR's "`GITHUB_TOKEN` alone is
enough on github.com". Make "default chain" (no `token_env`) the wizard's first GitHub option, keep a custom
name possible, and keep an existing config's explicit `token_env` when the wizard edits it. Drop `token_env:
GH_TOKEN` from `docs/heraut.sample.yml` and the GitHub examples in Spec 02 and Spec 05 (a comment can show the
key). Tests first in `internal/scaffold` (generated YAML has no `token_env` for the default; custom and
existing values survive); the GitLab options are unchanged.

Done 2026-10-28. GitHub's token choices are now `default` (shown as "default chain (GH_TOKEN, then
GITHUB_TOKEN)"), `GH_TOKEN`, then `custom`; `default` stores no `token_env` (`finishPlatformToken`), and an
empty existing value pre-selects it, so re-running `init` on a config without `token_env` no longer adds one.
`GH_TOKEN` stays as an explicit choice so an existing explicit value round-trips. Edge case handled: an
existing `token_env` literally named `default` maps to `custom` with that name, never to the chain. Tests
first (`TestTokenSelectOptions_KnownNamesThenCustom`, `TestResolveTokenChoice`, `TestFinishPlatformToken`,
new `TestTokenOptionLabel` and `TestGenerateYAML_GitHubWithoutATokenNameOmitsTokenEnv`, the last a pin since
`omitempty` already drops the key). Three mutations fail them: the sentinel stored as a name, no guard for a
variable named `default`, `GH_TOKEN` first again. Docs: the sample config shows `token_env` commented out
with a note that setting it reads only that variable; Spec 02's and Spec 05's GitHub reference blocks
comment it out, two other Spec 02 examples and the README drop it; Spec 03 § init describes the choice.
Not changed: `testdata/config/valid/*` and the e2e configs, which set `token_env` on purpose to test an
explicit value.

#### `[x]` T438: the preflight sees names GitHub would rewrite into a collision

`matchAssets` refuses two assets with the same basename, but GitHub rewrites some characters on upload
(`#` becomes `.`, recorded in ADR-0077), so `dist/meta#1.json` and `dist/meta.1.json` both pass
`CheckAssetGlobs`; after the tag is pushed the second upload gets 422 `already_exists` and the release fails.
In the GitHub driver's `CheckAssets`, also compare the names after the known rewrites and refuse a collision
before anything is committed. Decide at the start whether to model only the documented `#` rule or a wider
set; do not guess GitHub's full normalisation without evidence (a Lane B probe on the sandbox can settle it,
only with the user's go). GitLab keeps names as given and needs nothing.

Done 2026-10-28. The user chose the probe. Two runs on `bchatard/heraut-testing` uploaded about 60 names to
a draft release each (deleted after; no tag or release left, checked). Findings beyond the task text:
GitHub keeps `+` and `@`, collapses runs of `.`, transliterates letters (`ß` → `ss`, `ø` → `o`), and compares
names **without case** (`Case.txt` then `case.txt` is 422), which the old exact check missed too. Recorded
in an ADR-0077 addendum. `publishedName` (`internal/platforms/github/publishedname.go`, NFD from
`golang.org/x/text`, now a direct dependency, plus a 7-letter table) models it; its test table is the
observed list except `x.` → `default.x`, an outlier left unmodelled. `matchAssets` takes an optional
`NameRule{Forge, Key}`; `CheckAssetGlobsFor` passes one, `CheckAssetGlobs` (GitLab) and `OpenAssets` pass
none, so GitLab and the publish-time check are unchanged. The GitHub driver's `CheckAssets` keys on the
lowercased published name. Tests first: five merge pairs refused (red on the old code), four keep-apart
pairs accepted (`+`, `@`, `-`/`_`, `--`), and a pin that GitLab compares exactly. Five mutations fail them
(no case folding, no dot collapse, `+` renamed, no `ß` entry, the matcher ignoring the rule); two first
attempts were invalid (one hit the doc comment, one did not compile) and were redone. Spec 03 and Spec 05
describe the rule. Not done: a Lane A scenario (the T432 duplicate scenario covers the preflight path).

#### `[x]` T439: bounded GitHub publish requests and draft cleanup on interrupt

`internal/platforms/github/client.go` uses a bare `http.Client` and `context.Background()`: a connection that
stalls after the tag push hangs `heraut release`, and Ctrl-C there skips the delete-draft cleanup, leaving
the draft ADR-0077's failure rule removes. Add a transport-level `ResponseHeaderTimeout` (not a total timeout,
so large uploads still complete) and give the publish a context cancelled on SIGINT/SIGTERM, with the
cleanup DELETE run on a fresh short-lived context. Check how `forge/cli.Run` already handles signals before
adding a handler. The old `gh` path had no bound either, so this is a hardening, not a regression. Tests
first against `httptest` (a server that never sends headers; a cancel during upload still deletes the
draft).

Done 2026-10-28. Finding at the start: `forge/cli.Run` already makes fang cancel `cmd.Context()` on
SIGINT/SIGTERM through `signal.NotifyContext`, held for the whole run, so Go's default exit on Ctrl-C is off
while nothing in heraut read the context: a stalled forge request ignored Ctrl-C entirely (only `git`
children died). The user chose to thread the command's context rather than a GitHub-local signal handler.
`port.Platform.CreateRelease(ctx, …)`; `Pipeline.Run(ctx)` passes it through `releaseFlow` to `publishStep`
(`Plan()` passes `context.Background()`, it runs no step; `ChangelogPipeline.Run()` is unchanged); `heraut
release` passes `cmd.Context()`. GitHub: a cloned default transport with `ResponseHeaderTimeout` 2 min, the
draft delete on `context.WithTimeout(context.WithoutCancel(ctx), 30s)`. GitLab: `gl.WithContext(ctx)` on
the upload and the release call (no new timeout there). Tests first: the pipeline passes its context to
every publish; GitHub: a silent server times out, a cancel mid-upload still deletes the draft, the cleanup
is bounded, a cancelled context sends nothing; GitLab: a cancel mid-upload creates no release; harness:
`Repo.Start`/`Interrupt`/`Wait`/`WaitForOutput` and `HangUploads`; e2e (Unix): SIGINT mid-upload exits
with Runtime after `DELETE`. Six mutations fail them; with the command's context dropped, the e2e
process was still running 30 s after SIGINT, the original bug. Two first mutation attempts did not compile
and were redone. A test stub that never read its request body hung `httptest.Server.Close` and was fixed.
About 145 test call sites of `Run()` and `CreateRelease()` were updated mechanically. Spec 03, Spec 05 and
the failure-recovery guide describe the behaviour. Left for T440: every other network call.

#### `[x]` T440: Ctrl-C during the other network calls

T439 threads the command's context only into publishing. The other HTTP calls still run on their own:
the preflight token checks (`port.Platform.Check()`, `VerifyReleasesAccess` on both forges), PR/MR
enrichment in `internal/forge/{github,gitlab,azure}` (changelog and notes), and `heraut check runtime`.
While fang holds SIGINT, a stall there still ignores Ctrl-C (the enrichment clients have a total timeout,
the checks have none). Thread `cmd.Context()` the same way (`Check(ctx)`, the forge enrichment interface,
`ChangelogPipeline.Run(ctx)`), and decide whether GitLab publishing gets the response-header bound GitHub
has. Tests first, including an e2e interrupt during a stalled check.

Done 2026-11-02. `port.Platform.Check(ctx)`, `port.Forge.Enrich(ctx, …)` and `port.Generator.Generate(ctx,
…)` take the command's context; `Pipeline.Check(ctx)`, `ChangelogPipeline.Run(ctx)`, `app.RuntimeCheck(ctx,
…)` and `app.GenerateNotes(ctx, …)` pass it on, and `heraut release`, `changelog`, `notes` and every form of
`check` (text and `--json`) hand it `cmd.Context()`. `port.Generator.Check()` stays without one: it makes no
request. The user chose to give GitLab publishing the 2-minute response-header bound GitHub has
(`gl.WithHTTPClient` with a cloned default transport). Found on the way: under the default `optional`
policy an interrupted lookup would have degraded, so heraut would have written the changelog without PR
links; `enrichForRelease` now fails when the run's context is done, under every policy, with "remote
enrichment: …" rather than the `required` wording (Spec 02 says so). The e2e GitHub stand-in's
`HangUploads()` became `Hang(kind)` (uploads, release lists, GraphQL). Tests first for each layer: the three
forge clients (GitLab REST and GraphQL, including its second query), both publish clients' checks, the GitLab
bound, the native generator in every mode (`--regenerate` included), both pipelines, the rotating changelog,
`heraut notes`; e2e (Unix): SIGINT during the four forms of `heraut check`, `heraut release`'s preflight, and
the lookups of `heraut changelog` (no file written) and `heraut notes`. 53 mutations each fail a test. The
first batch ran under `timeout`, which macOS lacks, so every run "failed" with command not found and proved
nothing; redone with `go test -timeout`, the mutations exposed two gaps, since covered (the `--regenerate`
path and GitLab's merge-request query), and one pattern that had hit `CreateRelease` instead of
`ListReleases`. About 190 test call
sites were updated mechanically. Specs 02, 03 and 05, the failure-recovery guide and the coding rule describe
the behaviour.

### Phase 84 — Azure DevOps enrichment fixes

A check of the Azure DevOps forge on 2026-10-31, asked for by the user after Phases 80–83 (which did not
touch it), found that identity detection from the git origin, which Spec 02 promises for `dev.azure.com`,
does not work, plus two smaller gaps. The user asked for all three in one session.

#### `[x]` T441: detect Azure DevOps from its git origin URLs

`parseGitOrigin` matches only a bare `https://dev.azure.com/...` origin, and even then keeps
`org/project/_git/repo` as the project with an empty repository, so links read `…/_git/repo/_git//commit/…`
and enrichment fails with "Repository is empty". The clone URL Azure shows (`https://org@dev.azure.com/…`),
the SSH form (`git@ssh.dev.azure.com:v3/org/project/repo`) and the legacy `org.visualstudio.com` host are not
detected at all. Recognise all four, split project and repository (at `_git`, or the SSH `v3/` layout), and
give the legacy host its own base URL (`https://org.visualstudio.com`) like the CI path does. The wizard's
`DetectForWizard` uses the same parser. Table tests first.

Done 2026-11-01. `parseGitOrigin` returns the repository too, and `azurePath` splits an Azure path:
`[org/][DefaultCollection/]project/_git/repo`, `[org/]_git/repo` (the repository named after its project)
and SSH `v3/org/project/repo`, with segments unescaped as the CI variables are. Both resolution paths
(no `forges:` block, and an explicit entry) now fill `repository` from the origin. Deviation: the legacy
`org.visualstudio.com` and `vs-ssh.visualstudio.com` origins resolve to `https://dev.azure.com` with
`project: org/project`, not to their own host, so an origin identity has the same shape as a hand-written
`forges:` entry (`dev.azure.com` serves legacy organizations too). Credentials in the origin's user part
(`https://org@…`, `https://x-access-token:…@github.com/…`) are now ignored for every host, which the Azure
clone URL needs and which also lets a CI checkout's GitHub origin be detected. An unknown layout on an Azure
host is not detected rather than half-filled. Table tests in `resolve_test.go`; four mutations (no user-part
strip, no `DefaultCollection` drop, no unescape, explicit entries ignoring the origin repository) each fail
them. Spec 02 § identity resolution lists the forms. Left: a project or repository name with a space keeps
the space in links, as with the CI variables (not changed here).

#### `[x]` T442: count "approved with suggestions" as an Azure approval

Azure votes 10 for approved and 5 for approved with suggestions; the enrichment counts only 10, so those
reviewers are missing from the approvers. Count both.

Done 2026-11-01. A reviewer counts as an approver from vote 5 up (`voteApprovedWithSuggestions`); 0 and the
negative votes still do not. A table of all five votes pins it, and thresholds of 10 and 0 each fail it.
Spec 05 keeps describing approvers as best-effort without naming votes, so no doc change.

#### `[x]` T443: split large Azure pull-request queries

`pullrequestquery` sends every commit SHA of the release in one POST, while the GitHub client splits its
batched queries into chunks. Split the Azure query too, and merge the results.

Done 2026-11-01. `enrichPRs` sends at most `prQueryChunkSize` (100) SHAs per `pullrequestquery` and merges
the results; a failed chunk fails the enrichment, named by its index, so the `remote_metadata` policy
applies as before. Azure documents no limit, so 100 is a precaution (GitHub's GraphQL chunk is 50), and it
also keeps each request well inside the 30 s client timeout. Tests: 201 SHAs make three requests of at most
100, asked in order, all merged; a 500 on the second chunk fails. Three mutations (error ignored, chunk one
too large, results not merged) each fail them. Spec 05's cost note updated; ADR-0038's table is history
and left as is.

#### `[x]` T444: an explicit Azure entry in Azure Pipelines repeats the organization

Found during T441. Spec 02 documents an explicit Azure entry as `project: organization/project`, but in
Azure Pipelines (no `base_url`) the host comes from `SYSTEM_COLLECTIONURI`, which already ends with the
organization (`https://dev.azure.com/myorg`), so links and the pull-request query read
`dev.azure.com/myorg/myorg/myproject/…` and enrichment fails. `TestResolve_ExplicitAzureForgeRepositoryFallsBackToCI`
has this shape but asserts only the repository. Compose host and project so the organization appears once.

Done 2026-11-01. `detectCIForge` now splits `SYSTEM_COLLECTIONURI` (`azureCollection`) into the shape
ADR-0035 and Spec 02 already give an Azure entry: a host without the organization and
`project: organization/project`. The CI path had drifted from it by keeping the organization in the host
(the earlier C2 fix), which was safe only while CI filled both fields. The organization is the URI's last
path segment, which also covers an Azure DevOps Server collection, else the legacy `org.visualstudio.com`
subdomain. Deviation: in Azure Pipelines on a legacy organization, links now point at `dev.azure.com`
instead of `org.visualstudio.com`, as T441 does for git origins; both serve the same organization. The two
tests that pinned the old CI split now assert the new one (same invariant, the organization once), and
`TestEndpoint_NoDuplicateOrganization`'s legacy row expects `dev.azure.com`. New: an explicit entry in
Azure Pipelines (project set, `base_url` set, nothing set), Azure DevOps Server, and a URI without team
project (project left empty, not `myorg/`). Four mutations (the old split, no legacy host, the organization
kept in the host, no empty-project guard) each fail them. Spec 02 § identity resolution describes the split.

### Phase 85 — Confirm major bumps (`versioning.bump.confirm_major`)

The design pass T304 asked for, held with the user on 2026-11-02 and recorded in
[ADR-0078](../adr/0078-confirm-major-bumps.md): an opt-in `versioning.bump.confirm_major` under which an
automatic major bump is refused until the run is repeated with `--allow-major`, at every major version.
The user chose to build it, `heraut version next` to preview with a warning rather than fail, and the
Config exit code (2) for the refusal.

#### `[x]` T445: the setting, and the resolver's unconfirmed-major mark

`versioning.bump.confirm_major` (bool, default `false`) in `config.go`, `schema.json` and
`docs/heraut.sample.yml`, with valid and invalid fixtures. In `bumpAfterHold`, after the `stay_at_v0` hold:
when the setting is on, `--allow-major` was not passed and the bump is still `major`, mark the result as an
unconfirmed major and keep the commits that forced it (reuse `majorCommits`). `versioning.Result` carries the
mark; it reaches `semver-per-env`'s `bump: auto` environments the way the hold's warnings do (the pointer
`app.NewResolver` keeps). Tests first: `semver` auto, `0.x` → `1.0.0` with the setting alone, the hold
winning at v0 with both on, `--allow-major`, `--set-version` and `bump.mode: manual` unaffected, an override
yielding `major`, opening a pre-release series on a new major, a `semver-per-env` auto environment, a
promote environment unaffected, a version branch keeping its out-of-range error.

Done 2026-11-02. `BumpConfig.ConfirmMajor` with a nil-safe `Versioning.ConfirmMajor()`; `bumpAfterHold` now
returns early on `--allow-major`, applies the hold, then records `commitsAtLevel(…, BumpMajor)` when the bump
is still major and the setting is on. The mark is `versioning.Result.UnconfirmedMajor []string`, the subjects
of every forcing commit (non-empty exactly when there is something to confirm, since a major always has a
commit at that level; the commands will cap the list at five). `(*semver.Resolver).UnconfirmedMajor()`
exposes it, a shared `reset()` clears it with the warnings on entry to `Resolve` and `BumpAuto`, and
`app.warningResolver` copies it onto the result for `semver` and `semver-per-env` alike, the hold's path.
Schema, sample (which already describes the refusal T446 adds), a valid fixture and an invalid one (a
non-boolean value). Tests first, every row the task lists; 11 mutations each fail a test, a no-op control
survives. Until T446 the setting is read but nothing refuses on it.

#### `[x]` T446: refuse in release and changelog, preview in version next

`heraut release` and `heraut changelog` refuse a marked result in their "Resolve version" step, before any
hook, write, commit or tag, `--dry-run` and `--json` included, with a sentinel error mapped to the Config
code (2): the would-be tag, up to five forcing commits, and the `--allow-major` hint. `heraut version next`
prints the tag, exits 0 and warns on stderr. Tests first, unit and e2e (exit code, nothing written or
tagged, the dry run refusing, `version next` stdout unchanged). Specs 02, 03 and 04 describe the setting
and the refusal.

Done 2026-11-02. `versioning.Result` gained `MajorConfirmationError()` (wrapping the new
`versioning.ErrMajorNotConfirmed`) and `MajorConfirmationWarning()`, one place for both texts and the
five-commit cap. Both pipelines' "Resolve version" steps and `Pipeline.Plan()` (`--json`) return the error,
so nothing after them runs, in a dry run too; `app.IsMajorNotConfirmed` lets `wrapRunErr` map it to Config
(2), and the JSON `error.code` follows as `config`. `version next` appends the warning to its warnings
(stderr, or `warnings` in `--json`). Beyond the task: the `--allow-major` help text of the three commands now
names `confirm_major`, Spec 01's exit-code table lists the refusal, and the bundled agent skill tells an
agent never to pass `--allow-major` unless the user asked for a major in the conversation, since that is
the confirmation the setting waits for. Tests first: result messages, both pipelines and the plan (no hook,
git call or generation), the Config code on `release --dry-run`, `release --dry-run --json` and `changelog
--dry-run`, `--allow-major`, `version next` text and JSON; e2e: `release`, `release --dry-run`, `changelog
--tag` and `changelog --dry-run` exit 2 with nothing tagged, written or published, `--allow-major` tags
`v2.0.0`, `version next` prints it. 12 mutations each fail a test (one first try did not compile and was
redone), a no-op control survives.

### Phase 86 — Push options for the release pushes (`git.push_options`)

Decided with the user on 2026-11-03 and recorded in [ADR-0079](../adr/0079-push-options.md). A
top-level `git.push_options` block has two lists, `commit` and `tag`, each passed to its own push as
`--push-option=<value>`, so a GitLab project can skip the `chore(release)` commit's pipeline
(`ci.skip`) and keep the tag's. Environments can override each list. Free-form git arguments and a
CLI flag were ruled out.

#### `[x]` T447: the setting, its validation and the per-environment resolution

`Config.Git` (`git.push_options.commit`, `git.push_options.tag`, both `[]string`) and the same block
under `environments.<name>.git`, in `config.go`, `schema.json` and `docs/heraut.sample.yml`.
Validation is a config error, with a path and a hint, for:
- an empty value, a newline (`\n`, `\r`) or a NUL in either list;
- a `git` block under an environment of a non-per-env strategy, which is already covered by the
  existing rule.

A nil-safe resolver returns the effective lists for an environment, each sub-field resolved on
its own: absent inherits the root, present replaces it, `[]` clears it. That means the decoder has
to tell absent apart from `[]`. Tests first:
- **Valid fixtures:** root only, environment override, and environment `[]` clearing a root value.
- **Invalid fixtures:** empty value, newline, not a list.
- **Resolver rows:** root only; an environment overriding only `commit` while `tag` inherits; `[]`
  clearing; no `git` block at all.

Done 2026-11-03. `Config.Git` and `Environment.Git` are both `*Git{PushOptions *PushOptions}`, and
`PushOptions` holds two plain `[]string`. yaml.v3 decodes an absent list as nil and `[]` as an empty
non-nil slice, which is the distinction the override needs, so no pointer-to-slice was required (a
loader test pins it). `(*Config).PushOptions(env)` is nil-safe: it starts from the root lists and
replaces each one the environment sets, including with `[]`. An empty or unknown `env` yields the
root lists. `validate_git.go` reports an empty value, a line break (`\n` or `\r`) or a NUL at
`git.push_options.<list>[i]` and `environments.<name>.git.push_options.<list>[i]`, each with a hint.
The schema adds `git`, the `Git` and `PushOptions` definitions and `Environment.git`, with the
pattern `^[^\n\r\x00]+$`. That pattern also rejects an empty value, so the schema has no
`minLength` (a surviving mutant showed it was redundant). Fixtures:
- valid `push-options.yml` (root lists, `staging` clearing `tag`, `prod` clearing `commit`);
- invalid `push_options_empty_value.yml` and `push_options_newline.yml` (schema and validator);
- invalid `push_options_not_a_list.yml` (schema and loader).

The sample documents the root block and the environment override. Tests first: the strict-loader
test, 10 resolver rows plus a nil config, 4 validation rows, an environment path, values that pass
(a leading `-`, spaces), and the fixture tables. 13 mutations each fail a test once the missing
`tag: []` row was added, and a no-op control survives. Spec 02 is left for T448 with the rest of the
docs. Until T448 the setting is read but no push uses it.

#### `[x]` T448: pass the options to both pushes, in dry runs and plans too

- **Pipeline:**
  - `gitHelper.commitChangelog` and `pushTag` take the options and run
    `git push --push-option=<v>… origin HEAD` and `git push --push-option=<v>… origin <tag>`.
  - Both the release and the changelog pipelines pass the effective lists for the selected
    environment.
  - `--no-push` passes none, because nothing is pushed.
- **Dry run:** the `[dry-run]` push lines name the options.
- **JSON plan:** the `commit_changelog` and `push_tag` steps gain `push_options`, omitted when
  empty.

Tests first:
- MockRunner contract tests asserting the exact push arguments: none, one, several (in order), and a
  value starting with `-`. Commit and tag get different lists.
- Both pipelines, with an environment override.
- The dry-run lines and the plan.
- e2e (Lane A), using a local bare remote with `receive.advertisePushOptions` on:
  - the options reach the server, which a `pre-receive` hook records from `GIT_PUSH_OPTION_*`;
  - a remote without the capability makes the push fail with git's error, wrapped, and the run
    stops there.

Docs: Spec 02 (the block and the override row), Spec 03 (the push steps of `release` and
`changelog`), and the failure-recovery guide (an unsupported option: drop it and retry). The
GitHub wording waits for T449.

Done 2026-11-03.
- **Git calls.** `gitHelper.commitChangelog` and `pushTag` take the options. A shared `pushArgs`
  builds `push --push-option=<v>… origin <ref>`, one argument per value.
- **Pipelines.** `pipeline.Config` and `ChangelogConfig` gained `CommitPushOptions` and
  `TagPushOptions`, which the app layer fills from `cfg.PushOptions(env)` in both builders.
- **Dry run and plan.** `withPushOptions` appends ` (--push-option=a --push-option=b)` to the six
  push lines: the reporter's `would commit and push` and `would push <tag>`, and the plain
  `would generate changelog → commit → push`, `would commit → push` and `would tag <tag> and
  push`. `PlanStep.PushOptions` (`push_options`, omitted when empty) is set on `commit_changelog`
  and `push_tag` only.
- **`--no-push`** is unchanged: no push step, so no options. The plain no-push lines don't show
  them either.
- **Tests first:**
  - git-helper tables: none, `[]`, one, several in order, a leading `-`, no push, and a refused
    push wrapped with `errors.Is`;
  - both pipelines with different commit and tag lists, `--no-push`, the plain and reporter
    dry-run lines of both pipelines, the plan;
  - an app-layer test showing an environment's `commit: []` reaches both pipeline configs while
    `tag` inherits.
- **e2e (Lane A).** `harness.RecordPushOptions` turns on `receive.advertisePushOptions` and
  installs a `pre-receive` hook that logs `GIT_PUSH_OPTION_*` per push, read back by
  `PushOptions()` (its own harness tests). Scenarios:
  - `changelog` and `release` send each list on its own push;
  - a per-env `commit: []` clears that list and the tag list is inherited;
  - the dry run shows the options and pushes nothing;
  - the `--json` plan lists them;
  - a remote without the capability fails the commit push with exit 3, leaving no tag and an
    untouched remote;
  - an empty value is exit 2 with nothing committed.
- **Mutations.** 23 mutations each fail a test, and a no-op control survives.
- **Docs.** Spec 02 gains a `git` section, the top-level row, the environment row and the override
  row. Spec 03 names the options in the push steps of `release` and `changelog` and in the
  `--json` field list. The agent skill's plan section mentions `push_options`. The
  failure-recovery guide covers a refused option in states A and B. GitHub is still not
  mentioned, pending T449 (since done).

#### `[x]` T449: confirm GitHub and GitLab behaviour in the sandboxes (Lane B)

Runs only on the user's go, against `bchatard/heraut-testing` on both forges:
- **GitLab:** `commit: ["ci.skip"]` skips the commit's pipeline, and the tag's pipeline still runs.
- **github.com:** check whether it accepts push options (or refuses the push).
- **GitHub:** check whether `[skip ci]` in `commit_message` also skips a tag-push workflow.

Record the results in Spec 02 and the sample. If github.com refuses push options, `heraut check
config` should warn when the block is set and the only forge is GitHub; that would be a follow-up
task, not part of T449.

Done 2026-11-04, by hand with the built binary (`heraut changelog --commit --tag --offline`), not
as an `e2e_forge` scenario: the outcome is a CI pipeline, which the Lane B harness does not read.
The user approved a dedicated private pair, `bchatard/heraut-testing-push-options` on both forges,
so the `.gitlab-ci.yml` and workflow it needs stay out of `heraut-testing`. Results:
- **gitlab.com, `commit: ["ci.skip"]`:** the release commit's pipeline is created as `skipped`, and
  the tag's pipeline runs. ADR-0079's use case holds.
- **gitlab.com, `[skip ci]` in `commit_message`:** both pipelines are skipped, as the ADR says.
- **github.com, `commit: ["ci.skip"]`:** the push is accepted and the option ignored; both
  workflows run. github.com does not refuse push options, so the `check config` warning is not
  needed and no follow-up task is added.
- **github.com, `[skip ci]` in `commit_message`:** the branch and tag workflow runs are both
  skipped, for an annotated tag and for a lightweight one.

Spec 02 gains a table of the four outcomes, and the sample says github.com ignores push options.
While testing, a global `tag.gpgsign=true` turned `tag_type: lightweight` into a signed tag; that is
git's doing, not heraut's, so the lightweight case was run with the setting off.

### Phase 87 — Skip only the release commit's workflow on GitHub (docs)

Split out of Phase 86 on 2026-11-04. Push options do nothing on github.com (T449), so a GitHub
project that wants the tag's workflow but not the release commit's has to filter in the workflow.
This phase documents how.

#### `[x]` T450: document skipping only the release commit's workflow on GitHub

Added with the user on 2026-11-04, after T449 showed github.com ignores push options and `[skip ci]`
skips the tag's run too. GitHub can only do it in the workflow, so this is a docs task in Spec 02's
`git` section, next to the T449 table, plus a pointer in the sample:
- **`paths-ignore: [CHANGELOG.md]` on the branch trigger**, with `tags` alongside. Path filters are
  not applied to tag pushes, so the tag's run still starts. It relies on the feature commits being
  pushed before heraut runs, and on `changelog.output` being the only file the release commit
  touches.
- **A job condition** on the commit message prefix (`chore(release):` or whatever
  `commit_message` sets). The run still appears, with skipped jobs.

Check both on a private GitHub sandbox before writing them down, as T449 did. That sandbox run
needs the user's go.

Done 2026-11-04 on a private sandbox, `bchatard/heraut-testing-workflow-skip`, with three workflows
and one `heraut changelog --commit --tag --offline`:
- **`paths-ignore: [CHANGELOG.md]`:** no run for the release commit; the tag's run starts.
- **`if: !startsWith(head_commit.message, 'chore(release):')`:** skips the tag's run too, because a
  tag push's `head_commit` is the release commit. Not documented as is.
- **The same condition with `github.ref_type == 'tag' ||` in front:** the release commit's run is
  skipped, the tag's runs. This is the form Spec 02 shows.

Spec 02's `git` section shows both patterns and their limits: the path filter needs the feature
commits pushed beforehand, and the condition must match `commit_message`'s prefix. The sample
points to it.

### Phase 88 — One enrichment forge for every target: check and docs

Found with the user on 2026-11-04 while checking how a release with several `release.targets` is
enriched. Every target's notes are regenerated with its own link context (ADR-0021), but the
PR/MR data comes from one forge, `commits.enrichment_forge` (`internal/app/pipeline.go`,
`native.WithForge`). That is the intended behaviour; the check that enforces it and the spec that
describes it each have a gap.

#### `[x]` T451: require `commits.enrichment_forge` with several forges, even without a `commits:` block

Spec 02 says `enrichment_forge` is required when more than one forge is configured, and
`validate_forges.go` enforces it, but only inside `if cfg.Commits != nil`. With two `forges:`
entries and no `commits:` block, the config passes and `forge.Resolve` silently enriches from the
first entry (`EnrichmentIndex` 0). Move the check out so it runs without the block. Tests first: a
fixture with two forges and no `commits:` block is a config error on `commits.enrichment_forge`,
and the existing cases keep their results. If `schema.json` can express it, keep it in step.

Done 2026-11-04. Reproduced first with the built binary: two forges and no `commits:` block gave
`✓ config: ok`, and adding `commits: {enrichment_policy: optional}` turned the same file into the
error. The `enrichment_forge` switch in `validate_forges.go` now runs after the `commits` block,
reading an empty name when the block is absent; the policy check stays inside it.
- **Schema.** `schema.json` had no rule for this at all, with or without the block. A root `allOf`
  entry now says: when `forges` has two items or more, `commits` and `commits.enrichment_forge`
  are required.
- **Tests first.** A unit row with no `commits:` block (and a single-forge control), plus two
  invalid fixtures, `enrichment_forge_missing.yml` (block present) and
  `enrichment_forge_missing_no_commits.yml`, in both the validator and the schema fixture tables.
- **Mutations.** 7 mutants (the guard put back, `> 1` → `> 2`, the unknown-forge case dropped, each
  half of the schema rule removed, `minItems` 3 and 1) each fail a test; a no-op control survives.

No user-visible change for valid configs; a config that relied on the first forge being picked
silently now gets the error and its hint.

#### `[x]` T452: say that one forge enriches every target, and fix Spec 05's link paragraph

- **Spec 05 § Per-platform link resolution** (`docs/specs/05-generators-and-platforms.md`) says
  each target's link context makes "commit/PR/MR links resolve to the correct host". Only the
  commit and compare links do: a PR/MR link is the enrichment forge's absolute URL, so a GitHub
  target enriched from GitLab links `!12` to the GitLab MR. The same paragraph says a
  single-platform release passes `nil`; the code passes that platform's own context
  (`singlePlatformLinkContext`), and `nil` only when no platform is configured.
- **Spec 02 § `commits.enrichment_forge`** gains one line: the PR/MR numbers, links, `@handles` and
  New Contributors in every target's notes come from that one forge.

Done 2026-11-04.
- **Spec 05.** The paragraph now says the per-target context drives the commit and compare links.
  A single-platform release passes its platform's context too, and the CI job's own context wins
  when the job runs on that platform's type. `nil` is passed only with no platform configured.
- **The enrichment forge.** A second paragraph says the PR/MR data comes from
  `commits.enrichment_forge` for every target: the reference links to that forge's URL, and the
  `@handles` and New Contributors come from it. It gives the GitLab-mirrored-to-GitHub example.
- **Spec 02.** The `commits.enrichment_forge` reference says the field is required with more than
  one forge, with or without a `commits:` block (T451). It adds that the one forge enriches every
  target's notes, pointing to Spec 05.

No ADR change. ADR-0021 predates the native generator: it describes git-cliff and cocogitto
building every link, PR/MR links included, from each platform's context, which was true then.
ADR-0043 made `commits.enrichment_forge` the single source of PR/MR data, and the PR/MR URL now
comes from that forge's API, but no ADR states that consequence for multi-target notes. The specs
now do. The ADR trail says it too since the ADR-0021 addendum of 2026-11-05.

---

### Phase 89 — User documentation

heraut's docs are written for contributors and agents; a user who lands on the repo has no path that
avoids the specs. This phase adds user docs (a shorter README, `docs/README.md` as the user home,
Getting started, CI and situation guides, concepts, a reference generated from cobra and `schema.json`)
and a `CONTRIBUTING.md` front door for contributors, without moving the specs, ADRs or roadmap.
28 tasks, so the breakdown and live `[ ] / [x]` status live in a dedicated roadmap:

→ **[User Documentation Roadmap](user-docs-roadmap.md)** — T453+

---

### Phase 90 — CI checkout pitfalls and `init --defaults`

Found on 2026-11-06 while writing the CI guides (T457, T458) and Getting started (T456) against the
built binary. Each is a CI default that makes `heraut release` fail late, or a default that doesn't
match the repository. Today the guides work around them. Each task changes behaviour, so the spec
is updated first. When a task lands, simplify the guide that works around it.

#### `[x]` T481: fail early in a shallow clone instead of resolving the first version again

`actions/checkout` fetches one commit and no tags by default, and GitLab clones with a limited
depth. heraut then sees no release tag, resolves `initial_version` (`v0.1.0` while `v0.1.0`
exists), writes and commits the changelog, and only fails at the tag push. ADR-0065 names this
risk but nothing detects it. Proposal: before resolving, run `git rev-parse
--is-shallow-repository`. When it prints `true`, `release`, `changelog` and `version next` stop
with a config/runtime error whose hint names `fetch-depth: 0` and `GIT_DEPTH: "0"`.
`heraut check runtime` reports it too. Open points to settle in Spec 03 (and Spec 04 § resolution) before coding:
- error or warning;
- which commands it covers;
- whether `--set-version` (ADR-0073), which needs no history, is exempt;
- the exit code.

Tests first: a contract row on the new git call, and an e2e Lane A scenario cloning with
`--depth 1`. Then drop the shallow rows from the guides' failure tables, or reword them to the new
message.

Done 2026-11-06. The open points were settled with the user:
- **Refusals.** `release` and `changelog` refuse a shallow clone with the Runtime code (3), right
  after config validation, so before the version is resolved. That holds with `--dry-run` and with
  `--set-version`, since the changelog still reads the history.
- **Warnings.** `version next` and `version current` answer with a warning on stderr (in `--json`,
  in `warnings`); stdout stays the tag.
- **check runtime.** It gains a `history` row in the Git section that fails on a shallow clone.
- **Code.** `app.CheckFullHistory` and `app.ShallowCloneWarning` (`internal/app/checkout.go`) both
  run `git rev-parse --is-shallow-repository`. When git cannot answer they pass: the run's other
  git calls report a broken repository. That also kept every FakeBin `git` script in the cmd tests
  unchanged.
- **T482's exit code.** By the same reasoning, the detached-HEAD refusal of T482 moved from 2 to 3.
  Both refusals are an `app.CheckoutError`, and `wrapBuildErr` (`internal/cmd/exit.go`) maps it to
  the Runtime code while every other pipeline build error stays a configuration error.
- **Specs.** Spec 03 (release step 1, changelog, version next and current, check runtime) and
  Spec 01's exit-code table say so.
- **Tests first.** Unit rows for both functions and the history row, and the 21 runtime-check
  queues gained the new call. e2e Lane A makes the harness repo shallow with
  `git fetch --depth=1 origin`, then checks:
  - four refused writes, each leaving the repo and the remote untouched;
  - the warnings of both version commands, in text and JSON;
  - `check runtime` failing;
  - `git fetch --unshallow --tags` fixing it.
- **Mutations.** 13 mutants each fail a test; a no-op control survives.
- **The real bug, with the built binary.** On a `git clone --depth 1`, `version next` warns and
  prints `v0.1.0` while `v0.1.0` exists. After the unshallow it prints `v0.1.1`.
- **Guides.** Both CI guides now describe the refusal and its message instead of the late
  tag-push failure.

#### `[x]` T482: push the changelog commit to the CI branch from a detached HEAD

GitLab CI checks out the commit, not the branch. `git push origin HEAD` (`commitChangelog`,
`internal/pipeline/git.go`) then fails with "The destination you provided is not a full refname",
after the commit was made. `branch.CurrentBranch` already falls back to `CI_COMMIT_BRANCH`,
`GITHUB_REF_NAME` and Azure's source branch on a detached HEAD. The push could use it:
`git push origin HEAD:refs/heads/<branch>`. Without a branch (a detached HEAD with no CI variable),
fail before the commit with a hint, not after it. Spec 03 (the release and changelog push steps)
and Spec 02 (`git.push_options.commit`) state the refspec. Tests first:
- MockRunner rows for the refspec on a detached HEAD;
- a row where the branch is checked out (unchanged `HEAD`);
- a row with no branch at all.

Then drop `git checkout -B "$CI_COMMIT_BRANCH"` from `docs/guides/gitlab-ci.md`. Also check
whether a tag pipeline (no `CI_COMMIT_BRANCH`) needs its own message.

Done 2026-11-06.
- **Where the lookup runs.** `internal/app` works out the branch when it builds the pipeline
  (`commitPushBranch`, `push_branch.go`), and the pipeline gets it as `CommitPushBranch`. Doing it
  in `commitChangelog` would have added a git call to every commit path in the 224 FIFO-queued
  pipeline tests. It runs only when the run commits and pushes: `release` with a changelog not
  disabled for the env, and `changelog --commit`/`--tag` without `--no-push`. So it also stops a
  `--dry-run` before anything is written.
- **Detecting a detached HEAD.** `git symbolic-ref -q --short HEAD` is used, not
  `rev-parse --abbrev-ref`: a cmd test showed `rev-parse` fails on a branch with no commits yet.
- **The branch.** The branch comes from the new `branch.CIBranch()`, extracted from
  `CurrentBranch` (same variables: `CI_COMMIT_BRANCH`, `GITHUB_REF_NAME` on a branch ref, Azure's
  `refs/heads/`). It must exist as `refs/remotes/origin/<branch>`. That keeps heraut from creating
  a branch on the remote: a GitHub pull request's `12/merge` ref, say.
- **Errors.** With no CI branch, or one that wasn't fetched, the run stops with exit 2, since
  `BuildPipeline` errors map to the configuration code. The hint names `git checkout -B`. A tag or
  merge request pipeline gets the "no CI branch variable" message, so it needed no message of its
  own.
- **Specs.** Spec 03 (step 4 and § The remote is always `origin`) and Spec 02
  (`git.push_options.commit`) state the refspec.
- **Tests.** Unit rows for `CIBranch` and `commitPushBranch`, and config-build rows for the gating.
  Pipeline rows check the refspec reaches the push with its push options, and the tag push is
  unchanged. Two e2e Lane A scenarios on a bare remote: the commit lands on `main` with the tag on
  it, and both failure cases leave the repo and the remote untouched. Mutations: 9 mutants, every
  gate and the refspec, each fail a test; a no-op control survives.
- **Existing tests.** Six tests that build a pipeline with a changelog on an exact mock queue, or
  a fake `git` script, got the extra `symbolic-ref` answer.
- **Deferred.** The T360 retry check (`@{u}..HEAD`) still skips a detached HEAD. A fresh CI clone
  has no unpushed release commit to deliver, so comparing against `origin/<branch>` wasn't worth
  the extra call.
- **GitLab guide.** It drops the `git checkout -B` line and says to keep the job in branch
  pipelines.

#### `[x]` T483: `heraut init --defaults` picks the forge from `origin`

`scaffold.Defaults()` always writes `forges: [{platform: gitlab}]`, as Spec 03 says. On a GitHub
repository the result points at the wrong forge, which is why Getting started doesn't use
`--defaults`. Proposal:
- read `origin` with the same detection `forge.Resolve` uses;
- with a GitHub or GitLab origin, write that forge, or write no `forges:` block at all, since it
  auto-detects;
- keep GitLab only when nothing is detected, or omit the block and let `check config` say what's
  missing.

Spec 03's `--defaults` row changes with it. Tests first: GitHub, GitLab, self-hosted and no-origin
rows on the generated YAML, each valid against `schema.json`.

Done 2026-11-06.
- **No `forges:` entry in any case.** `scaffold.Defaults()` writes no forge, so the file is the same
  minimal config as the README and Getting started. Each run finds the forge from the CI job or the
  origin. Writing the detected forge was rejected: it would freeze a project path that runtime
  detection already finds. The old `{platform: gitlab}` was also wrong for self-hosted GitLab: it
  points at gitlab.com.
- **The report.** After writing, `init --defaults` says which forge it detected. It uses the new
  `scaffold.DetectedForge`, the wizard's own detection: CI markers, then a github.com or gitlab.com
  origin; Azure DevOps isn't counted, having no publish driver. When nothing is detected it warns
  that `heraut release` needs a `forges:` entry, and still writes the file.
- **Specs and docs.** Spec 03's `--defaults` row says so, and Getting started now mentions
  `init --defaults`.
- **Tests first.** Detection unit rows: GitHub SSH, GitLab.com HTTPS, self-hosted GitLab in its CI,
  self-hosted outside CI, Azure, no origin. `TestDefaults_Platform` became `TestDefaults_NoForge`,
  a deliberate change of the asserted behaviour this task makes. e2e Lane A covers three detected
  origins (each config passing `check config`) and the warning. The cmd tests run inside heraut's
  own checkout, whose real origin would leak in, so these are e2e and not cmd tests.
- **Mutations.** 6 mutants each fail a test, a seventh doesn't compile, and a no-op control
  survives.

### Phase 91 — Follow-ups from the generated reference

Found on 2026-11-06 while writing the environment-variables reference and the command help
(Phase 89b, T459, T463).

#### `[x]` T484: read `GH_TOKEN` for GitHub pull-request data, as publishing does

With no `token_env`, the GitHub publish driver reads `GH_TOKEN`, then `GITHUB_TOKEN`
(`internal/platforms/github`). Enrichment reads only `GITHUB_TOKEN` (`defaultTokenEnvFor` in
`internal/forge/detect.go`). Spec 02 § GitHub documents the difference ("each subsystem has its own
fallback"). A user who sets only `GH_TOKEN`, the `gh` CLI's name, publishes fine but gets no PR
links, authors or New Contributors outside GitHub Actions, with only a degraded-enrichment warning.
Proposal: enrichment reads the same chain as the publish driver, on github.com and on GitHub
Enterprise Server. Points to settle in the spec first:
- **Zero-config detection.** It looks for exactly one default token variable to pick a forge
  (Spec 02 § Identity resolution). Should `GH_TOKEN` count as a GitHub candidate there, and does that
  change any ambiguity result (`GH_TOKEN` and `GITLAB_TOKEN` both set)?
- **GitHub Actions.** The CI token `GITHUB_TOKEN` keeps priority inside Actions.

Then update Spec 02 § GitHub, the environment-variables reference (whose drift test only checks
names), and `check runtime` if it reports the enrichment token. Tests first: resolve rows with
`GH_TOKEN` only, `GITHUB_TOKEN` only, both, and the Enterprise names, plus the ambiguity rows.

Done 2026-11-06. Zero-config detection was settled with the user: `GH_TOKEN` does not count as a
candidate, so `GH_TOKEN` next to `GITLAB_TOKEN` stays unambiguous (GitLab). Only the token read
changes, once the forge is known to be GitHub.
- **One chain.** It lives in `config.GitHubTokenEnvs(baseURL)` (`internal/config/github_token.go`),
  the bottom layer, so both users import it. The publish driver's own copy (`enterpriseServer` and
  the two lists) is gone, and `TestPlatform_TokenChain` still covers it.
- **Enrichment.** `defaultTokenEnvsFor(type, host)` (`internal/forge/detect.go`) returns the chain
  for GitHub and the single default variable for the others. All four resolution paths read it with
  the forge's resolved host: explicit entries, CI, origin and the single-candidate path. So a GitHub
  Enterprise Server entry reads the enterprise names.
- **Priorities.** `token_env` still wins, and inside GitHub Actions the job's `GITHUB_TOKEN` still
  comes first.
- **Not changed.** `check runtime` reports the publish driver's token, which already read the chain,
  so it needed no change.
- **Docs.** Spec 02 (§ Identity resolution fallback and detection, § GitHub) and the
  environment-variables reference now say both read the same chain.
- **Tests first.** Unit rows for the chain per host, and resolve rows: `GH_TOKEN` only,
  `GITHUB_TOKEN` only, both, the Enterprise order, Enterprise ignoring `GITHUB_TOKEN`, `token_env`,
  a github.com origin, Actions for an automatic and an explicit forge, and `GH_TOKEN` not being a
  detection candidate.
- **Mutations.** 7 mutants each fail a test; two survived the first run, so a test row was added
  for each. A no-op control survives.

#### `[x]` T485: fix `heraut check runtime`'s one-line help

Its `Short:` still says "Check binaries on PATH, token env vars, and git user config". heraut has
no external binary but `git` since the native generator, and the check now also covers the history
(T481) and each target's API access. Rewrite it to match the `Long:` written in T459, then run
`mise run docs:gen` (the command pages and the index carry the `Short:`).

Done 2026-11-06. The `Short:` is now "Check git, its identity, the history and each release target's
token", matching the `Long:`. `TestCommandReference_IsCurrent` failed until `mise run docs:gen` ran;
the regenerated `heraut_check_runtime.md`, `heraut_check.md` (its Subcommands list) and the index
are part of the commit. Text only, so the drift test is its test.

### Phase 92 — Follow-ups from the guides

Found on 2026-11-06 while writing and verifying the Phase 89c guides against the built binary.

#### `[x]` T487: create a GitHub release on the tagged commit, never on GitHub's default branch

The GitHub driver creates a release with `tag_name` only (`CreateRelease` in
`internal/platforms/github/client.go`, no `target_commitish`). When the tag isn't on GitHub yet
(a GitLab project mirrored to GitHub, the mirror not synced), GitHub creates the tag itself, on the
head of its default branch, which may be an older commit. The release then silently points at the
wrong code. The guide `docs/guides/github-from-gitlab-ci.md` works around it with a `post_tag`
hook that pushes the tag to GitHub.

Proposal: pass the tagged commit's SHA as `target_commitish`. GitHub ignores it when the tag
exists. When the tag is missing, GitHub creates the tag on that exact commit if it has it, and
refuses with a 422 otherwise, which heraut reports as a publish failure. Points to check first:
- **Where the SHA comes from.** The pipeline knows it (`git rev-parse <tag>^{commit}`); it reaches
  `port.Platform.CreateRelease` as a new parameter or a field, a port change that updates every
  implementor in one commit.
- **The 422.** GitHub's exact answer for an unknown commit, checked on the sandbox (Lane B), so the
  error can say "push the tag to GitHub first".
- **Specs.** Spec 05 § GitHub's create row, and the guide's wording once it lands.

Tests first: a contract row on the request body (`target_commitish` = the SHA), and the 422
mapping.

Done 2026-11-06, without the sandbox check (agreed with the user): GitHub's own error shows as it
is, so there is no 422 mapping.
- **Deviation from the proposal: no port change.** The GitHub driver reads the commit itself, so
  `port.Platform.CreateRelease` and the GitLab driver are untouched, and so are the pipeline tests
  that queue exact git answers. It gets the pipeline's runner through `Platform.WithRunner`
  (`buildGitHubPlatform` in `internal/app/platforms.go`). Just before the request it runs
  `git rev-parse --verify --quiet refs/tags/<tag>^{commit}`: `^{commit}` because an annotated tag's
  own SHA is not a commit. A tag git can't resolve fails the publish before any request.
- **The client.** `Client.CreateRelease` gains the commit and sends `target_commitish` only when it
  is set.
- **Docs.** Spec 05's create row and a paragraph after the table say so. The GitLab-to-GitHub guide
  now says GitHub refuses the release, rather than tagging an older commit, when the commit isn't
  there yet; the `post_tag` hook stays.
- **Tests first.** A client row on the body, and driver rows for the git call and for an unknown
  tag sending nothing. The app test that publishes through a built GitHub driver now queues and
  asserts the lookup, which covers the wiring. e2e Lane A asserts the fake GitHub receives the
  tag's commit (`TestRelease_GitHubRequests`).
- **Mutations.** 5 mutants each fail a test: the client dropping the field, no lookup, no runner
  wired, the tag object's SHA instead of the commit's, and a lookup error ignored. A no-op control
  survives.
- **Shallow clone.** The suite also passes in a `--depth 1` clone.
- **Lane B follow-up (2026-11-06).** The user's e2e run failed B6 (GitLab source mirrored to GitHub)
  with GitHub's `422 … target_commitish invalid`, the intended refusal. The scenario pushed the
  commit and tag to GitLab only and had passed because GitHub silently tagged its own default
  branch: it was testing the bug. B6 now pushes the tag to GitHub from a `post_tag` hook, as the
  GitLab-to-GitHub guide does: the tag only (it carries its commit; mirror cleanup removes tags, not
  branches), with `http.extraheader` reset and the token from `GH_TOKEN`, never the config.

#### `[x]` T488: no double period at the end of an error panel

The error panel appends a period to every message: fang's `DefaultErrorHandler` renders
`err.Error()+"."` (`charm.land/fang/v2` `help.go`), called from forge's `cli/errors.go`. Messages
that already end with a period or a command get a second one. Examples from runs:
- E003: "…(there is no version to promote).." (`internal/versioning/perenv/promote.go`);
- E001: "…`heraut release --env staging --force.`", where the period lands on the command.

Options:
- in forge's error handler, skip the period when the message already ends with punctuation or a
  closing code span (the sibling repo, `../forge`, and a forge release heraut then bumps to);
- or make heraut's multi-line messages, the promotion guards first, end without a period.

The first fixes every adaouat tool at once. Decide with the user, since it touches the sibling
repo. Tests: the handler's rendering for messages ending in `.`, `)`, a command, and plain text.

Done 2026-11-06, both halves.
- **Forge side.** forge v0.20.0 (bumped in heraut by the user, `ecd4bbe`) drops the appended period
  when the message already ends with `.`, `!`, `?` or `…` (`dropRedundantPeriod` in forge's
  `cli/errors.go`). That fixes E003's "..".
- **Heraut side.** The E001 and E002 messages ended with a bare command
  (`· To bypass this check: heraut release --env prod --force`), which the panel turned into
  `--force.`. The line now reads
  `· To bypass this check, add --force (heraut release --env prod --force)`, so the period closes a
  sentence (`internal/versioning/perenv/promote.go`).
- **Tests first.** The two rich-message tests now require that ending; no test pinned the old one.
- **Checked with the built binary.** The E001, E002 and E003 panels each end with a single period.
- **Not changed.** ADR-0007 quotes the old wording as history.

#### `[x]` T489: show the degraded-enrichment notes as warnings, not successes

When PR/MR enrichment fails under `enrichment_policy: optional`, the changelog step prints
"— without enrichment" and two sub-lines, both marked ✓ like successes:

```text
✓ [2/2] Generate changelog — without enrichment
     ✓ remote enrichment unavailable; rendering without PR attribution: … 401 Unauthorized
     ✓ remote metadata unavailable — PR authors/numbers omitted
```

The lines come from `degradedSubs` (`internal/pipeline/warn.go`) and are printed by the step
reporter as ordinary sub-lines. They should carry the warning mark (`!`), as other warnings do,
in the styled reporter and in plain output. Check whether forge's step reporter has a warning
sub-line; if not, this is a forge change too (see T488). Then update the quote in
`docs/guides/pr-data-and-tokens.md`. Tests first: the reporter's output for a degraded generator.

Done 2026-11-06. forge v0.20.0 provides `Result.Warnings`, printed with "!" after the successes.
- **The contract.** heraut's step contract (`ui.StepFn`) carries sub-lines as plain strings, and 30
  step closures return them. So rather than change that signature, a sub-line can be marked with
  `ui.Warning(s)`, which prefixes a NUL-delimited mark that never occurs in printed text.
- **The adapter.** `spinnerReporter` (`internal/app/pipeline.go`) splits the lines with
  `ui.SplitSubs` into forge's `Subs` and `Warnings`. It is the only reporter, so no other path
  prints the mark.
- **What's marked.** `degradedSubs` (`internal/pipeline/warn.go`) marks its two lines, the reason
  and the omission note.
- **Tests first.**
  - `TestSplitSubs`, and the adapter's output: `!` for the warning, `✓` for the rest, no NUL.
  - The `degradedSubs` and `changelogGenResult` rows now expect marked lines.
  - The reporter test that captures raw sub-lines expects the marked note, a deliberate change.
- **Mutations.** 4 mutants each fail a test, a fifth doesn't compile, and a no-op control survives.
- **Checked with the built binary** (a bad GitHub token): both lines print with "!", and no NUL
  byte reaches the output.
- **The guide.** The quote in `docs/guides/pr-data-and-tokens.md` is updated.

### Phase 93 — One person, one New Contributors entry

Reported by the user on a GitLab project: the same person was listed as a new contributor twice, in
1.3.0 and 1.5.0. heraut decides who is new by git author email alone (`authorsBefore` runs
`git log <prev> --format=%ae`; the commit walk reads `%an`/`%ae`, `internal/generators/native/`),
following ADR-0036. A contributor who commits under a second email (work and personal, both linked
to one forge account) looks new again, and the entry carries the same `@handle` from the merge
request. Identity stays git-based, so no new ADR: an addendum to ADR-0036 records both changes.

#### `[x]` T490: respect `.mailmap` when finding new contributors

Read the author through git's mailmap: `%aE`/`%aN` instead of `%ae`/`%an`, in `authorsBefore` and in
the commit walk's `logFormat` (`commits.go`). A project then lists a person's other emails once in a
`.mailmap` at the repository root, and their commits under any of them count as one contributor.
Projects without a `.mailmap` see no change: git returns the raw values.
- **Check first** where else the name and email reach the output (the changelog's author fields,
  `{{ .Author.Name }}` / `.Email` in templates, Azure's `by @<local-part>` fallback, GitLab REST
  handles from the email). The canonical identity should appear everywhere, and Spec 05 must say so.
- **Specs.** Spec 05 § New Contributors (the local tier) says `.mailmap` is honoured; the ADR-0036
  addendum says why.
- **Docs.** `docs/concepts/changelog-content.md` and `docs/guides/pr-data-and-tokens.md` get a short
  "the same person counted twice?" note with a `.mailmap` example.

Tests first: a real-git test (two emails, one mailmap line, two releases: listed once), a test
without a `.mailmap` (unchanged), and contract rows on the new format strings.

Done 2026-11-06.
- **The check of where author identity reaches the output.** It all comes from `rawCommit`
  (`internal/generators/native/commits.go`): templates, New Contributors, and the `port.Commit`
  values the GitLab REST and Azure forges turn into handles. Nothing else reads git authors. So the
  two format strings were the whole change: `logFormat` now reads `%aN`/`%aE`, and `authorsBefore`
  reads `%aE`. The comments in `commits.go`, `contributors.go` and `port/forge.go` say so.
- **Tests first.**
  - A literal check on `logFormat`.
  - A real-git test: Ada releases v1.0.0 with her work email, then commits with her personal one;
    a `.mailmap` maps both. The commit is "Ada Lovelace <ada@example.com>" and she isn't new.
  - The same repository without a `.mailmap` keeps today's result.
  - The contract rows on `authorsBefore`'s arguments now expect `%aE` (7 assertions and their 8
    queue comments, in three files).
- **Mutations.** The raw name and email in the walk, the raw email alone, and the raw email in
  `authorsBefore` each fail the real-git tests on their own; a no-op control survives.
- **Docs.**
  - Spec 05 gains "Author identity follows `.mailmap`", and ADR-0036 an addendum (with the
    forge-confirmation alternative and why it was left aside).
  - The PR-data guide gains "Someone listed as new twice?", with a `.mailmap` example and a check
    command; the changelog concept page links it.

#### `[x]` T491: one New Contributors entry per handle within a release

When two emails new in the same release resolve to the same forge `@handle`, render one entry, with
the PRs of both merged and de-duplicated (`collectContributors`, which dedupes by email today). Only
when a handle is known: without enrichment, entries stay per email. This fixes the same-release
variant without a `.mailmap`; it doesn't fix the cross-release case, which T490 does.

Tests first: two emails with one handle (one entry, both PRs), two emails with different handles
(two entries), and no handle (unchanged).

Done 2026-11-06.
- **Where it lives.** `collectContributors` still builds entries per email, then `mergeByHandle`
  (`internal/generators/native/contributors.go`) folds entries sharing a handle into the first,
  crediting each PR number once.
- **An addition, made deliberately.** The plan said one entry per handle. The same pass also drops a
  "new" email whose handle belongs to a returning author who committed in this release. Same
  mechanism, no extra call, and it removes one more way the reported duplicate can appear.
- **Unchanged.** Entries without a handle stay per email, as the template skips them anyway
  (`buildContributors`).
- **Tests first.** A table with five cases: one handle, the same PR across both emails, two
  handles, no handle, and a returning author's handle.
- **Mutations.** 6 mutants (no merge, returning handles ignored or not recorded, PRs not
  de-duplicated or dropped) each fail a test; a no-op control survives.
- **Docs.** Spec 05 gains "Within a release, a forge handle is one person". The ADR-0036 addendum
  covers it, and the guide note says `.mailmap` is still needed across releases.
- **Correction.** T490's note said "13 rows in three files" without counting; it was 7 assertions
  and 8 queue comments, now fixed above.

Every Phase above marked `Done` and not pointing to a dedicated roadmap (D, 0–9, 11–22, 26, 28,
30, 31) has had its full task write-up — implementation notes, decisions, deviations — moved to
[`archive/roadmap-phases.md`](archive/roadmap-phases.md) to keep this file lean. Nothing is lost,
just relocated; the table above is the status index.

---

### Phases 94–101 — v1.0 readiness

A five-part review on 2026-11-07 (core logic, integrations and security, tests, user docs, contributor
docs) found release-logic bugs, decisions that become breaking changes after 1.0, test gaps and doc
drift. The user decided every finding is fixed before v1.0. 64 tasks, so the breakdown and live
`[ ] / [x]` status live in a dedicated roadmap:

→ **[v1.0 Readiness Roadmap](v1-readiness-roadmap.md)** — T492+

---

### Phase 102 — Commit rules that know about breaking changes

T555 left a follow-up: heraut's own config should refuse breaking-change commits, so a 2.0 is only
cut on purpose with the Release workflow's `version` input. A `deny` regex can approximate it, but
it duplicates what the commit parser already decides (a `!` in the header, a `BREAKING CHANGE` or
`BREAKING-CHANGE` footer) and drifts from it.

#### `[x]` T557: `deny_breaking` rule kind

Add a fourth `commits.rules` kind, `deny_breaking: true`, next to `deny`, `require` and
`require_ticket`: the rule fails when the parser marks the commit breaking. `types`/`scopes` still
narrow it. `target` is refused with it (the parser reads the whole message); `message` is optional,
with a default naming the rule. Spec 02, an ADR-0056 addendum, `schema.json`, the sample, the user
pages and the generated reference follow. heraut's own `.config/heraut.yml` uses it, pinned by a
test that loads that file. A new user guide, "Commit rules", gathers what rules can do, with
examples.

Tests first: validator (exactly one kind, `target` refused, message optional), `VerifyCommit` (`!`
with and without scope, both footer tokens, scoping by type, the default message), and the own-config
test.

Done 2026-11-11.
- **Design change mid-task.** The first cut was two `deny` regexes in heraut's own config; the user
  preferred a rule kind read from the parser's `Commit.Breaking`, so the regexes never landed. The
  ADR-0056 addendum records why.
- **Where it lives.** `CommitRule.DenyBreaking` (`internal/config/commits.go`), counted in the
  exactly-one check and refusing `target` in `validate_commits.go`, evaluated in `app.evaluateRule`
  with the default message `breaking changes are not allowed (rule "<name>")`.
- **Tests first.** Validator rows (valid with no message and with `types`, two kinds set, `false`
  counted as unset, `target` refused), an 8-row `VerifyCommit` table, the default message, the schema
  fixture, and `commit_own_config_test.go`, which loads `.config/heraut.yml`.
- **Docs.** Spec 02, `schema.json`, the sample, the generated configuration reference, the
  `commit-conventions.md` table, and a new "Commit rules" guide with six examples run against the
  built binary, linked from both docs indexes.
- **Deferred.** The breaking-only filter and `require_ticket` naming its ticket entry are T558; the
  guide's breaking-commit ticket example waits for it.
- **Reworked before merge (2026-11-13).** Designing T558 showed `deny_breaking` is a verdict and
  cannot combine with `require_ticket`. It became the `is_breaking` filter plus the `refuse` kind,
  in the same pull request; it was never released, so it has no deprecation.

#### `[x]` T558: `is_breaking` filter, `refuse` kind, and named tickets

A rule gets filters (`types`, `scopes`, new `is_breaking`) that pick the commits it checks, and
exactly one kind (`deny`, `require`, `require_ticket`, new `refuse`) that says what is checked, so
"a breaking change must reference a ticket" can be written. `commits.tickets` entries get an optional
unique `name`, and a rule's `tickets: [names]` narrows `require_ticket` to those entries (a project can
list a Jira key and GitHub issues). Design:
`docs/superpowers/specs/2026-11-12-commit-rule-filters-and-ticket-refs-design.md`; plan:
`.claude/plans/t557-t558-commit-rule-filters.md`.

Done 2026-11-13.
- **Where it lives.** `CommitRule.IsBreaking`/`Refuse`/`Tickets` (`internal/config/commits.go`),
  `Ticket.Name` (`config.go`); validation in `validate_commits.go` (unique ticket names; `refuse` needs
  a filter and takes no `target`; `tickets` needs `require_ticket: true` and known names, matched
  case-sensitively); `app.ruleAppliesTo` gains `IsBreaking`, `app.evaluateRule` gains `refuse` and
  narrows the ticket list before `native.MatchTickets`, within the rule's `target`.
- **Decisions.** `is_breaking: false`, `refuse: false` and `tickets: []` mean unset; a name listed
  twice is accepted. Default messages: `commit refused (rule "<name>")`, and `commit must reference a
  ticket of kind <a> or <b> (rule "<name>")` when `tickets` is set. `refuse: true`, not `deny: true`,
  because `deny` already takes a regex.
- **Tests first.** Validator tables (refuse with each filter, without one, with `target`; `tickets`
  without the kind, unknown and wrong-case names; duplicate ticket names, including after an entry
  missing its url); `VerifyCommit` tables (refuse on breaking, merge and fixup commits untouched, the
  filter with `require`, named tickets with a capture-group pattern, a footer target, an unnamed entry,
  the breaking-needs-Jira case); default messages; the own-config test; the schema fixture.
- **Docs.** Spec 02 (filters and kinds tables), the ADR-0056 addendum rewritten, `schema.json`, the
  sample, the generated reference; the "Commit rules" guide (breaking change needs Jira, docs to Jira
  and the rest to GitHub, a frozen scope, config mistakes), `tickets.md`, `commit-conventions.md`.
- **E2E, added after the final review.** `e2e/commit_rules_test.go` (Lane A, 9 scenarios) drives the
  built binary: `commit verify` and `commit check --from-latest-tag` exit 1 on a refused commit,
  `check config` exits 2 on a broken rule. `commits.rules` had no e2e coverage before. Three
  mutations (refuse never violates, tickets not narrowed, the refuse filter check dropped) each fail a
  scenario; a no-op control passes.
- **Final review.** No Critical or Important finding. One Minor, re-graded Important and fixed
  test-first: `tickets: [""]` passed validation. The other, a stale `validateCommitRules` comment, was
  fixed too.
- **Deferred.** "Every type except X" in `types` (the docs-to-Jira example lists the other types for
  now), to be discussed next; ticket names in changelog, release notes or `--json` output.


#### `[x]` T559: `except_types` / `except_scopes` rule filters

T558's "docs reference Jira, everything else GitHub" example had to list every other type by hand.
Two filters mirror `types`/`scopes` and leave commits out instead: `except_types: [docs]`,
`except_scopes: [legacy]`. A rule can't set both `types` and `except_types` (or both scope keys);
a commit without a scope is not excluded by `except_scopes`; both count as filters for `refuse`;
names are not checked against the allowed types, as for `types`. Spec 02, the ADR-0056 addendum,
schema, sample, the generated reference, the "Commit rules" guide and Lane A e2e scenarios follow.
Rejected: `types: ["!docs"]` (an unquoted `!docs` is a YAML tag) and `types: {except: [...]}` (one key,
two shapes).

Done 2026-11-13, on T557/T558's branch at the user's request.
- **Where it lives.** `CommitRule.ExceptTypes`/`ExceptScopes`; `app.ruleAppliesTo` skips a commit whose
  type or scope is listed (an empty scope is never listed); `validate_commits.go` refuses each pair on
  one rule (`not allowed with types` / `not allowed with scopes`) and counts both as filters for
  `refuse`, whose error now reads `needs at least one of types, scopes, except_types, except_scopes or
  is_breaking`.
- **Tests first.** Validator rows (valid with `refuse`, `require_ticket`, `scopes`; each pair refused;
  the updated `refuse` message) and a 7-row `VerifyCommit` table (listed type/scope skipped, others
  checked, a scopeless commit checked, combined with `is_breaking`). Five Lane A e2e scenarios join
  `e2e/commit_rules_test.go`; three mutations (each filter ignored, the pair check dropped) each fail
  one, a no-op control passes.
- **Docs.** Spec 02, the ADR-0056 addendum, schema, sample, fixture, the generated reference; the
  "Commit rules" guide's docs-to-Jira example now uses `except_types`, plus a new "ticket on every
  commit, except dependency bumps" example with `except_scopes: [deps]`.

### Phase 103 — Agent skill review

#### `[x]` T560: the skill separates what an agent runs from what it shows people

An agent that used the bundled skill to write a project README copied `--json` and `heraut init
--defaults` into it: every rule is about the agent's own calls, and nothing says how to show heraut to
people. A review of the whole skill against the 1.1.0 CLI found three more gaps.

Done 2026-11-16.
- **Docs for people.** The `--json` rule now reads "on the commands you run", and a short "Writing docs
  for people" section says to leave out `--json` (unless a script reads stdout), to recommend the
  interactive `init` and `commit create`, and to write the safe order without `--json`. The agent's
  feedback asked for a whole agent-vs-human section with side-by-side examples. That was cut down to
  one section: the skill is loaded into the agent's context on every use.
- **Review findings.** A rule against `--no-hooks`/`--skip-hook` unless asked (the skill did not
  mention them, so nothing stopped an agent from skipping a failing hook); exit 3 now lists a token
  that cannot push (the push-permission preflight) and a branch with no commit yet; the description
  also triggers on setting heraut up and on writing docs about it. Exit codes, JSON error codes,
  plan step actions, `--offline`/`--json` support and the envelope example were checked against the
  built binary and matched.
- **Tests.** Content tests for the new section and the hook rule (red first). `TestSkill_NamesOnlyRealFlags`
  guards against drift: every `--flag` the skill names (outside `git` commands) must be declared
  by some command; a mutation (`--no-hookz`) fails it.
- **Docs.** Spec 03 § `heraut skill` and the "AI agents" guide.

### Phase 104 — hk 2 follow-ups

#### `[x]` T561: build the published Pkl builtin against hk 2

heraut's own hooks moved to hk 2.15 (`.config/hk.pkl`), but the `commit_verify` step it publishes for
other projects (`pkl/Builtins.pkl`) still builds its `Config.Step` from hk 1.46's `Config.pkl`
(`pkl/PklProject`, `pkl/PklProject.deps.json`). The step must be a typed `Step` of the consumer's
own hk `Config.pkl` (see ADR-0029), so a project on hk 2 that imports it may get a type mismatch.
Move the dependency to hk 2, regenerate the lockfile, and check that a hk 2 config amending
`Config.pkl` accepts the step and that `pkl project package` still builds it. Decide whether hk 1
users still need a package and what to call the change in the release notes (consumers may have to
upgrade hk). Update ADR-0029 if the supported hk range changes.

Done 2026-12-02.
- **Reproduced first.** A consumer config amending hk 2.15's `Config.pkl` rejected `commit_verify`
  (`Expected value of type 'Step | Group', but got type 'hk.Config#Step'`).
- **Decision (user).** hk 2 only, as a minor change: no parallel hk 1 module. No repository imports
  the package (`forge` is on hk 2 with the step inline; `bifrost` and `hermes` are on hk 1 without
  it), and packages up to heraut 1.1.0 stay built for hk 1. ADR-0029's addendum says the package
  follows hk's current major; ADR-0080's addendum puts it outside the stable surface, so the move
  is `fix(pkl)`, not a major release. The release notes of the next release say it needs hk 2.
- **Change.** `pkl/PklProject` depends on hk 2.15.0; `PklProject.deps.json` re-resolved.
- **Test first.** `TestPklBuiltinFitsHerautsOwnHk` builds a consumer project in `t.TempDir()` that
  amends the hk version read from heraut's own `.config/hk.pkl` and uses `commit_verify` as a
  `commit-msg` step; it failed with the error above and passes after the move. It also fails the
  next time heraut bumps its own hk major without moving the package. Like
  `TestPklBuiltinPackages`, it skips without `pkl` and fetches the hk package on a cold cache.
### Phase 105 — GitLab client v3

#### `[x]` T562: move the GitLab publish driver to client-go v3

`internal/platforms/gitlab` uses `gitlab.com/gitlab-org/api/client-go` v1.46.0; the current major is
v3 (v2.64.0 was v2's last release, and v2.0.0 cannot be fetched as a `/v2` module). A spike built
the driver against v2.64.0 and v3.59.0 unchanged, with its tests passing, so the move goes straight
to v3. Check it against the real GitLab API with Lane B.

Done 2026-12-02, on `main` at the user's request.
- **No v2 stop.** client-go's changelog only says "Release 2.0" and "Release 3.0"; building the driver
  against each showed that no break reaches the API heraut uses (releases, release links, generic
  packages, current user, token lookup, job client, client options and retries). v3 needs Go 1.26.
- **Change.** Import `client-go/v3` v3.59.0; `go mod tidy` also bumped `x/oauth2`, `x/time` and
  `yaml/v3` (indirect). v3 deprecates `gl.Ptr` for Go's `new(expr)` (`//go:fix inline`), which govet's
  `inline` check reported, so the seven calls in `client.go` now use `new(...)`.
- **Checks.** The existing contract tests (request bodies, `link_type`, the 5xx retry tests) pass
  unchanged, as do `go test ./...` and `hk check --all`. Lane B ran against the four sandboxes: all 11
  scenarios passed on GitHub and GitLab, B6 (GitLab source published to both) and B9 included, and
  the sweep found nothing left over.

### Phase 106 — Dependency refresh

#### `[x]` T563: bump outdated Go modules

On 2026-12-02 `go list -m -u all` showed five direct modules behind (lipgloss, pflag, jsonschema,
goldmark, `x/text`) and about 35 indirect ones. Bump the direct ones, keep `go.mod` free of indirect
pins heraut doesn't need, and run the full suite.

Done 2026-12-02, on `main` at the user's request.
- **Forge first.** The user's forge v0.20.3 bump (47fc6cb6) had already brought lipgloss 2.1.1,
  pflag 1.1.0, goldmark 1.8.7, `x/text` 0.44.0, bubbletea, glamour and `x/net`, so only
  `santhosh-tekuri/jsonschema/v6` v6.0.2 → v6.0.3 was left among the direct modules.
- **No indirect pins.** Bumping the remaining indirect modules (go-isatty, go-colorable, fatih/color,
  regexp2, conpty, xpty, x/errors, repr, go-udiff) added eight `// indirect` lines to `go.mod` that only
  override what huh, client-go and forge require. They were dropped: those modules move when their
  importers release. The four that are not in the build graph at all (`compute/metadata`, go-md2man,
  objx, `check.v1`) were left alone too.
- **Checks.** `go test ./...` and `hk check --all` pass.

#### `[x]` T564: refresh the pinned GitHub Actions

Several workflows pin actions to commits older than the action's latest release, and some are a
major behind. Same major, newer commit: `actions/attest` (v4.2.2), `actions/upload-artifact` (v7.0.2),
`actions/download-artifact` (v8.0.2), `docker/build-push-action` (v7.4.0), `docker/login-action`
(v4.8.0), `docker/metadata-action` (v6.2.0), `docker/setup-buildx-action` (v4.4.1). Major or notable
jumps: `actions/checkout` v6 → v7 in `ci.yml`, `e2e.yml` and `osv-scan.yml` (`release.yml` is on v7),
`jdx/mise-action` v4 → v5, `github/codeql-action/upload-sarif` v3 → v4 and `osv-scanner-action`
v2.3.8 → v2.7.1. Read each major's changelog before the move, keep the full-SHA pins with their
version comment, and run jactionlint (`hk check --all`) on the result.

Done 2026-12-02, on `main` at the user's request.
- **Majors read first.** checkout v7 only refuses to check out a fork's pull request under
  `pull_request_target` or `workflow_run`, triggers heraut doesn't use. mise-action v5 installs a mise
  release only once it is 24 hours old (`minimum_release_age`), which suits CI. codeql-action v4 keeps
  `upload-sarif`'s `sarif_file` input, and osv-scanner-action v2.7.1 keeps `scan-args`. No input
  changed in any workflow.
- **Change.** Every pin is a full SHA with its exact version as the comment (`# v7.0.1`, not `# v7`),
  so the comment says which release the SHA is. checkout and mise-action now match the pins in forge
  v0.20.3's `go-ci.yml`.
- **Checks.** `hk check --all` (jactionlint 2.3) and jactionlint 2.7 pass. The workflows themselves
  run on the next push, the release and docker jobs on the next release.

### Phase 107 — Grouped commands in `heraut --help`

#### `[x]` T565: group the root commands in the help and the reference

`heraut --help` lists its 11 commands alphabetically under one `COMMANDS` heading, with `completion`
and `help` mixed in. fang (v2.0.1) renders cobra command groups as their own sections, so group them
in the order a user needs them: **Release** (`release`, `changelog`, `notes`, `version`), **Commits**
(`commit`), **Setup** (`init`, `check`, `skill`) and **More** (`whatsnew`, `completion`, `help`).
fang always lists ungrouped commands first, so every root command gets a group, and `help` and
`completion` get theirs through `SetHelpCommandGroupID` and `SetCompletionCommandGroupID`. A test
fails when a visible root command has no group or names one that doesn't exist (cobra panics on
the latter at run time). Group the subcommand list of `docs/reference/commands/heraut.md` the same
way (`internal/cmd/reference.go`, `mise run docs:gen`) and describe the groups in Spec 03. The help
layout is outside ADR-0080's stable surface, so this is a minor change. Confirm the group names
with the user before starting.

Done 2026-12-02, on `main` at the user's request.
- **Groups (user).** As proposed: Release, Commits, Setup, More, in that order; fang upper-cases the
  titles. `root.go` declares them, `addGrouped` sets each command's `GroupID`, and `help` and
  `completion` go to More through cobra's group setters.
- **Tests first.** `TestRootCmd_GroupsEveryCommand` initialises the default `help` and `completion`
  commands, then checks the group order and every visible command's group (declared, and the
  expected membership). `TestWriteCommandReference_Groups` checks a grouped tree's page (ungrouped
  subcommands first, then a `###` heading per group) and index (a `##` heading per group of the
  root). Both failed before the change.
- **Reference.** `reference.go` groups only where a command declares groups, so pages without them
  are unchanged; only `heraut.md` and the index `README.md` were regenerated.
- **Docs.** Spec 03 § Command groups. No user page quotes the root help.

### Phase 108 — SemVer property tests

#### `[x]` T566: fuzz the SemVer parser, comparator and bump

A comparison on 2026-12-02 (scratchpad harness: semver.org's valid and invalid lists, the §11 chain,
and 1,000,000 random strings) found heraut's `Parse` and `Compare` in full agreement with
blang/semver v4 and Masterminds/semver v3 (strict). hashicorp/go-version accepts non-SemVer such as
`1.2` and `v1.2.3`, and blang's increments keep the pre-release label (`1.2.3-rc.1` → `1.2.4-rc.1`),
so heraut keeps its own code. Add property-based fuzz tests that need no library.

Done 2026-12-02, on `main` at the user's request (option 2: properties, no new dependency).
- **Tests.** `version_fuzz_test.go`, heraut's first fuzz tests: `FuzzParse` (an accepted version prints
  back as the same text and parses back to itself), `FuzzCompare` (antisymmetric, transitive, equal
  exactly when core and pre-release match, a pre-release below its release) and `FuzzBumpVersion` (the
  result is a plain release above the input, lower parts reset; unchanged for `BumpNone`). Seeds are
  semver.org's lists plus heraut's edge cases; `go test` runs only the seeds, and
  `go test -fuzz=FuzzX ./internal/versioning/semver` explores. Each ran 30 s locally (2–3 M inputs).
- **Bug found.** `BumpVersion` counted in `int` while `Parse` reads `uint64`, so bumping a part at
  `9223372036854775807` wrapped it to a negative number. It now counts in `uint64` and returns
  `ErrInvalidVersion` for a part already at the `uint64` maximum (`TestBumpVersion_LargestNumbers`, and
  the `maxint` corpus entry in `testdata/fuzz/FuzzBumpVersion`). Not reachable with real tags, so a
  `fix` with no release-note weight.
- **Mutation check.** Breaking numeric-vs-alphanumeric precedence or release-above-pre-release fails
  the fuzz tests; making the order consistent but wrong (fewer identifiers first, numbers compared as
  text) passes them, as properties can't see it, and fails the existing `TestCompare_SpecChain` and
  `TestCompare_Cases`. A no-op control survived everything.

### Phase 109 — The subjects `git revert` writes

#### `[x]` T567: read `Revert "<header>"` and `Reapply "<header>"` as conventional commits

`git revert` commits without running the `commit-msg` hook, so an agent's revert in another project
reached `heraut commit check` as `Revert "feat(config): …"` and failed it, and the changelog filed it
under Other. Read git's subjects as conventional commits in `conventionalcommit.Parse`, so verify,
`commit check`, the changelog grouping and the bump agree, and tell agents in the bundled skill how
to revert through the hook.

Done 2026-12-07, on `main` at the user's request (options 2 and 3 of the proposal).
- **Parser.** `parseHeader` accepts `Revert "<header>"` as type `revert` with the reverted header as
  description (never breaking), and `Reapply "<header>"` as the reapplied commit itself. git ≥ 2.43
  writes `Reapply` for the revert of a revert (checked against git 2.56), and git never escapes
  inner quotes, so the wrapped header is everything between the first and the last quote. It must
  parse in turn, nesting included; the prefix is case-sensitive. `Reapply` was not in the
  proposal: it is added because the same command writes it.
- **Callers.** No change: `VerifyCommit`, `groupCommits`, `resolveBumpLevel` and the hold warning all
  go through `Parse`. A `Revert` subject now bumps a patch instead of nothing, as `revert:` already
  did; removing the `revert` type refuses it again.
- **Tests first.** `TestParse_GitRevertSubjects` (+ `_Invalid`), `TestVerifyCommit_GitRevertSubject`,
  two `TestGroupCommits_DefaultTaxonomy` rows, two `TestDetermineBump` rows and
  `TestContent_RevertsThroughTheCommitMsgHook`, each failing before the change.
- **Docs.** ADR-0075 second addendum; Specs 02, 03, 04 and 05; the commit-conventions guide (output
  from the built binary) and the changelog-content page; the skill's agent rules (`git revert
  --no-commit`, then a `revert:` commit with a `Refs:` footer).

#### `[x]` T568: drop a revert and the commit it reverts when both land in one release

A feature reverted before its release still shows up twice in that release's changelog, once under
Features and once under Revert, and the reverted `feat` still sets the bump. Pair them through
git's `This reverts commit <sha>.` body line, or the description of a `revert:` commit, and hide
both. Needs an ADR: it is the first time the body decides whether a commit is rendered (ADR-0075
removed the last body heuristic). Confirm the approach with the user first.

Done 2026-12-16, on `feat/drop-reverted-pairs` (not pushed). Decisions in ADR-0084, which replaces
"hide both" with "mark the reverted commit and fold the revert into its line".
- **Pairing.** One pure function in `internal/conventionalcommit` (`revert.go`) takes the release's
  commits (hash, message) and returns the pairs: git's `This reverts commit <sha>` line, then a
  `Refs:` hash prefix (type `revert` only), then the subject; newest first, each commit paired once.
  Merge reverts and reverts of earlier releases pair with nothing. A chain that ends with a revert
  marks the original with the first revert, and the later reapply and revert pair with each other
  (the accepted ADR says so). The two hash links pair regardless of log order.
- **Bump.** `internal/versioning` reads `%H%x01%B%x00` through one helper, drops paired commits before
  `DetermineBump`, and exits 5 with the pair list when nothing else is left. CalVer's "no commits
  since" check now reads that log too (error wording "reading git log"); `testutil.GitLogRecord` is
  the helper for the tests. Merge and fixup commits no longer hide the all-reverted exit-5 message
  (found in the whole-branch review).
- **Rendering.** The native generator marks the reverted commit (`[**reverted**]` before
  `[**breaking**]`), appends the new `commit.revert` block through `.RevertedBy`, and drops the
  revert's own line. `heraut notes` gets the marker only (its line has no hash). No `--verbose` line
  (deviation: the marked lines and the exit-5 message already name each pair).
- **Tests.** Pairing table tests were written first; the version-resolver tests were added alongside
  the wiring (checked by a mutation run), not red-first. Also resolver tests per strategy, generator and template tests, and
  `e2e/revert_pairs_test.go` (git revert, the skill form, a pair alone, a revert of an earlier
  release, CalVer).
- **Docs.** Specs 01, 02, 04 and 05; the changelog-content, template-customization and
  commit-conventions pages and the exit-codes reference (examples from the built binary); schema,
  sample and the regenerated configuration reference. The skill needed no change: its `git revert
  --no-commit` plus `Refs:` form pairs.
- **Not done.** Lane B (live sandboxes) was not run. A squash-merged revert pull request whose
  subject git did not write (`Revert "feat: x (#12)" (#13)`) and reverting part of a commit stay out
  of scope.

### Phase 110 — One atomic push of the release commit and its tag

#### `[x]` T569: push the changelog commit and the tag atomically

A GitHub Actions release with heraut 1.2.0 had its tag push refused (`! [remote rejected] … (failed)`,
no reason given) one second after the branch push went through. `main` then had the release commit
with no tag and no release, the step said only that the tag push failed, and the CI re-run made a
second release commit on the old base, refused as non-fast-forward. Commit and tag locally, then send
both refs in one `git push --atomic`, and say what is where when a push fails.

Done 2026-12-10, on `main` (not pushed). Decisions in ADR-0083.
- **Push.** `commitChangelog` no longer pushes; it records whether the branch has something for
  `origin` (this run's commit, or a `HEAD` ahead of its upstream, T360). One step after "Create tag"
  (`newPushStep`, both pipelines) calls `pushRelease`: `git push --atomic origin <branch refspec>
  refs/tags/<tag>` when both go, a single ref without `--atomic` otherwise. Labels: "Push commit and
  tag", "Push tag" (no changelog commit step), "Push commit" (`heraut changelog --commit`).
- **Push options.** Equal `commit`/`tag` lists (the default) go in the atomic push; different lists
  keep two pushes, branch first, since one push carries one set and `ci.skip` on the commit only is
  their point. No warning: the config chose it.
- **No atomic support.** github.com and gitlab.com advertise `atomic` and `push-options` (dry-run push
  against the e2e sandboxes, nothing sent). For any other server, git's "does not support --atomic
  push" falls back to the two pushes, with a line under the step.
- **Failure (deviation from the brief).** The brief's example kept the local tag ("the commit and the
  tag are local only"). heraut deletes its own unpushed tag instead: a local tag at `HEAD` makes a
  second run stop with "no commits since" (exit 5), while without it the same command finishes the
  release, locally and in CI. The message names the commit, the branch and what reached `origin`, then
  the next command; if `git tag -d` fails it says to run it first.
- **Hooks.** `pre_tag` still runs before the tag is created, now before anything is pushed, so a failing
  `pre_tag` leaves the remote untouched (`TestHooks_AFailingHookAbortsWithoutRollback` updated);
  `post_tag` runs after the push.
- **Plan (`--json`).** Compatible (ADR-0080): `push_tag` stays the push step and gains `refs` and
  `atomic`; `commit_changelog.push_options` keeps its meaning.
- **Tests first.** `push_release_test.go` (refs per case, atomic fallback, failure messages, detached
  HEAD, `commitChangelog` never pushing) and `e2e/atomic_push_test.go` (one push, refused tag leaves
  the remote untouched and a retry releases, `heraut changelog` too, different options + retry, equal
  options, a server without atomic, nothing to commit, no changelog, detached HEAD, dry run), with
  harness helpers `RefuseTagPushes` (update hook), `AllowTagPushes` and `DisableAtomicPush`. The
  tests that pinned the old order were moved to the new one, their edge cases kept.
- **Docs.** Specs 02/03, ADR-0079 status line, the failure-recovery guide (new "Nothing reached the
  remote" state, A and B rewritten), the hooks, skip-CI, getting-started, agents and concepts pages,
  sample, schema descriptions, skill, `release --help`, and the regenerated reference.
- **Not done.** Lane B (live sandboxes) was not run. Resuming a release left half-pushed by an older
  heraut (commit on the remote, no tag) stays out of scope (ADR-0083).

### Phase 111 — Signed and notarized macOS binaries

#### `[x]` T570: Developer ID-sign and notarize the darwin binaries

forge v0.20.4's `release-build` signs and notarizes the darwin binaries with goreleaser's
`notarize.macos` (forge M26, [forge ADR-0019](https://github.com/adaouat/forge/blob/main/docs/adr/0019-release-build-signs-and-notarizes-macos.md)).
Bump forge, pass the five `MACOS_*` organization secrets to `release-build`, add the block to
`.goreleaser.yml`, and drop the cask's quarantine-strip hook, the stopgap for the gap T321
named. **Done when** the next release logs `notarized` for both darwin binaries and a
browser-downloaded binary reports `source=Notarized Developer ID` under
`spctl --assess --type execute -vv`. With signed binaries, T321's
`generate_completions_from_executable` no longer hangs in principle; whether to revisit it is a
separate decision, not part of this task.

**Note:** shipped in v1.3.0 (2026-12-11), built with forge v0.20.5 and Go 1.27.5. The release
log shows `notarized` for the darwin binaries and forge's *Confirm notarization* step passing;
notarization took about 20 seconds. The `spctl` check was done on hermes, the family's pilot,
which the same certificate signs. T321 is not revisited here.

---

## Risks and mitigations

| Risk                                                                                | Impact            | Mitigation                                                                |
|-------------------------------------------------------------------------------------|-------------------|---------------------------------------------------------------------------|
| `perenv.VersionCalculator` interface doesn't cleanly fit both semver and calver     | High — blocks T12 | Prototype with semver first (T10); validate with calver before locking it |
| GitHub Actions release pipeline + GoReleaser GHCR push requires setup               | Med — blocks T02  | Test release pipeline on a scratch tag early; don't wait until T24        |
| Self-update on macOS blocked by quarantine / Gatekeeper on downloaded binaries      | Obsolete          | heraut no longer self-updates (ADR-0014 superseded); the darwin binaries are notarized since v1.3.0 (T570), and install.md keeps the `xattr` step for older versions |
| `heraut check runtime` needs `git user.name` which may not be set in CI containers  | Low — known issue | Detect the missing config, print an actionable hint, exit non-zero        |

---

## Resolved questions

| Question                                                                            | Resolution                                                                |
|-------------------------------------------------------------------------------------|---------------------------------------------------------------------------|
| Module path                                                                         | `github.com/adaouat/heraut`                                               |
| GoReleaser release ownership for the heraut repo's own releases                     | heraut owns GitHub Release creation (T51 / ADR-0018); goreleaser is build-only (`release: disable: true`) |
| Docker image registry                                                               | `ghcr.io/adaouat/heraut`                                                  |
| Dev tooling                                                                         | `mise` + `hk` (already configured in `.config/`)                          |
| Self-update version check                                                           | GitHub Releases API directly (no Pages hosting)                           |
| ADR numbering                                                                       | Sequential from 0001, no gaps                                             |
| Spec layout                                                                         | Six numbered files in `docs/specs/`                                       |
