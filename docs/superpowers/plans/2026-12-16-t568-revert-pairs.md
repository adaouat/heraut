# T568 — Reverted Commits Marked, Not Bumped — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Pair each revert with the commit it reverts inside one release; the pair adds nothing to the
bump (all-pairs → exit 5), and the reverted commit renders in its section marked `[**reverted**]` with
a `commit.revert` block naming the revert.

**Architecture:** One pure function, `conventionalcommit.PairReverts`, finds the pairs. The resolvers
read commits through a new shared helper, `versioning.CommitsSince`, which drops paired commits before
`DetermineBump`. The native generator calls the same function in `groupCommits`, hides the reverts,
and attaches each revert to the commit it reverted; the template model exposes it as `RevertedBy`.

**Tech Stack:** Go, `text/template`, testify, `exectest.MockRunner`, e2e harness (Lane A).

**Spec:** `docs/adr/0084-a-reverted-commit-is-marked-and-does-not-bump.md` (authority) and
`docs/superpowers/specs/2026-12-16-revert-pairs-design.md`.

## Global Constraints

- Layer rules (`.claude/rules/coding.md`): `internal/conventionalcommit` imports nothing from heraut;
  `internal/versioning` may import `port`, `config`, `conventionalcommit`; `internal/generators/native`
  may import `conventionalcommit`.
- Body line regex, exact: `^This reverts commit ([0-9a-f]{40}|[0-9a-f]{64})(\.|, reversing)` per line;
  the `, reversing` form (merge revert) is a revert but carries no link.
- `Refs:` link: footer token `Refs` (case-insensitive), values split on commas/spaces, each matching
  `^[0-9a-f]{7,64}$`, prefix of exactly one other commit in the release. Only for parsed type `revert`.
- Subject link: only for parsed type `revert`; description equals, byte for byte, the subject of an
  earlier commit; nearest wins.
- Exit-5 message, exact first line: `no releasable commits since <ref>: every commit since then is reverted in the same release`,
  then one line per pair: `  - <reverted subject> (<7-char hash>), reverted by <7-char hash>`.
- Default `commit.revert` block, exact:
  `(reverted in {{ if .CommitURL }}[{{ .ShortHash }}]({{ .CommitURL }}){{ else }}{{ .ShortHash }}{{ end }}{{ if .Author.Username }} by @{{ .Author.Username }}{{ end }}{{ if .PR }}{{ if .PR.Number }} in [{{ .PR.Ref }}]({{ .PR.URL }}){{ end }}{{ end }})`
- Marker `[**reverted**] ` goes before `[**breaking**] `. `heraut notes`' own commit line (`notesDefaultBlocks`)
  gets the marker only, no block: that line deliberately carries no hash, author or PR.
- Commits: conventional, ≤72-char subject, `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`,
  no `Claude-Session` trailer, never `--no-verify`. Each commit must compile (hk stashes unstaged edits,
  keeps untracked files). Use `rtk proxy` when raw command output matters.
- No session labels or task ids in code comments.

## Review Focus

1. `feat: add revert mechanism` (the word, no link) → never a revert — Task 1 row.
2. A `fix` carrying `Refs: <sha of a commit in range>` → not paired — Task 1 row.
3. A `Refs:` short hash that prefixes two commits → ambiguous, ignored — Task 1 row.
4. A config overriding `commit.message` → still renders; reverted commit just has no marker, revert line
   gone — Task 3 test `TestRenderChangelogSection_RevertedWithCustomCommitMessage`.
5. Resolver ranges mixing pairs and ordinary commits → the bump comes only from the unpaired commits,
   and `noReleasableCommitsError` lists only unpaired subjects — Task 2 rows.

---

### Task 1: `PairReverts` in `internal/conventionalcommit`

**Files:**
- Create: `internal/conventionalcommit/revert.go`
- Test: `internal/conventionalcommit/revert_test.go`

**Interfaces:**
- Produces:
  ```go
  type Message struct{ Hash, Text string }        // Text: full message, subject first
  type Pair struct {
      Reverted string // hash of the commit undone
      Revert   string // hash of the commit that undid it
      Reapply  bool   // Reverted is itself a revert: neither commit renders
  }
  func PairReverts(commits []Message) []Pair   // commits oldest-first; pairs in discovery order (newest revert first)
  ```

Algorithm (not determined by the signature): walk `i` from newest to oldest; skip `i` if already in a
pair (either role) or not a revert. A commit is a revert when a body line matches the regex (either
form) or its parsed type is `revert`. Resolve its target with the first link that resolves to an
unpaired commit `j < i`: body line (non-merge form) → `Refs:` → subject. On success append
`Pair{Reverted: j, Revert: i, Reapply: isRevert(j)}`.

- [ ] **Step 1: Write the failing table test `TestPairReverts`** — hashes are 40-hex fixtures
  (`h('a')` = 40×`a`, etc.). Rows (input oldest-first → want pairs):
  - "git revert pairs by body line": `feat: x` (A); `Revert "feat: x"` + body `This reverts commit <A>.` (R) → `[{A,R,false}]`
  - "skill form pairs by Refs short hash": A; `revert: feat: x` + footer `Refs: <A[:7]>` → `[{A,R,false}]`
  - "hand-written pairs by subject": A `feat: x`; `revert: feat: x` → `[{A,R,false}]`
  - "subject picks the nearest earlier": A1 `feat: x`, A2 `feat: x`, R `revert: feat: x` → `[{A2,R,false}]`
  - "word revert alone is not a revert": `feat: add revert mechanism on project task` → `nil`
  - "fix with Refs to a commit in range is not a revert": A; `fix: y` + `Refs: <A>` → `nil`
  - "ambiguous Refs prefix ignored": A=`abc1234…`, B=`abc1234…` (different tails), `revert: z` + `Refs: abc1234` → `nil`
  - "ticket Refs ignored": A; `revert: other` + `Refs: #12` → `nil`
  - "target outside the range": `Revert "feat: x"` + body naming an absent hash → `nil`
  - "reapply cancels the revert, A stays": A; R1 (reverts A); R2 `Reapply "feat: x"` + body naming R1 → `[{R1,R2,true}]`
  - "chain ending in a revert": A; R1→A; R2→R1; R3→R2 → `[{R2,R3,true},{A,R1,false}]`
  - "second revert of the same commit": A; R1→A; R1b→A → `[{A,R1b,false}]`
  - "merge revert never pairs": M `Merge branch 'x'`; R body `This reverts commit <M>, reversing` → `nil`
  - "reapply of a merge revert pairs": M; R (merge form →M); R2 body →R → `[{R,R2,true}]`
  - "non-conventional reverted commit": `Update readme` (A); `Revert "Update readme"` + body →A → `[{A,R,false}]`
  - "CRLF body": R's body line ends `\r\n` → still pairs
  - "sha256 hash": 64-hex hashes → pairs

- [ ] **Step 2: Run** `go test ./internal/conventionalcommit/ -run TestPairReverts` — expect FAIL (undefined: PairReverts).
- [ ] **Step 3: Implement** `revert.go` per the Interfaces block and the algorithm above, reusing `Parse` for type and footers.
- [ ] **Step 4: Run** `go test ./internal/conventionalcommit/` — expect PASS.
- [ ] **Step 5: Commit** — `feat(conventionalcommit): pair reverts with the commits they undo`

---

### Task 2: Resolvers bump only unpaired commits

**Files:**
- Create: `internal/versioning/commits.go`, `internal/versioning/commits_test.go`
- Modify: `internal/versioning/semver/resolver.go:160-180` (resolveAuto), `semver/maintenance.go:68-80`,
  `semver/prerelease.go:100-115,178-188`, `semver/fixed.go:82-92`, `internal/versioning/perenv/auto.go:30-60,75-95`,
  `internal/versioning/calver/resolver.go:52-63`
- Modify tests whose mocks queue `--format=%B%x00` or CalVer's `rev-list --count`:
  `semver/resolver_test.go`, `semver/maintenance_test.go`, `semver/prerelease_test.go`,
  `perenv/resolver_test.go`, `calver/resolver_test.go`, `internal/app/resolver_test.go`,
  `internal/cmd/prerelease_test.go` (not `app/commit_check_test.go`: different code path)

**Interfaces:**
- Consumes: `conventionalcommit.Message`, `Pair`, `PairReverts` (Task 1).
- Produces:
  ```go
  // internal/versioning/commits.go
  type Commits struct {
      Messages []string // full messages of unpaired commits, newest-first (git log order)
      Total    int      // every commit in the range, paired or not
      // unexported: pairs, subject and short hash by full hash, for the error message
  }
  func CommitsSince(runner port.Runner, ref string) (Commits, error) // git log <ref>..HEAD --format=%H%x01%B%x00
  func (c Commits) AllRevertedError(ref string) error // nil unless Total > 0 && len(Messages) == 0; matches ErrNothingToRelease
  ```

Call-site rule, everywhere a resolver read `%B%x00` (or CalVer counted): `Total == 0` → the existing
"no commits since" error, unchanged; else `AllRevertedError` → return it; else use `Messages` where
`commits` was used. `BumpAuto` keeps its signature (perenv passes `Messages`). Remove
`semver.parseCommits` and `perenv.parseCommits` once unused.

- [ ] **Step 1: Write failing tests in `internal/versioning/commits_test.go`**
  - `TestCommitsSince_Args`: MockRunner; assert one call `git log v1.0.0..HEAD --format=%H%x01%B%x00`.
  - `TestCommitsSince_DropsPairs` (table): feat+its git revert+`fix: y` → `Messages == ["fix: y"]`, `Total == 3`;
    no pairs → all messages newest-first; empty output → `Total == 0`.
  - `TestAllRevertedError`: only a pair → `errors.Is(err, ErrNothingToRelease)` and the message equals
    `"no releasable commits since v1.0.0: every commit since then is reverted in the same release\n  - feat: x (aaaaaaa), reverted by bbbbbbb"`;
    a range with an unpaired commit → nil; `Total == 0` → nil.
- [ ] **Step 2: Run** `go test ./internal/versioning/ -run 'CommitsSince|AllReverted'` — expect FAIL.
- [ ] **Step 3: Implement** `commits.go`. Pair in oldest-first order (reverse the git log records), keep `Messages` newest-first.
- [ ] **Step 4: Run** — expect PASS.
- [ ] **Step 5: Write failing resolver tests** (MockRunner, new log format):
  - `semver/resolver_test.go` `TestResolve_RevertedFeatDoesNotBump` (table): `feat: x`+revert+`fix: y` from `v1.2.0` → `v1.2.1`;
    `feat!: x`+revert+`feat: z` → `v1.3.0`; only `feat: x`+revert → `ErrNothingToRelease` with the exact message.
  - `TestResolve_NoReleasableListsOnlyUnpaired`: `docs: a`+(feat+revert) with a `docs → none` override → message lists `docs: a` only.
  - `semver/maintenance_test.go`, `semver/prerelease_test.go`, `semver/fixed_test.go`: one all-pairs row each → exit-5 error.
  - `perenv/resolver_test.go`: semver-per-env and calver-per-env all-pairs rows → `ErrNothingToRelease`.
  - `calver/resolver_test.go` `TestResolve_AllRevertedSinceTag` → `ErrNothingToRelease`; and the existing
    "no commits since" rows now queue the log call instead of `rev-list --count`.
- [ ] **Step 6: Run** `go test ./internal/versioning/...` — expect the new rows FAIL, the migrated mocks too.
- [ ] **Step 7: Wire the call sites** per the call-site rule; update every listed test's mocked command/format (keep each row's assertion; never drop a row).
- [ ] **Step 8: Run** `go vet ./... && go test ./...` — expect PASS.
- [ ] **Step 9: Commit** — `feat(versioning): leave reverted pairs out of the bump`

---

### Task 3: Render the reverted commit marked, the revert folded in

**Files:**
- Modify: `internal/generators/native/group.go` (`groupCommits`, `overlayAuthorHandles`, `parsedCommit` gains `revertedBy *rawCommit`)
- Modify: `internal/generators/native/contributors.go` (`renderedCommits` counts `revertedBy` commits as shown)
- Modify: `internal/generators/native/templatemodel.go` (`tplCommit.RevertedBy *tplCommit`; `buildCommit` builds it, no nested `RevertedBy`)
- Modify: `internal/generators/native/blocks.tmpl` (`commit.message` marker + call; new `commit.revert` block)
- Modify: `internal/generators/native/render.go:41-43` (`notesDefaultBlocks["commit.message"]`: marker only)
- Modify: `internal/config/validate_rendering.go:110-114` (accept `commit.revert`; hint lists it alphabetically)
- Modify: `schema.json` (`commit.revert` next to `ticket`, description ≤300 chars), `docs/heraut.sample.yml` (comment near `commit.ticket`)
- Test: `group_internal_test.go`, `render_internal_test.go`, `contributors_internal_test.go`, `templatemodel_internal_test.go`,
  `plaintext_test.go`, `internal/config/validator_test.go`, `integration_test.go`

**Interfaces:**
- Consumes: `conventionalcommit.Message`, `Pair`, `PairReverts` (Task 1).
- Produces: template field `.RevertedBy` (a commit with the same fields as any commit, nil when not reverted); block `commit.revert` (receives `.RevertedBy`).

`groupCommits` change: before the loop, `PairReverts` over all commits; hide every `Revert`, and the
`Reverted` of a `Reapply` pair; for other pairs attach the revert to the reverted commit. Pairing runs
before the merge/fixup filter and `rendering.excludes`.

- [ ] **Step 1: Write failing tests**
  - `TestGroupCommits_RevertPairs` (table, group names + hashes + `revertedBy`): feat+git revert → one Features commit with `revertedBy` = R, no Revert group;
    feat+revert+reapply → feat unmarked, nothing else; revert of a commit not in range → stays under `◀️ Revert`;
    revert excluded by `rendering.excludes` → feat still marked; reverted feat excluded → nothing rendered.
  - Keep `TestGroupCommits_DefaultTaxonomy`'s git-revert row as is (its target is outside the range).
  - `TestOverlayAuthorHandles_RevertedBy`: the handle map overlays `revertedBy.AuthorHandle` too.
  - `TestRenderedCommits_IncludesRevert`: the revert's author is a new contributor.
  - `TestRenderChangelogSection_RevertedCommit`: exact line with URLs, handle and PR:
    `- *(ui)* [**reverted**] add more flowers - ([abc1234](https://github.com/acme/app/commit/abc1234…)) by @ada in [#12](…) (reverted in [def5678](…) by @grace in [#15](…))`;
    offline row (no handle/PR, no repo URL): `… - abc1234 (reverted in def5678)`; breaking row: `[**reverted**] [**breaking**] `.
  - `TestRenderChangelogSection_RevertBlockOverride`: `commit.revert: "↩ {{ .ShortHash }}"` → line ends `↩ def5678`.
  - `TestRenderChangelogSection_RevertedWithCustomCommitMessage`: a `commit.message` override without `.RevertedBy` renders the feat plainly and no revert line.
  - `TestRenderNotesSection_RevertedMarkerOnly`: notes line is `- [**reverted**] add more flowers`.
  - `TestPlainText_RevertedMarker`: `[reverted]` survives `--format text`.
  - `TestValidate_RenderingTemplatesRevertValid` (like `…TicketValid`).
- [ ] **Step 2: Run** `go test ./internal/generators/native/ ./internal/config/` — expect FAIL.
- [ ] **Step 3: Implement** per the Files list and the Global Constraints' block text.
- [ ] **Step 4: Run** `go test ./...` — expect PASS (schema description ≤300 chars; run the full suite after the last schema edit).
- [ ] **Step 5: Commit** — `feat(generators/native): mark commits reverted in their release`

---

### Task 4: Lane A e2e scenarios

**Files:**
- Create: `e2e/revert_pairs_test.go`

Commits in these scenarios change a file (`r.WriteFile` + `r.Git("add", …)` + `r.Git("commit", …)`) so that
`r.Git("revert", "--no-edit", "HEAD")` has something to revert. Assert stdout, the literal exit code and
`CHANGELOG.md`.

- [ ] **Step 1: Write the scenarios** (table where they share setup):
  - "git revert in the same release": `v1.0.0`, `feat: add flowers`, its `git revert`, `fix: water` → `heraut release --dry-run` / `version next` gives `1.0.1`; changelog has `[**reverted**] add flowers` with `(reverted in <short>)`, no Revert section.
  - "skill form": `git revert --no-commit` then `revert: feat: add flowers` + `-m "Refs: <sha>"` → same result.
  - "only a pair": `heraut version next` exits **5**, stdout/stderr carries the exact first line.
  - "revert of an earlier release's commit": feat released in `v1.0.0`, reverted after → Revert section, patch.
  - "calver only a pair": CalVer config, testclock binary → exit 5.
- [ ] **Step 2: Run** `go test ./e2e/ -run RevertPairs` — expect PASS against the Task 1–3 build (they are new behaviour tests written after the units; if one fails, fix the root cause).
- [ ] **Step 3: Commit** — `test(e2e): reverted pairs in one release`

---

### Task 5: Docs, generated reference, roadmap

**Files:**
- Modify: `docs/specs/02-configuration.md` (revert note near line 790: pairing), `docs/specs/03-commands.md` (exit 5 condition), `docs/specs/04-versioning.md` (bump table: pairs contribute nothing), `docs/specs/05-generators-and-platforms.md` (classification near line 72; `commit.revert` block and `RevertedBy` near 105-135)
- Modify user pages (no ADR/spec links, synthetic names, output from the built binary): `docs/concepts/changelog-content.md`, `docs/guides/template-customization.md`, `docs/guides/commit-conventions.md`, `docs/reference/exit-codes.md`; `internal/skill/SKILL.md` only if its revert rule needs a word
- Run: `mise run docs:gen` (regenerates `docs/reference/configuration.md`)
- Modify: `docs/tasks/roadmap.md` T568 → `[x]` with the completion note (decisions, deviations: no verbose line; notes line marker-only)

- [ ] **Step 1:** Update the specs, then `grep -rn -i 'revert' README.md docs/*.md docs/guides docs/concepts docs/heraut.sample.yml` and fix every hit that contradicts the new behaviour.
- [ ] **Step 2:** `mise run build`, run each new example against `./heraut`, paste real output.
- [ ] **Step 3:** `mise run docs:gen`; `go test ./...` — expect PASS (`TestDocumentationLinks`, generated-reference staleness test).
- [ ] **Step 4:** Flip T568 and write its note.
- [ ] **Step 5: Commit** — `docs: reverted commits are marked and leave the bump` (then `docs(roadmap): close T568` if separate)
