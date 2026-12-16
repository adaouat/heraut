# Spec 02 — Configuration (`.heraut.yml`)

This spec covers every field in `.heraut.yml`, the configuration file that controls how
`heraut` versions, generates changelogs, and publishes releases.

For design rationale see the ADRs at [`../adr/`](../adr/).

## IDE autocomplete

Add the schema comment at the top of your file to get inline validation and
autocompletion in VS Code, IntelliJ, and any editor with YAML Language Server support:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/adaouat/heraut/<version>/schema.json
```

`<version>` is the exact tag your `heraut` binary was built from (e.g. `v0.58.0`) — `heraut
init` fills it in automatically, pinning the schema to the version you're running so
autocomplete never drifts ahead of your actual config surface. A `dev` build (no version
embedded) falls back to `main`.

Run `heraut init` to generate a pre-filled file interactively, or
`heraut init --defaults` for a non-interactive opinionated default.

## File discovery

Heraut looks for the config file in this order
([ADR-0005](../adr/0005-config-file-discovery.md)):

1. `--config <path>` if passed explicitly
2. `HERAUT_FILE` environment variable if set
3. `.config/heraut.yml` if the file exists
4. `.heraut.yml` (default fallback)

The first match wins. `HERAUT_FILE` is useful in CI/CD environments where injecting an
env var is easier than passing a CLI flag. `heraut init` writes to `.config/heraut.yml`
if `.config/` already exists, otherwise to `.heraut.yml`.

## Top-level structure

```yaml
version: "1"          # required — schema version, currently only "1"

versioning: ...       # required — how the next version is determined
changelog: ...        # optional — how to generate and commit CHANGELOG.md
release: ...          # optional — release notes + where to publish, together
environments: ...     # optional — per-environment overrides for versioning/changelog/release
commits: ...           # optional — commit type set, scopes, tickets, enrichment forge/policy
rendering: ...         # optional — global exclude rules + template-block snippets + trailer rules
forges: ...            # optional — code-hosting platforms for publishing and/or enrichment
hooks: ...             # optional — shell commands run at points in the release lifecycle
git: ...               # optional — push options for the changelog commit and the tag pushes
```

| Field          | Required | Description                                                                                                                |
|----------------|----------|----------------------------------------------------------------------------------------------------------------------------|
| `version`      | Yes      | Schema version. Only `"1"` is valid.                                                                                       |
| `versioning`   | Yes      | Version resolution strategy and options.                                                                                   |
| `changelog`    | No       | Changelog generator. When present, heraut generates and commits `CHANGELOG.md` during release.                             |
| `release`      | No       | Release notes generator and target platforms. Without it, `heraut release` tags only.                                     |
| `notes`        | No       | Settings for `heraut notes` (template, rendering), separate from the published release notes (see § `notes` below). |
| `environments` | No       | Per-environment settings (versioning and content). Only valid with `semver-per-env` or `calver-per-env`. |
| `commits`      | No       | Conventional-commit type set, scopes, tickets, and enrichment forge/policy (see § `commits` below). |
| `rendering`    | No       | Global content-output overrides: exclude rules, template-block snippets, and footer-trailer rendering rules (see § `rendering` below). |
| `forges`       | No       | Code-hosting platforms heraut talks to for publishing and/or commit enrichment (see § `forges` below). |
| `hooks`        | No       | Shell commands run at points in the release lifecycle (see § `hooks` below). |
| `git`          | No       | `--push-option` values for the commit and tag pushes (see § `git` below). |

### Design principles

- **Root config is the default**; environment blocks are shallow-merged overrides.
- **`release:` presence is one atomic intent** — notes generation and publishing always
  happen together, root or per-environment; there is no config-expressible way to get one
  without the other (see § `release` below and [ADR-0046](../adr/0046-release-block-atomicity.md)).
- **The config surface is closed, not opaque** — every key under `forges:` and
  `release.targets[]` is a typed field on `Config` and listed in `schema.json`
  (`additionalProperties: false`); an unrecognized driver-specific key is a parse error,
  not a pass-through.
- **Unknown keys fail validation** — the schema is strict; typos surface immediately. The error names
  the key's place and the key probably meant (`unknown key "tag_prefx" in versioning — did you mean
  "tag_prefix"?`).
- **Booleans are `true` or `false`** — YAML 1.1's `yes`, `no`, `on` and `off` (quoted or not) are
  refused for a boolean key, as the schema refuses them.
  See [ADR-0006](../adr/0006-config-naming-generator-platform.md) for the platform naming
  convention (`platform: …`).

## `versioning`

```yaml
versioning:
  strategy: semver    # required
```

| Field             | Required    | Default                                  | Description                                                                                                                                                                                                                |
|-------------------|-------------|------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `strategy`        | Yes         | —                                        | One of: `semver`, `calver`, `semver-per-env`, `calver-per-env`.                                                                                                                                                            |
| `tag_prefix`          | No          | `"v"` (semver), `""` (calver)            | Tag prefix prepended to the version string. Set to `""` to produce bare version tags.                                                                                                                                      |
| `initial_version` | No          | `"0.1.0"`                                | Version used when no tags exist yet. SemVer strategies only.                                                                                                                                                               |
| `bump`            | No          | `"auto"`                                 | `auto` — infer bump from conventional commits. `manual` — requires `--set-version` flag at runtime. SemVer strategies only. The object form adds `overrides`, `stay_at_v0` and `confirm_major` ([Spec 04 § Bump-level overrides](04-versioning.md#bump-level-overrides) and the two sections after it).                                                                                                    |
| `format`          | CalVer      | —                                        | CalVer format string (see [Spec 04 — Versioning § CalVer format tokens](04-versioning.md#calver-format-tokens)). Required for `calver` and `calver-per-env`.                                                               |
| `sprint`          | Conditional | —                                        | Current sprint number. Required when `format` contains the `SPRINT` token. Advance with `heraut version sprint bump`.                                                                                                      |
| `tag_format`      | No          | —                                        | Common tag format for all environments (per-env strategies). `{env}` is replaced with the environment name; `{version}` with the resolved version; `{build}`, when present, must directly follow `+` (SemVer build metadata — see below). Per-environment `tag_format` overrides this.                            |
| `tag_type`        | No          | `annotated`                              | Git tag type: `annotated` (default) creates tags with `-a -m <commit_message>` so they carry a tagger, timestamp, and message. `lightweight` creates bare ref tags (`git tag <tag>`).                                     |
| `commit_message`  | No          | `"chore(release): ${version}"`           | Template for the changelog commit's message, and — when `tag_type` is `annotated` — the tag's own annotation message too. `${version}` is substituted with the resolved version.                                        |

**Git-level tag signing overrides `tag_type`.** If the repository's own `git config
tag.gpgSign` is `true`, heraut creates a signed tag (`git tag -s`) regardless of
`versioning.tag_type` — signing is checked first. This is not a heraut config option; set
or unset `tag.gpgSign` at the git level to control it.

**Changing `commit_message`'s prefix affects the default changelog exclude.** The built-in
default excludes (§ `rendering.excludes` below) include a regex scoped to the literal
`chore(release):` prefix, so the release commit itself never appears as an entry in the
rendered changelog. If you change `commit_message` to a different prefix, add a matching
`rendering.excludes` entry yourself — otherwise the release commit will show up in the next
changelog.

See [Spec 04 — Versioning](04-versioning.md) for strategy-specific behaviour.

### Strategy: `semver`

```yaml
versioning:
  strategy: semver
  tag_prefix: "v"             # produces tags like v1.2.3
  initial_version: "0.1.0"
  bump:
    mode: auto
```

### `versioning.branches`

`semver` strategy only. An ordered list of `{name, range?}` entries naming the release and
maintenance branches (ADR-0065). Absent, every branch behaves as before.

```yaml
versioning:
  strategy: semver
  branches:
    - name: main                 # release branch
    - name: release/1.3          # maintenance branch, explicit range
      range: 1.3.x               # >=1.3.0 <1.4.0 (patch only)
    - name: "release/*"          # maintenance branch, range derived per matched branch
```

| Field   | Required | Description                                                                                                  |
|---------|----------|--------------------------------------------------------------------------------------------------------------|
| `name`  | Yes      | An exact branch name, or a glob in `path.Match` syntax (`*` does not cross `/`).                              |
| `range` | No       | `N.x` (`>=N.0.0 <(N+1).0.0`, patch and minor bumps) or `N.N.x` (`>=N.M.0 <N.(M+1).0`, patch bumps only).     |

The entry, not the branch, determines the type:

| Entry                    | Type                                                       |
|--------------------------|------------------------------------------------------------|
| has `range`              | maintenance branch, that range                             |
| glob `name`, no `range`  | maintenance branch, range derived from the matched branch  |
| glob `name`, matched branch ends in `N.N.N` | version branch: the branch name is the version |
| exact `name`, no `range` | release branch (today's behaviour)                         |

Range derivation takes the branch name's last `/`-separated segment and accepts `N.x`, `N.N.x`
or `N.N`, with one optional leading `v` (`release/1.3` and `release/1.3.x` give `1.3.x`;
`release/1.x` gives `1.x`). An exact branch literally named `1.3.x` is a release branch unless it
sets `range:`.

A last segment of the form `N.N.N` (`release/7.8.0`, `release/v7.8.0`; no leading zeros) under a glob
entry without `range` is a **version branch** (T348): heraut cuts exactly that version (`v7.8.0`),
commits never bump it, `--pre-release rc` numbers `v7.8.0-rc.1`, `-rc.2`, … (each repeat of a label needs a new commit), and once the final
exists a plain release or a further pre-release is refused (a repeat build is `--set-version 7.8.0
--set-build-id <id>`). `--set-version` with another version is allowed and warns. A warning is also
printed when a higher SemVer release is already merged into the branch. Exact-name entries are
never version branches.

Load-time validation: only valid under `strategy: semver`; every entry has a non-empty `name`;
globs compile under `path.Match`; `range` parses as `N.x` or `N.N.x`; explicit ranges are unique
across entries; unknown keys inside an entry are rejected.

### Strategy: `calver`

```yaml
versioning:
  strategy: calver
  format: "YYYY.MM.PATCH"   # e.g. 2026.05.0, 2026.05.1
  tag_prefix: ""
```

### Strategy: `semver-per-env`

Each environment has its own tag namespace and versioning policy. Typically one
environment drives version computation (`bump: auto`) and others receive promoted
copies (`bump: promote`).

```yaml
versioning:
  strategy: semver-per-env

environments:
  dev:
    tag_format: "dev/{version}"    # tags: dev/1.0.0, dev/1.0.1
    branch: develop
    bump: auto
  staging:
    tag_format: "staging/{version}"
    branch: main
    bump: promote
    source: dev                    # promotes from dev (explicit, see § Bump modes)
  prod:
    tag_format: "prod/{version}"
    branch: main
    bump: promote
    source: staging                # chains: prod ← staging ← dev
```

### Strategy: `calver-per-env`

Same multi-environment model as `semver-per-env` but with CalVer versioning. The
`bump: auto` environment increments from the clock; the `bump: promote` environment
copies the version from its source. No conventional commit parsing.

```yaml
versioning:
  strategy: calver-per-env
  format: "YYYY.MM.PATCH"

environments:
  dev:
    tag_format: "dev/{version}"    # dev/2026.05.0
    bump: auto
  prod:
    tag_format: "prod/{version}"   # prod/2026.05.0
    bump: promote
```

## Per-environment fields (`environments.<name>`)

Used inside `environments.<name>` for `semver-per-env` and `calver-per-env`. All fields
are optional unless noted.

### Versioning fields

| Field        | Required      | Default | Description                                                                                                                                           |
|--------------|---------------|---------|-------------------------------------------------------------------------------------------------------------------------------------------------------|
| `bump`       | Yes (per-env) | —       | `auto` or `promote` (see § Bump modes).                                                                                                               |
| `tag_format` | Conditional   | —       | Tag format for this environment. Must contain `{version}`. Overrides `versioning.tag_format` when set. Required if no common `tag_format` is defined. |
| `branch`     | No            | —       | Branch this environment is operated from. **Enforced**: heraut refuses `--env <env>` on `version next`/`version current` unless the current git branch matches, and on `release`/`changelog` unless the current git branch matches or `--dry-run` is passed (the guard is skipped in dry-run for those two commands only). On a detached `HEAD` (a CI checkout) the current branch is the one the CI job runs for, read as for `versioning.branches` ([Spec 04 § Maintenance branches](04-versioning.md#maintenance-branches)): `CI_COMMIT_BRANCH`, `GITHUB_REF_NAME` (branch refs only) or `BUILD_SOURCEBRANCH` (`refs/heads/` refs only); with none of them, it is `HEAD` and the guard refuses. Bypass with `--force`. **Omit (or leave empty) to impose no branch restriction** — the default. Also consumed by `--env auto` (see [Spec 03 — Commands](03-commands.md#heraut-release)), which resolves the active environment from the current branch instead of naming one explicitly. |
| `source`     | No            | —       | Source environment for `bump: promote`. See § Bump modes → promote.                                                                                   |

### Content fields

| Field               | Default | Description                                                                                                                                                               |
|---------------------|---------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `disable_changelog` | `false` | When `true`, skips changelog generation and the git commit for this env. If `--tag` is also requested, the tag is still created. Takes precedence over `changelog:` when both are set. |
| `disable_release`   | `false` | When `true`, turns off the entire `release:` behavior for this env — notes generation *and* publishing, together, since the two can no longer be split (see § `release` below). Takes precedence over `release:` when both are set. |
| `changelog`         | —       | Override the root `changelog` for this env. Deep-merges field-by-field (see § Content override semantics). Absent means use the root default.                              |
| `release`           | —       | Override `release.notes` (deep-merge) and/or `release.targets` (replace) for this env (see § Content override semantics below).                                            |
| `git`               | —       | Override `git.push_options.commit` and/or `git.push_options.tag` for this env, each list replacing the root one; `[]` clears it (see § `git` below). |

### Content override semantics

Per-environment `changelog` and `release.notes` blocks **deep-merge** field-by-field over
the root driver ([ADR-0019](../adr/0019-perenv-content-driver-merge.md)): a field you set
per-env wins; a field you omit inherits from the root. So you can override just one field:

```yaml
changelog:
  tag_pattern: "^v[0-9]+"  # include only v* tags
  output: CHANGELOG.md

environments:
  prod:
    changelog:
      tag_pattern: "^v[0-9]+_prod$"  # prod-only tags
      # output inherits from root
```

**Limitation:** because an empty field inherits, a per-env block cannot blank out a value
the root sets (there is no explicit "unset").

`disable_changelog` / `disable_release: true` take precedence over `changelog:` / `release:`
when both are set on the same env.

**Lists stay replace** — `release.targets` is replaced wholesale per env (merging lists
is ambiguous); absent means use the root list:

| Sub-field         | Absent in env               | Present in env                |
|-------------------|------------------------------|--------------------------------|
| `release.targets` | Use root `release.targets`  | Replace entirely for this env |
| `release.notes`   | Use root `release.notes`    | **Deep-merge** over root       |
| `git.push_options.commit` / `.tag` | Use the root list | Replace that list for this env; `[]` clears it |

Setting contradictory flags (e.g. `disable_changelog: true` and `changelog:` on the same
env) produces a non-zero exit from `heraut check config` with an actionable hint
explaining which field to remove.

### Bump modes

#### `auto`

Resolves the latest tag for this environment (by SemVer or CalVer order, not
lexicographically), then computes the next version:

- **SemVer**: reads conventional commits since the latest tag and applies the
  appropriate bump level (patch / minor / major).
- **CalVer**: advances from the current date. `PATCH` resets to `0` when the calendar
  period changes; otherwise it increments by one. Commits are not read.

#### `promote`

Resolves the latest tag of the source environment, extracts the bare version, and
re-renders it under this environment's `tag_format`.

Example: source `dev/1.2.3` → destination `prod/1.2.3`.

**Source resolution** — the `source:` field controls which environment is promoted from
(see [ADR-0008](../adr/0008-promote-source-env.md)):

| `source` value                  | Behavior                                                                |
|---------------------------------|-------------------------------------------------------------------------|
| Omitted, exactly one `auto` env | Uses that env automatically (backward-compatible)                       |
| Omitted, multiple `auto` envs   | **Config error** — add `source:` to disambiguate                        |
| Omitted, zero `auto` envs       | **Config error** — add an `auto` env or set `source:` explicitly        |
| Set to an env name              | Promotes from that env regardless of its `bump` mode (enables chaining) |

Setting `source` to a `promote` env enables **chaining**: `prod` promotes from `staging`,
which itself promotes from `dev`. Each hop is an independent promotion decision guarded
by the same E001/E002/E003 checks.

**Promotion guards** ([ADR-0007](../adr/0007-version-promotion-error-handling.md)) —
three hard-fail conditions are checked before any tag is created:

| Code | Condition                                                      | Bypassed by `--force`?    |
|------|----------------------------------------------------------------|---------------------------|
| E001 | The target tag already exists                                  | No — stops before anything is written (ADR-0081) |
| E002 | The destination is already ahead of the candidate (regression) | Yes                       |
| E003 | The source environment has no tags yet                         | No — nothing to promote   |

### Common `tag_format`

Instead of repeating `tag_format` on every environment, set it once at the `versioning`
level using the `{env}` token:

```yaml
versioning:
  strategy: semver-per-env
  tag_format: "{env}/{version}"    # expands to dev/1.0.0, prod/1.0.0, etc.

environments:
  dev:
    bump: auto
  prod:
    bump: promote
```

A per-environment `tag_format` always overrides the common one.

**Changelog headings are cleaned automatically.** Whatever surrounds `{version}` in `tag_format`
(an `{env}` or `{build}` token, or the same text spelled out, as in `prod/{version}`) is stripped from
the version heading, leaving just the version; only a plain `{version}` or `v{version}` is left as is: `prod/1.0.0` → `1.0.0`, `2026.3.0_prod` → `2026.3.0`,
`uat/7.4.1+158404` → `7.4.1` (SemVer pre-release preserved: `7.4.1-rc.1`). Compare links
still use the full tags.

### `{build}` token — CI build IDs

`tag_format` supports a third token, `{build}`, for pipelines that append a CI build
number to the tag (common in mobile projects):

```yaml
versioning:
  strategy: semver-per-env
  tag_format: "{env}/{version}+{build}"  # e.g. uat/7.4.1+158404
```

`{build}` must directly follow `+`: SemVer treats anything after `-` as a pre-release,
which sorts *below* the release. heraut rejects any other placement with a config error
(ADR-0064).

`{build}` is populated by the `--set-build-id <id>` flag on `heraut changelog`, `heraut release` and `heraut version next`:

```bash
heraut changelog --tag --env uat --set-version 7.4.1 --set-build-id $CI_PIPELINE_ID
heraut release         --env uat --set-version 7.4.1 --set-build-id $CI_PIPELINE_ID
heraut version next    --env uat --set-version 7.4.1 --set-build-id $CI_PIPELINE_ID   # prints uat/7.4.1+158404
```

**Constraints:**

- `--set-build-id` requires `--set-version` — build IDs come from CI, not from commit analysis.
- If `{build}` appears in `tag_format` but `--set-build-id` is not passed, heraut exits with
  a configuration error (exit code 2) — the same code whether or not `--set-version` was given.
- Build IDs must not contain `/` or whitespace (git tag constraint). `--set-build-id` rejects
  an invalid value up front with an actionable error.
- Under `semver`/`semver-per-env`, `{build}` always follows `+`, so the build ID is SemVer
  build metadata: it must be dot-separated `[0-9A-Za-z-]` identifiers, and the composed
  `<version>+<build id>` must itself parse as valid SemVer — heraut rejects anything else with
  a config error naming `--set-build-id` (ADR-0064). `calver`/`calver-per-env` keep only the
  `/`-and-whitespace check above; a zero-padded CalVer build ID is not SemVer build metadata.
- Internally, the changelog range comparison treats `{build}` as a non-capturing wildcard,
  so existing tags like `uat/7.4.0+155391` correctly yield version `7.4.0` when computing
  the commit range.

**Scope:** the `{build}` flow is supported by `heraut changelog --set-build-id`,
`heraut release --set-build-id` and `heraut version next --set-build-id`. With a `tag_format` that
contains `{build}`, an invocation that infers the tag from git history cannot render one (no build ID
is available) and will error:

| Command | Status |
|---|---|
| `heraut changelog --tag --set-version … --set-build-id …` | ✅ supported |
| `heraut release --set-version … --set-build-id …` | ✅ supported |
| `heraut version next --set-version … --set-build-id …` | ✅ supported — prints the tag, no side effects |
| `heraut version current --env <env>` | ✅ raw tag; add `--bare` for the stripped version (`7.4.1`) |

`heraut release --set-build-id` publishes **one platform release per build** — intentional for
build-per-release teams. Passing both `--set-version` and `--set-build-id` is the explicit opt-in;
heraut does not guard or warn (mirrors `changelog --set-build-id`).

**Changelog note:** Native generates one section per tag boundary. Multiple builds
of the same semantic version produce multiple sections with the same heading. For a clean
per-version changelog, set `disable_changelog: true` on UAT environments and only
generate the changelog on the production/main release. Use `tag_pattern` scoped to the
production env; heraut automatically strips the env prefix and build ID from version
headings (`[uat/7.4.1+158404]` → `[7.4.1]`).

## `changelog`

Controls how `CHANGELOG.md` is generated and committed.

```yaml
changelog:
  output: CHANGELOG.md    # optional, defaults to CHANGELOG.md
  tag_pattern: "dev/*"    # optional, for prefixed-tag strategies
  template: path/to/my-template.tmpl  # optional, custom Go template
```

When `changelog` is present, heraut generates the changelog and commits it to the
release branch as part of `heraut release`. Omit this block entirely to skip changelog
generation. The commit ownership is described in
[ADR-0012](../adr/0012-changelog-commit-ownership.md).

See § Content generation below for native generator fields.

## `notes`

Configures [`heraut notes`](03-commands.md#heraut-notes).

```yaml
notes:
  template: .config/heraut/notes.tmpl   # optional full template file
  rendering:
    templates:
      release:
        section: "## {{ .Version }}"    # add a heading
      commit:
        message: "- {{ .Description }} ({{ .ShortHash }})"
```

The block has two keys, `template` and `rendering` (the same `templates` and `excludes` as the
global [`rendering`](#rendering) block). It has no `output` and no `tag_pattern`: the command writes
no managed file and takes its range from the tag, so any other key is a configuration error with a
line number. Omit the block, or leave it empty, for the defaults.

The built-in blocks differ from the changelog's: `release.section` is empty (no heading) and
`commit.message` is `- *(scope)* [**breaking**] Description` followed by any ticket links, without the
hash, author or PR reference. The layers, lowest to highest: those built-ins, the global
`rendering.templates` (a project-wide `commit.message` override therefore reaches the notes too),
`notes.rendering.templates`, then `notes.template` (or `--template`). The root block is `changelog`, so
every changelog block override applies.

## `release`

Controls release notes generation and where releases are published — together, as one
atomic intent ([ADR-0046](../adr/0046-release-block-atomicity.md)). `release:` presence,
however minimal, always means "generate release notes and publish them"; there is no
config-expressible way to get one without the other, root or per-environment.

```yaml
release: {}   # generate notes with native defaults, publish to the resolved forge
```

Two states only:

- **`release:` present, even empty (`release: {}`)** — notes are generated (`release.notes`,
  if set, supplies rendering overrides — see § Content generation below; a nil `notes:`
  default-populates to the same effective config as an explicit `notes: {}`) and the release
  is published to every entry in `release.targets`, or, when `targets` is omitted/empty, to
  the single resolved forge (zero-config publishing; see § Identity resolution under
  § `forges` below). This is the common CI shape: no `forges:`, no `release.targets`,
  `release: {}`. On GitHub Actions, `GITHUB_TOKEN` exported to the step is enough: with no
  `token_env`, the GitHub driver reads `GH_TOKEN`, then `GITHUB_TOKEN` (Spec 05 § GitHub). On
  GitLab CI the driver uses `CI_JOB_TOKEN` directly (see `inCIAutologin` in the GitLab driver).

- **`release:` omitted entirely** — no notes, no publish: `heraut release` tags only (changelog,
  commit, tag, push), even when a forge auto-detects, and warns that publishing is off. A
  `release:` block, by contrast, requires at least one **resolvable** publish destination — an
  explicit `release.targets` entry, or a forge that auto-detects; with none, `heraut release` is a
  configuration error.

`release.notes` is a rendering-customization sub-block, not an on/off toggle — set fields
there (`template`, `tag_pattern`, etc.) to override native's defaults for the release-notes
render; it cannot disable notes generation, or publishing, on its own. The only way to turn
off release behavior for one environment is `disable_release: true` (see § Per-environment
fields above), which disables both together.

### `release.assets`

A top-level (root `release`) list of glob patterns for files to attach to every target that
doesn't declare its own `assets:` (see § `release.targets[]` below — a target's own `assets:`
overrides this entirely for that target, no merging). Every pattern must match at least one
file, whether it came from here or from a target's own `assets:` ([ADR-0076](../adr/0076-a-release-asset-pattern-must-match-a-file.md)):
a pattern matching nothing aborts `heraut release` (Runtime exit code, like the outside-the-repository refusal) right after the `post_bump`
hooks, before the changelog commit, the tag or any push, so a typo cannot publish a release without
its files. A `--dry-run` only warns, since hooks do not run in it.

Files built by a hook that runs after that point (`pre_changelog`, `pre_tag`, `post_tag` or
`pre_release`) do not exist yet when the check runs. Either build them in a `post_bump` hook, or set
`allow_missing_assets: true` on the root `release` block: a pattern matching nothing then warns at
publish time and is skipped, as it did before ADR-0076. The flag applies to `release.assets` and to
every target's `assets`; it is not overridable per target or per environment.

```yaml
release:
  assets:
    - dist/myapp_*
```

### `release.targets[]`

`release.targets` is the publishing surface ([ADR-0044](../adr/0044-publishing-config-unification.md)).
Each entry references a `forges[].name` (see § `forges` below) and carries only publish
behaviour:

```yaml
release:
  targets:
    - forge: gitlab-saas   # → forges[].name; optional when exactly one forge is configured
      draft: false          # GitHub only
      assets:                # optional — overrides release.assets entirely for this target
        - "dist/myapp_*"
```

| Field        | Required                              | Default | Description                                                                                    |
|--------------|----------------------------------------|---------|--------------------------------------------------------------------------------------------------|
| `forge`      | Conditional                            | —       | References a `forges[].name`. Optional when exactly one forge is configured/resolved; required when more than one is configured. |
| `draft`      | No                                      | `false` | Create the release as a draft. GitHub only: on a target whose forge is GitLab it is a config error, since a GitLab release is published at once. |
| `assets`     | No                                      | —       | Target-specific glob patterns. When set, overrides `release.assets` entirely for this target (no merging). Every pattern must match a file unless `release.allow_missing_assets` is set, same as `release.assets` (see § `release.assets` above). |

There is no `prerelease` field: GitHub's `--prerelease` flag is derived automatically from the
resolved version — a SemVer pre-release (e.g. `1.4.0-rc.1`) publishes as a pre-release, a final
never does ([ADR-0064](../adr/0064-semver-v2-compliance.md); see Spec 05 § GitHub for the exact
rule).

Publishing constructs the existing GitHub/GitLab drivers from the resolved
`forges[].name` identity — host, project/repository, and token are inherited from the same
CI/git-origin auto-detection that drives enrichment (§ Identity resolution below), so a
target typically needs no more than `forge:` (or nothing at all, in the single-forge case).

Multi-instance publishing (same platform type, multiple hosts — [ADR-0025](../adr/0025-multi-instance-platforms.md))
is expressed as multiple `forges:` entries, each referenced by its own `release.targets`
entry:

```yaml
forges:
  - name: gitlab-saas
    platform: gitlab
    project: acme/widget
  - name: gitlab-internal
    platform: gitlab
    project: tools/widget-mirror
    base_url: https://gitlab.example.com
    token_env: GITLAB_INTERNAL_TOKEN

release:
  targets:
    - forge: gitlab-saas
    - forge: gitlab-internal
```

## `forges`

A top-level **`forges:`** list — each entry is one code-hosting platform heraut talks to:
**connection and identity only** ([ADR-0043](../adr/0043-forge-abstraction.md),
[ADR-0044](../adr/0044-publishing-config-unification.md)). A forge does not itself say what
to publish or draft — that lives on `release.targets[]` (see above) — and it is not the
enrichment source, either — that is `commits.enrichment_forge` (see below). `forges:` is
entirely optional in the common case, since heraut auto-detects a single forge from the CI
environment or the git remote when the block is omitted.

```yaml
forges:
  - name: gitlab-saas          # referenced by release.targets[].forge and commits.enrichment_forge
    platform: gitlab           # github | gitlab | azure_devops
    project: group/subgroup/project
    api_mode: rest              # rest (default) | graphql
```

### Fields

| Field         | Required | Default              | Description                                                                                          |
|---------------|----------|-----------------------|-------------------------------------------------------------------------------------------------------|
| `name`        | Yes      | —                     | Unique identifier for this forge entry within `forges:`, referenced by `release.targets[].forge` and `commits.enrichment_forge`. |
| `platform`    | Yes      | —                     | One of: `github`, `gitlab`, `azure_devops`.                                                            |
| `project`     | No       | Inferred (see below)  | GitLab project path (`namespace[/subgroup]/repo`). For `azure_devops`, `organization/project`. A config error on a `github` forge, which uses `repository`. |
| `repository`  | No       | Inferred (see below)  | GitHub repository (`owner/repo`). For `azure_devops`, the repository name. A config error on a `gitlab` forge, which uses `project`. |
| `base_url`    | No       | Per-type default (see below) | Web base URL of the forge instance, e.g. `https://gitlab.example.com` for a self-hosted instance. |
| `api_url`     | No       | Derived from `base_url` | API root, when it differs from the one derived from `base_url` (a proxy, a separate API host). Both PR/MR enrichment and publishing (GitHub, GitLab) call it; links keep `base_url`. |
| `api_mode`    | No       | `rest`                | `rest` or `graphql` — see § `api_mode` trade-off below.                                               |
| `token_env`   | No       | Per-type default (see below) | Env var holding the API token.                                                                 |

Only `name` and `platform` are required. `project`/`repository`, `base_url`, `api_url`, and
`token_env` are all filled in when omitted — see § Identity resolution.

### Identity resolution

Each field of a `forges:` entry (or, with no `forges:` block at all, the single
auto-detected forge) is resolved in this precedence order, stopping at the first source
that supplies a value:

1. **Explicit config** — the value set directly on the `forges:` entry.
2. **CI environment** — when the entry's `platform` matches the CI system detected from
   ambient environment variables, and the entry names no `base_url` or one with the CI host's
   origin (scheme, host, port; case and a trailing slash ignored). An entry whose `base_url` names
   another instance takes nothing from CI, the token above all: a self-hosted GitLab entry run in
   a gitlab.com job keeps its own `token_env`, and a GitHub Enterprise entry run on a github.com
   runner reads `GH_ENTERPRISE_TOKEN`, never that runner's `GITHUB_TOKEN`:

   | CI system    | Marker           | Host             | API URL            | Project/repo         | Token            |
   |--------------|------------------|-------------------|---------------------|-----------------------|------------------|
   | GitLab CI    | `GITLAB_CI`      | `CI_SERVER_URL`   | `CI_API_V4_URL`     | `CI_PROJECT_PATH`     | `CI_JOB_TOKEN`   |
   | GitHub Actions | `GITHUB_ACTIONS` | `GITHUB_SERVER_URL` | `GITHUB_API_URL`  | `GITHUB_REPOSITORY`   | `GITHUB_TOKEN`   |
   | Azure Pipelines | `TF_BUILD`    | `SYSTEM_COLLECTIONURI` | —              | `SYSTEM_TEAMPROJECT`  | `SYSTEM_ACCESSTOKEN` |

   Detection checks GitLab, then GitHub, then Azure, and stops at the first marker present.

   Azure's values take the shape of a `forges:` entry, so a field set in config and one filled from
   CI never name the organization twice: the last path segment of `SYSTEM_COLLECTIONURI` is the
   organization (`https://dev.azure.com/myorg/` gives `base_url: https://dev.azure.com` and
   `project: myorg/<team project>`); a legacy `https://myorg.visualstudio.com/` resolves to
   `https://dev.azure.com` the same way. On Azure DevOps Server the collection plays the
   organization's part: `https://ado.example.com/tfs/DefaultCollection/` gives
   `base_url: https://ado.example.com/tfs` and `project: DefaultCollection/<team project>`.

   A GitHub entry's API URL is the exception: with no `api_url` in config it is derived from the
   resolved host by the same rule publishing uses ([ADR-0077](../adr/0077-github-publish-transport.md),
   Spec 05 § GitHub). `GITHUB_API_URL` applies only when `GITHUB_SERVER_URL` has the same origin as
   that host, so a GitHub Enterprise forge run on a github.com runner keeps its own API; otherwise
   the root is `https://api.github.com` for github.com, `https://api.<host>` for a `*.ghe.com`
   tenant and `<host>/api/v3` for GitHub Enterprise Server. PR enrichment and publishing therefore
   always query the same instance.
3. **`git remote get-url origin`** — when the origin host is a known public host
   (`github.com`, `gitlab.com`, Azure DevOps) on the entry's instance (same rule as CI), its type, host, and `owner/repo` path are
   used (the scp-like SSH `user@host:path` form and `https://`, `http://` and `ssh://` URLs are parsed,
   with or without a port; credentials in the URL are ignored; the host is compared without case, and
   GitHub's and GitLab's SSH-over-443 hosts `ssh.github.com` and `altssh.gitlab.com` count as theirs). Azure DevOps origins are recognised in every form it
   shows for cloning — `https://org@dev.azure.com/org/project/_git/repo`,
   `git@ssh.dev.azure.com:v3/org/project/repo`, and the legacy `org.visualstudio.com` and
   `vs-ssh.visualstudio.com` ones — and give `project: org/project` and `repository: repo` on
   `https://dev.azure.com`, which serves legacy organizations too.
4. **Offline fallback** — a per-type default host (`https://github.com`,
   `https://gitlab.com`, `https://dev.azure.com`) and default token env vars:
   `GITLAB_TOKEN`, `AZURE_DEVOPS_TOKEN`, and for GitHub the publish driver's chain
   (`GH_TOKEN`, then `GITHUB_TOKEN`; on GitHub Enterprise Server `GH_ENTERPRISE_TOKEN`, then
   `GITHUB_ENTERPRISE_TOKEN`, then `GH_TOKEN`), first set wins.

With **no `forges:` block**, heraut auto-detects at most one forge the same way: CI markers
first, then git origin, then — if neither applies — it looks for exactly one of the three
default token env vars set in the environment: `GITHUB_TOKEN`, `GITLAB_TOKEN`,
`AZURE_DEVOPS_TOKEN`. `GH_TOKEN` is not a candidate there, since it is often exported for the `gh`
CLI alone; once GitHub is known, it is read like the rest of the chain. Auto-detection **never guesses**: if more
than one candidate is found (e.g. both `GITLAB_TOKEN` and `GITHUB_TOKEN` are set with no CI
markers and no recognized git origin) heraut fails with:

```
detected candidates [gitlab github] and no CI/origin to disambiguate: ambiguous forge
```

Declare an explicit `forges:` block to resolve the ambiguity. Publishing to multiple forges,
or choosing an enrichment source among several, always requires an explicit `forges:` block —
zero-config resolution is single-forge by definition.

### `commits.enrichment_forge` / `commits.enrichment_policy`

`enrichment_forge` names which `forges:` entry supplies PR/MR metadata; `enrichment_policy`
governs whether that fetch happens at all. Both are fields of the `commits:` block — see
§ `commits.enrichment_forge` / `commits.enrichment_policy` under § `commits` below for the
full reference.

### `api_mode` trade-off (GitLab)

`api_mode` chooses the transport heraut's GitLab forge uses for PR/MR enrichment:

- **`rest` (default)** — works out of the box with the CI job token
  (`CI_JOB_TOKEN`): merge-request association comes from
  `GET /projects/:id/repository/commits/:sha/merge_requests`, an endpoint GitLab allows a job
  token to call. REST carries no linked handle, so commit authors render as `by @<local-part>`
  using the git author email's local-part, falling back to the git author name when no email is
  present (matching the Azure DevOps forge's fallback).
- **`graphql` (opt-in)** — requires a `read_api` personal or project access token and renders
  the linked `@username` instead of the plain author name. GitLab's GraphQL API structurally
  rejects job tokens ("You cannot use job tokens to authenticate GraphQL requests"), so
  resolving a job token (e.g. the CI-provided `CI_JOB_TOKEN`) as the token for
  `api_mode: graphql` fails at enrichment time — set `api_mode: rest`, or supply a `read_api`
  token via `token_env`.

### Zero-config example (GitLab CI)

No `forges:` block at all — the common case in GitLab CI, where `CI_JOB_TOKEN` is always
present:

```yaml
version: "1"

versioning:
  strategy: semver

changelog: {}

release: {}
```

heraut auto-detects the GitLab forge from `GITLAB_CI` / `CI_SERVER_URL` /
`CI_PROJECT_PATH` / `CI_JOB_TOKEN`, with `api_mode: rest` (the auto-detected default),
requiring no host, project, or token configuration — the same auto-detection covers
`release: {}`'s zero-config publish target too, so this config can run both `heraut
changelog` and `heraut release` (see § `release` above).

### Minimal explicit example

```yaml
forges:
  - name: gitlab-saas
    platform: gitlab
    project: group/subgroup/project
```

## `commits`

A top-level block that is the **single source of truth for commit semantics and enrichment**
(ADR-0033): the conventional-commit **type set** — used by both `heraut commit verify` /
`create` and the native renderer's changelog section taxonomy — plus scope rules, ticket
links, and the enrichment forge/policy. Every field is optional; with no `commits` block the
built-in defaults apply.

```yaml
commits:
  types:                              # merged OVER the built-in defaults, by name
    - name: feat
      order: 1
      render: "🚀 Features"
    - name: docs                      # no render → joins the catch-all "💼 Other" section
    - name: build
      remove: true                    # drop a default from the verify allow-list
  types_heading_level: 3              # heading depth for type sections; defaults to 3 ("###") when omitted or non-positive
  scopes:                             # objects: name (+ optional description / remove)
    - name: cmd
      description: CLI commands
    - name: config
  scopes_restricted: false            # when true, verify rejects scopes outside the list
  enrichment_forge: gitlab-saas        # references a top-level forges[].name
  enrichment_policy: optional          # required | optional (default) | disabled
  tickets:
    - pattern: '[A-Z]+-[0-9]+'
      url: 'https://acme.atlassian.net/browse/{ticket}'
  rules:
    - name: no-wip
      deny: '(?i)\bwip\b'
      message: "commit message must not contain WIP"
```

### `commits.types`

A list of type rules **deep-merged over the built-in defaults by name**: a listed type
replaces that default's entry wholesale (an omitted `render`/`order` means "no label /
unordered", not "inherit the default"); `remove: true` drops a default; an unknown name is
appended. The effective set is **both** the `heraut commit verify` allow-list **and** the
changelog section taxonomy.

| Field    | Meaning |
|----------|---------|
| `name`   | The conventional-commit type word (required). |
| `order`  | Display sort position for the changelog section; omit for unordered (sorts after ordered types). |
| `render` | Section heading label (e.g. `🚀 Features`); omit to have commits of this type join the catch-all `💼 Other` section instead of getting their own. |
| `remove` | Drop this default type from the effective set — removes it from the verify allow-list. |
| `description` | One-line hint shown beside the type in the `heraut commit create` wizard picker. |

Because `types` **merges** (it does not replace), listing types does **not** narrow the
verify allow-list to only those — to narrow it, `remove:` the unwanted defaults. The built-in
defaults are the 10 types in [`workflow.md`](../../.claude/rules/workflow.md)'s commit-type
table (`feat, fix, docs, chore, refactor, test, style, perf, ci, build`) plus `security`
([ADR-0075](../adr/0075-security-is-a-built-in-commit-type.md)), render-labeled. `security` is
rendered as `🛡️ Security`, right after Bug Fixes; `remove: true` takes it out of the allow-list.
`revert` is built in as well, rendered as `◀️ Revert` after Miscellaneous Tasks; with `remove: true`
it leaves the allow-list, and existing `revert:` commits still render in that section.
Merge and `fixup!`/`squash!` commits are always skipped by verify, unconditionally.
The subjects `git revert` writes are read as conventional commits wherever heraut parses one (verify,
changelog, bump): `Revert "<header>"` is a `revert` commit whose description is the reverted header,
and `Reapply "<header>"` (git ≥ 2.43, the revert of a revert) is the reapplied commit itself. The
wrapped header must itself be valid, nesting included; a `Revert` subject is refused once `revert`
leaves the allow-list ([ADR-0075 § second addendum](../adr/0075-security-is-a-built-in-commit-type.md#addendum-2026-12-07-the-subjects-git-revert-writes)).

Within one release, a revert is paired with the commit it undoes ([ADR-0084](../adr/0084-a-reverted-commit-is-marked-and-does-not-bump.md)).
A commit is a revert when its body has a line starting `This reverts commit <sha>` (git's form, any
type; the `, reversing` form of a merge revert is a revert but pairs with nothing) or its parsed type
is `revert`. The reverted commit is found, first match wins, by that body line's full hash; then by a
`Refs:` footer value of 7 to 64 hex characters that prefixes exactly one other commit in the release
(only on a `revert` commit); then by the revert's description equalling, byte for byte, the subject of
an earlier commit (the nearest). The two hash links pair wherever the commit sits in the log; a link
that does not resolve inside the release is skipped and the next is tried, so a revert whose body
line names a commit outside the release can still pair through `Refs:` or its subject, and a revert
whose links all point outside stays under Revert. Reverts resolve newest first and a commit is
paired once, so with two reverts of the same commit the newest marks it and the older one stays
under Revert. Pairing
ignores `commits.types`, so it holds when `revert` is removed. The pair contributes nothing to the
bump; the reverted commit renders in its own section marked `[**reverted**]` with the `commit.revert`
block (Spec 05), and the revert's own line is not rendered.

### `commits.scopes` / `commits.scopes_restricted`

Each scope is an object — `name` (required), plus an optional `description` (shown beside the
scope in the wizard picker) and `remove` (drops a built-in default). Scopes are **merged over a
small built-in default set** — `deps`, `deps-dev`, `release` (the dependabot/renovate and
release-tooling conventions, which also align with the default `rendering.excludes`). `scopes`
populates `heraut commit create`'s scope picker, and when `scopes_restricted: true`, `heraut
commit verify` also **rejects scopes outside the effective list**. With `scopes_restricted`
unset (the default), scopes are not enforced by verify — so the defaults are suggestions, not
a gate.

### `commits.tickets`

Links issue-tracker references found in commit messages — **subject, body, or footer** (e.g.
`Refs: PROJ-123`) — in the changelog and release notes.

| Field | Meaning |
|---|---|
| `pattern` | A regex matching ticket IDs. Each match is rendered as a link; the **label** is always the full match. |
| `url` | A URL template containing `{ticket}` — the pattern's **first capture group**, or the **full match** when there is no group. |
| `name` | Optional. Lets a rule point at this entry (`commits.rules[].tickets`). Unique within `commits.tickets` when set; error at `commits.tickets[i].name`: `duplicate ticket name "<n>" (already used by tickets[<first>])`. Matched case-sensitively. |

Heraut injects each entry as a link parser; the link is appended to the commit line as
`([TICKET](url))`.

### `commits.rules`

Project-specific commit-message constraints, checked by `heraut commit verify`/`check`
alongside the type and scope checks above ([ADR-0056](../adr/0056-configurable-commit-message-rules.md)).
A rule has **filters**, which pick the commits it checks, and **exactly one kind**, which says what
is checked. Merge and fixup commits are never checked.

| Field | Meaning |
|---|---|
| `name` | Rule name (required), shown in violation messages. Must be unique within `commits.rules`. |
| `message` | Shown when the rule is violated. Required for `deny`/`require`; optional for `require_ticket` and `refuse`, which get a default naming the rule. |
| `target` | Part of the message `deny`, `require` and `require_ticket` match against: `header` (the raw first line), `body`, `footer` (each footer trailer rendered as `Token: Value`, joined), or `message` (the full raw text — the default). Not allowed with `refuse`. |

**Filters** — omitted filters select every commit; set filters must all match.

| Field | Selects |
|---|---|
| `types` | Commits of the listed conventional-commit types. |
| `scopes` | Commits of the listed scopes. |
| `except_types` | Commits of every type but the listed ones. Not allowed with `types` (error at `commits.rules[i].except_types`: `not allowed with types`). |
| `except_scopes` | Commits of every scope but the listed ones, including commits without a scope. Not allowed with `scopes` (error at `commits.rules[i].except_scopes`: `not allowed with scopes`). |
| `is_breaking` | When `true`, breaking commits only, as the commit parser detects them: a `!` before the header's colon, or a `BREAKING CHANGE` / `BREAKING-CHANGE` footer. `false` is the same as leaving it out. |

**Kinds** — exactly one per rule; a `false` boolean counts as unset. Errors at `commits.rules[i]`:
`must set exactly one of deny, require, require_ticket, or refuse` / `set only one of deny, require,
require_ticket, or refuse, not more than one`.

| Field | The commit is refused when |
|---|---|
| `deny` | the regex matches `target`. |
| `require` | the regex does not match `target`. |
| `require_ticket` | `target` matches none of the `commits.tickets[].pattern` entries. Requires a non-empty `commits.tickets`. With `tickets`, only those named entries count. Default message: `commit must reference a ticket matching one of the configured commits.tickets patterns (rule "<name>")`, or with `tickets`: `commit must reference a ticket of kind <a> or <b> (rule "<name>")`. |
| `refuse` | always, once the filters select it. Needs at least one filter (error at `commits.rules[i].refuse`: `needs at least one of types, scopes, except_types, except_scopes or is_breaking`); `target` is an error with it (`not allowed with refuse, which matches no text`). Default message: `commit refused (rule "<name>")`. |

`tickets` lists `commits.tickets[].name` values and refines `require_ticket` only: without
`require_ticket: true` it is an error at `commits.rules[i].tickets` (`needs require_ticket: true`);
a name absent from `commits.tickets` is an error at `commits.rules[i].tickets[j]` (`unknown ticket
"<n>"`), and an empty name (`""`) one too (`must not be empty`). An empty list is the same as leaving it out; a name listed twice is accepted.

```yaml
commits:
  tickets:
    - name: jira
      pattern: '[A-Z]{2,}-[0-9]+'
      url: 'https://acme.atlassian.net/browse/{ticket}'
    - name: github
      pattern: '#([0-9]+)'
      url: 'https://github.com/acme/app/issues/{ticket}'
  rules:
    - name: no-wip
      deny: '(?i)\bwip\b'
      message: "commit message must not contain WIP"
    - name: require-ticket-on-fix
      require_ticket: true      # any pattern listed in tickets above
      target: footer            # only a trailer counts, e.g. "Refs: PROJ-123"
      types: [fix]
      message: "fix commits must reference a ticket in a footer trailer"
    - name: no-breaking         # refuse every breaking commit
      is_breaking: true
      refuse: true
    - name: breaking-needs-jira # a breaking commit references a Jira ticket
      is_breaking: true
      require_ticket: true
      tickets: [jira]
    - name: docs-need-jira
      types: [docs]
      require_ticket: true
      tickets: [jira]
    - name: others-need-github
      except_types: [docs]
      require_ticket: true
      tickets: [github]
```

A commit can trip more than one rule at once — `heraut commit verify`/`check` collect every
violation into a single error instead of stopping at the first.

### `commits.enrichment_forge` / `commits.enrichment_policy`

`enrichment_forge` names which entry of the top-level `forges:` list (connection/identity for a
code-hosting platform heraut talks to — see `docs/heraut.sample.yml` and
[ADR-0043](../adr/0043-forge-abstraction.md)) supplies PR/MR metadata (author handle, PR number)
for changelog and release-notes generation. With a single `forges` entry (or none, relying on
auto-detection from CI environment or `git remote get-url origin`), `enrichment_forge` can be
omitted; it is required when more than one forge is configured, with or without a `commits:`
block (a config error otherwise, exit 2).

That one forge enriches the notes of every `release.targets` entry: the PR/MR numbers and their
links, the `@handles` and the New Contributors block are the same in each target's notes. Only
the commit and compare links follow each target's own forge
([Spec 05 § Per-platform link resolution](05-generators-and-platforms.md#generator-interface)).

`enrichment_policy` governs **whether** that fetch happens at all: `required` (fetch, and **fail**
when the metadata cannot be fetched — the forge is unavailable/unreachable, *or* no forge is
configured or auto-detected to fetch from), `optional` (default — fetch when possible, else warn),
`disabled` (never fetch). Nothing downgrades `required` for a run: `--force` no longer does
([ADR-0081](../adr/0081-force-means-release-from-here.md)). The `--offline` flag forces `disabled` for a single run
(ADR-0023; renamed from `commits.remote_metadata` by ADR-0043 — semantics unchanged). An interrupted
fetch (Ctrl-C, SIGTERM) is not an unavailable forge: it fails the run under every policy, so no
changelog or notes are written without their PR links because of an interrupt.

## `rendering`

A top-level block configuring content output (ADR-0033).

```yaml
rendering:
  excludes:
    - regex: '^chore\(deps.*\)'
    - type: chore
  templates:
    commit: "- {{ .Subject }} (@{{ .Author }})"
  trailers:
    - token: Co-authored-by
      renderer: "**Co-authored by:** {{ .Value }}"
```

### `rendering.excludes`

A list of filters that drop matched commits from the rendered changelog / release-notes. Each
entry sets **exactly one** of `type` (match a conventional-commit type) or `regex` (match the
commit subject); any other key in an entry is a config error, as it is in a
`rendering.templates.commit.trailers` entry. This is independent of `commits.types` `remove`, which governs the verify
allow-list rather than the rendered output.

**Built-in defaults are always applied, in addition to your entries.** heraut prepends four
default excludes — `^chore\(release\):`, `^chore\(deps.*\)`, `^chore\(pr\)`, `^chore\(pull\)`
(dependabot/renovate and release-tooling noise) — ahead of whatever you list here; your entries
add to that set, they do not replace it. There is currently no way to remove a built-in default
exclude.

A `changelog`/`release.notes` block's own `rendering.excludes` (see § Content generation below)
**adds to** this global list — the effective set for that driver is the built-in defaults, plus
the global list, plus the driver's own list, all additive.

**Excludes are render-only.** They never affect the version bump: a `chore(deps): …` commit still
counts as a patch (use `versioning.bump.overrides` with `bump: none` to change that, § Bump
overrides). When a `changelog:` is configured and every commit that makes the release releasable
is hidden by these excludes, `heraut release`, `heraut version next` and the dry-run plan carry a
warning that the changelog section will be empty; the version is unchanged
(`internal/versioning/semver`, RULE-052).

### `rendering.templates`

Overrides one or more built-in native template blocks by key — each value is a Go
`text/template` snippet. Keys correspond to the overridable blocks documented in
[Spec 05 § User-customizable templates](05-generators-and-platforms.md#user-customizable-templates-adr-0037-adr-0048)
(e.g. `commit.message`, `release.group`, `commit.contributor`, `release.section`, `footer` —
namespaced under `release:`/`commit:` since ADR-0059). A `changelog`/`release.notes` block's own
`rendering.templates` overlays this global map key-by-key — the driver's value wins for a given
key, an unset key falls through to the global one.

### `rendering.trailers` (ADR-0057, ADR-0058)

Customizes how individual commit-message footer trailers (e.g. `Co-authored-by`, `Refs`,
`Signed-off-by`) render, matched by token — a list of `{token, renderer|hide}` entries, evaluated
against every commit footer parsed from `.Footers` (see [Spec 05 § User-customizable
templates](05-generators-and-platforms.md#user-customizable-templates-adr-0037-adr-0048)). Lives
at `rendering.templates.commit.trailers`, inside the *existing* `commit` block-override object,
alongside `message`/`ticket`/`contributor`
([ADR-0060](../adr/0060-rendering-commit-trailers-path.md) moved it there from the original flat
`rendering.trailers`, so every commit-cadence customization — block overrides and this rule list
alike — lives under the one `rendering.templates.commit` path).

```yaml
rendering:
  templates:
    commit:
      trailers:
        - token: Co-authored-by
          renderer: "**Co-authored by:** {{ .Value }}"
        - token: Refs
          hide: true
```

| Field      | Required | Description                                                                                                       |
|------------|----------|---------------------------------------------------------------------------------------------------------------------|
| `token`    | Yes      | Footer trailer token to match (e.g. `Co-authored-by`). Matched **case-insensitively, exact-match** — footer tokens are captured verbatim by the parser with no casing normalization, so this closes that gap. Not a regex. |
| `renderer` | No¹      | A Go `text/template` snippet, executed with `{Token, Value}` as its data context (the same shape `.Footers` entries expose), replacing the built-in `"Token: Value"` line for matching footers. |
| `hide`     | No¹      | Drops matching footers from rendered output entirely.                                                             |

¹ Set exactly one of `renderer` or `hide` per entry.

A footer whose token matches no `rendering.templates.commit.trailers` entry keeps the built-in
`"Token: Value"` format — setting `rendering.templates.commit.trailers` never changes output for
tokens you haven't listed, with one built-in exception: `Co-Authored-By` renders as
`_Co-Authored-By: {{ .Value }}_` by default (ADR-0058), the same override-wins-by-token
precedence applying to it as any user-set entry — set your own `token: Co-Authored-By` entry (a
different `renderer`, or `hide: true`) to change or suppress it. This governs **how** a footer
renders, never **whether** a block shows footers at all: release notes already render `.Footers`
by default; the changelog's `commit.message` block does not, and
`rendering.templates.commit.trailers` doesn't change that — see a `changelog`/`release.notes`
block's own `rendering.templates.commit.message` override (§ `rendering.templates` above) to opt
footers into the changelog. Like the rest of `rendering.templates`, a `changelog`/`release.notes`
block's own `rendering.templates.commit.trailers` deep-merges over this global list, by token —
the driver's entry wins for a given token, an unset token falls through to the global one.

## Content generation

Configured under `changelog` and `release.notes`. `native`, heraut's built-in renderer, is the
only generator (ADR-0045) — there is no `generator:` key to set; an empty `changelog: {}` /
`release: {}` block means "generate with native, using defaults."

| Field         | Required | Description                                                                                                                                                                                                                                                                       |
|---------------|----------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `output`      | No       | Output file path (e.g. `CHANGELOG.md`), relative to the working directory, the repository root. A path, or a symlink, that resolves outside it is refused with the Runtime code (3); a symlink inside the repository is followed. `changelog.output` may contain rotation tokens for a periodic file — see § Rotating changelog output below. `release.notes.output` (root or environment) is a config error, since release notes are published, never written to disk. |
| `tag_pattern` | No       | Tag pattern regex scoping which tags are considered. **For per-env strategies heraut auto-derives this from the effective `tag_format` so `--env <env>` only considers that environment's tags** (e.g. `{version}_{env}` + `--env prod` → `^.+_prod$`), whether the format names `{env}` or spells the environment's prefix out (`prod/{version}` lists only `prod/*` tags); set it explicitly to override the derivation. |
| `template`    | No       | Path to a full custom Go `text/template` file, parsed on top of native's built-ins (ADR-0037). See [Spec 05 § User-customizable templates](05-generators-and-platforms.md#user-customizable-templates-adr-0037-adr-0048). |
| `rendering`   | No       | Per-driver exclude rules, template-block snippets, and footer-trailer rendering rules, layered over the global `rendering` block (see § `rendering` above). |

See [Spec 05 — Generators and Platforms](05-generators-and-platforms.md) for the full
behaviour of the native generator.

### Rotating changelog output

`changelog.output` (root and per-environment) accepts `{TOKEN}` placeholders so the changelog
rotates into one file per calendar period or per release line, instead of a single growing
`CHANGELOG.md`. A literal path with no `{...}` behaves exactly as before — this is purely
additive. Tag-scoping for the rotated file is derived automatically from the same tokens; there
is no second field to keep in sync (ADR-0047).

**CalVer** (`calver` strategy only): tokens are drawn from `versioning.format`'s own vocabulary —
`YYYY`, `MM`, `DD`, `WW`, `QQ`, `SS`, `SPRINT` — and must form a contiguous *prefix* of the
format's token order. With `format: "YYYY.MM.PATCH"`, `output: "CHANGELOG_{YYYY}.md"` rotates
yearly and `output: "CHANGELOG_{YYYY}_{MM}.md"` rotates monthly; `output: "CHANGELOG_{MM}.md"`
(skipping `YYYY`) is a config error — a changelog can only rotate by a dimension the version
format itself already tracks, in the order it tracks it, so heraut never has to fall back to a
tag's git commit date to figure out which bucket it belongs to.

**SemVer** (`semver` strategy only): tokens are `MAJOR` and `MINOR` — `output:
"CHANGELOG_{MAJOR}.md"` rotates per major version, `output: "CHANGELOG_{MAJOR}_{MINOR}.md"`
rotates per minor release line. `{MINOR}` alone (without `{MAJOR}`) is a config error, and
`{PATCH}` is never a valid rotation token — rotating per patch would create a new file on every
release, defeating the point of a changelog.

**Not yet supported:** `semver-per-env` / `calver-per-env` strategies (a config error if
`changelog.output` uses rotation tokens under one), and the `heraut init` wizard (no prompt for
this yet — hand-edit `.heraut.yml`). Both are deliberate scope cuts, not oversights.

## Platform drivers

Publishing is driven by a `release.targets[]` entry (draft/assets) plus the
`forges[].name` it references (host, project/repository, token) — see § `release.targets[]`
and § `forges` above. The drivers themselves are unchanged by ADR-0044: only
how they are configured and constructed changed, from a standalone `release.platforms` entry
to a resolved `forges:` identity.

**GitHub and GitLab only.** `azure_devops` is a valid `forges:` entry for PR/MR enrichment
(`commits.enrichment_forge`, § `commits` below) and, transitively, for release-notes
generation — but it has no publish driver and never will: Azure DevOps has no equivalent of a
GitHub/GitLab Release (a tag-attached page for notes + downloadable assets). Azure Pipelines'
own "Releases" feature is an unrelated multi-stage deployment-orchestration mechanism, not a
publishable artifact `heraut` could target. A `release.targets[].forge` naming an
`azure_devops` entry fails with an actionable `unsupported platform` error; an auto-detected
or zero-config forge that resolves only to `azure_devops` is treated the same as no forge
resolving at all — `heraut release` reports no resolvable publish destination rather than
attempting one (T221).

### GitLab

```yaml
forges:
  - name: gitlab
    platform: gitlab
    project: acme/app           # optional, defaults to $CI_PROJECT_PATH (no env expansion here)
    token_env: GITLAB_TOKEN     # optional, defaults to GITLAB_TOKEN
    base_url: https://gitlab.com  # optional — see Spec 05's base_url resolution chain

release:
  targets:
    - forge: gitlab
      assets:
        - dist/myapp_*            # glob patterns for files to attach
```

A project registered with the GitLab CI/CD Catalog publishes automatically — there is no
`catalog` field.

Implementation: calls the GitLab REST API through `client-go` (no `glab` needed, ADR-0069). Resolved
assets are uploaded to the project's Generic Packages registry and linked on the release — see
[Spec 05 § Asset resolution](05-generators-and-platforms.md#asset-resolution).

### GitHub

```yaml
forges:
  - name: github
    platform: github
    repository: org/repo        # optional, defaults to $GITHUB_REPOSITORY
    # token_env: GH_TOKEN       # optional; omit it to keep the default chain, see below
    base_url: https://github.com  # optional, defaults to https://github.com

release:
  targets:
    - forge: github
      draft: false
      assets:
        - dist/myapp_*
```

Implementation: calls the GitHub REST API in process ([ADR-0077](../adr/0077-github-publish-transport.md)).
The release is marked pre-release when the resolved version carries SemVer pre-release
identifiers — see Spec 05 § GitHub.

**With no `token_env`, enrichment and publishing read the same chain**: `GH_TOKEN`, then
`GITHUB_TOKEN`, on github.com and `*.ghe.com`, and `GH_ENTERPRISE_TOKEN`, then
`GITHUB_ENTERPRISE_TOKEN`, then `GH_TOKEN` on GitHub Enterprise Server (Spec 05 § GitHub). Inside
GitHub Actions, enrichment uses the job's `GITHUB_TOKEN` first (§ Identity resolution above). Setting
`token_env` explicitly makes both read only that variable.

## `environments`

The root `environments` map is the single place for all per-environment configuration —
versioning policy and content overrides together. It is only valid with `semver-per-env`
or `calver-per-env`; using it with a flat strategy (`semver`, `calver`) is a hard
validation error with an actionable hint.

See § Per-environment fields (`environments.<name>`) for the full field reference.

## Complete examples

### Standard SemVer — GitHub

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/adaouat/heraut/<version>/schema.json

version: "1"

versioning:
  strategy: semver
  tag_prefix: "v"
  initial_version: "0.1.0"
  bump:
    mode: auto

changelog:
  output: CHANGELOG.md

forges:
  - name: github
    platform: github
    repository: acme/widget

release:
  notes: {}
  targets:
    - forge: github
```

### CalVer — monthly releases, GitLab

```yaml
version: "1"

versioning:
  strategy: calver
  format: "YYYY.MM.PATCH"
  tag_prefix: ""

changelog:
  output: CHANGELOG.md

forges:
  - name: gitlab
    platform: gitlab

release:
  notes: {}
  targets:
    - forge: gitlab
```

### SemVer per environment — dev → staging → prod chain

```yaml
version: "1"

versioning:
  strategy: semver-per-env
  tag_format: "{env}/{version}"    # common format: dev/1.0.0, staging/1.0.0, prod/1.0.0

changelog:
  output: CHANGELOG.md
  tag_pattern: "dev/*"

forges:
  - name: gitlab
    platform: gitlab
  - name: github
    platform: github

commits:
  enrichment_forge: gitlab

release:
  notes:
    tag_pattern: "dev/*"
  targets:
    - forge: gitlab

environments:
  dev:
    branch: develop
    bump: auto
    disable_changelog: true        # no CHANGELOG commit on dev
    release:
      targets:
        - forge: gitlab            # dev releases only go to GitLab
  staging:
    branch: main
    bump: promote
    source: dev                    # staging ← dev
  prod:
    branch: main
    bump: promote
    source: staging                # prod ← staging ← dev
    release:
      targets:
        - forge: gitlab
        - forge: github            # prod releases go to both
```

### SemVer — multiple platforms, with binaries

```yaml
version: "1"

versioning:
  strategy: semver
  tag_prefix: "v"

forges:
  - name: gitlab
    platform: gitlab
    token_env: GITLAB_TOKEN
  - name: github
    platform: github
    repository: org/myapp

commits:
  enrichment_forge: gitlab

release:
  notes: {}
  targets:
    - forge: gitlab
      assets:
        - dist/myapp_linux_amd64.tar.gz
        - dist/myapp_darwin_arm64.tar.gz
        - dist/checksums.txt
    - forge: github
      assets:
        - dist/myapp_*
```

## `git`

`git.push_options` lists the `--push-option` values of the changelog commit's push and of the tag's
push when heraut commits and tags ([ADR-0079](../adr/0079-push-options.md)):

```yaml
git:
  push_options:
    commit: ["ci.skip"]   # git push --push-option=ci.skip origin HEAD
    tag: []               # git push origin refs/tags/<tag>
```

| Field                     | Default | Description |
|---------------------------|---------|-------------|
| `push_options.commit`     | `[]`    | Passed, in order, to the changelog commit push (`git push origin HEAD`, or `HEAD:refs/heads/<branch>` from a detached `HEAD`, Spec 03) of `heraut release` and `heraut changelog --commit/--tag`. |
| `push_options.tag`        | `[]`    | Passed, in order, to the tag push (`git push origin refs/tags/<tag>`) of the same commands. |

Each value becomes one `--push-option=<value>` argument, so a value starting with `-` is not read as a
flag. A value that is empty or contains a line break or a NUL byte is a config error (exit 2), checked
before anything runs; any other value goes to the server unchecked, since push options mean what the
server says they mean. With `--no-push` nothing is pushed and neither list is used. The `[dry-run]` push
lines and the `release --dry-run --json` plan show them.

The two lists also decide how the commit and the tag travel ([ADR-0083](../adr/0083-atomic-release-push.md)):
when they are equal (both empty by default), the commit and the tag go in one
`git push --atomic`, carrying that list, so the server takes both or neither. When they differ, heraut
pushes the branch and then the tag, each with its own list, since one push carries one set of options
and the server applies it to every ref of the push. A refused tag can then leave the release commit on
the branch without its tag; the error says so, and running the same command again pushes the tag.

The use it was made for: on GitLab, `ci.skip` on the commit push skips the release commit's pipeline
while the tag's still runs. `[skip ci]` in `versioning.commit_message` cannot do that, since the tag
points at that same commit and its pipeline is skipped too. GitLab also reads `ci.variable="KEY=VALUE"`.

What each forge does, checked against gitlab.com and github.com on 2026-11-04:

| Setup                                       | gitlab.com                                                | github.com                                                   |
|---------------------------------------------|-----------------------------------------------------------|--------------------------------------------------------------|
| `push_options.commit: ["ci.skip"]`          | The commit's pipeline is created as `skipped`; the tag's runs. | The push is accepted and the option ignored: both workflows run. |
| `[skip ci]` in `versioning.commit_message`  | Both pipelines are skipped.                                | Both workflow runs are skipped, for an annotated or a lightweight tag. |

github.com has no push option that skips a workflow, so on GitHub the commit's run and the tag's run are
skipped together or not at all.

On GitHub, skip only the release commit's run in the workflow itself instead. Either of these works
(checked on github.com on 2026-11-04):

```yaml
# 1. A path filter. GitHub does not apply path filters to tag pushes, so the tag's run still starts.
on:
  push:
    branches: [main]
    paths-ignore: [CHANGELOG.md]   # changelog.output
    tags: ["*"]
```

```yaml
# 2. A job condition. The release commit's run still appears, as skipped.
jobs:
  build:
    if: "github.ref_type == 'tag' || !startsWith(github.event.head_commit.message, 'chore(release):')"
```

The path filter skips the run only when the push changes nothing but the changelog, so the feature
commits must already be on the remote when heraut runs, as they are when heraut runs in CI. The job
condition must match the prefix of `versioning.commit_message`, and it needs the
`github.ref_type == 'tag'` guard: a tag push's `head_commit` is the release commit, so without it the
tag's run is skipped too.

A remote that does not advertise push options refuses a push that carries them ("the receiving end does
not support push options"): the run stops at that push, as with any failed push (see the
[failure-recovery guide](../guides/failure-recovery.md)). Remove the option and run again.

Per environment, `environments.<name>.git.push_options.commit` and `.tag` each replace the root list
when set; an absent list inherits it, and `[]` clears it (§ Content override semantics):

```yaml
git:
  push_options:
    commit: ["ci.skip"]
environments:
  prod:
    bump: promote
    source: staging
    git:
      push_options:
        commit: []        # prod's release commit runs its pipeline
```

## `hooks`

A top-level, flat (not per-environment) block: shell commands run at points in the release
lifecycle ([ADR-0053](../adr/0053-release-lifecycle-hooks.md)) — bumping a version string in
another file, a build/test gate before tagging, `npm publish` after the tag, a Slack notification
after a platform release goes live. Omitting the whole block, or any individual key, means no
hooks at that point — the default, and no behavior change for any config written before this
feature existed.

For a diagram showing exactly where each hook point sits in the `release`/`changelog`
pipelines, see [Guide: Release pipeline and hook positions](../guides/release-pipeline-and-hooks.md).

```yaml
hooks:
  post_bump:
    - run: "php composer.phar config version {{ .Version }}"
      stage:
        - composer.json
    - run: "echo {{ .Version }} > VERSION"
  pre_changelog:
    - run: "make lint"
  pre_tag:
    - run: "go build ./..."
  post_tag:
    - run: "npm publish"
  pre_release:
    - run: "echo about to publish to {{ .Platform }}"
  post_release:
    - run: "curl -X POST $SLACK_WEBHOOK -d 'Released {{ .Tag }} to {{ .Platform }}'"
```

Each key is a list of hook steps, run in order; the first failing step stops the rest of that
list. Every step is an object ([ADR-0061](../adr/0061-hook-file-staging.md)): `run` (required)
is the shell command to execute; `stage` (optional — see [§ `stage`](#stage-adr-0061) below) is
a list of file paths/patterns that command produces, staged into the same commit as
`CHANGELOG.md` whenever that commit happens this run. A bare string entry (`- "echo hi"`, the
shorthand ADR-0053 originally shipped) is a config error — wrap it as `{ run: "echo hi" }`.

### Hook points

| Key             | Fires                                                                 | Commands (`heraut release`) | Commands (`heraut changelog --tag`) |
|-----------------|------------------------------------------------------------------------|:---:|:---:|
| `post_bump`     | Immediately after the next version is resolved — unconditionally, even when nothing else about this run will change anything (e.g. `disable_changelog: true` with no `--tag`). | ✓ | ✓ |
| `pre_changelog` | Before changelog generation — only when a changelog actually generates this run. | ✓ | ✓ |
| `pre_tag`       | Before the local git tag is created. The changelog commit exists, but has not been pushed yet: it goes to `origin` with the tag. | ✓ | ✓ |
| `post_tag`      | After the tag is pushed to origin — fires even with `--no-push`; that flag changes what "the tag operation completed" means, not whether it happened. | ✓ | ✓ |
| `pre_release`   | Before publishing to a platform, once per `release.targets` entry.      | ✓ | — |
| `post_release`  | After publishing to a platform (and any asset upload), once per `release.targets` entry. | ✓ | — |

`pre_release`/`post_release` never fire under `heraut changelog`, since that command never
publishes — no separate flag is needed to turn them off there.

### Template variables

Commands are Go `text/template` strings (the same templating engine used for changelog/release-notes
rendering) substituting these fields:

| Variable             | Value                                    | Available at                          |
|----------------------|-------------------------------------------|-----------------------------------------|
| `{{ .Version }}`     | The resolved version, without prefix (`1.2.3`) | All six points |
| `{{ .Tag }}`         | The full tag (`v1.2.3`)                  | All six points |
| `{{ .PreviousTag }}` | The most recent prior tag, empty if none | All six points |
| `{{ .Platform }}`    | The publish target's name (`github`, `gitlab`, …) | `pre_release`/`post_release` only — empty elsewhere |
| `{{ .Env }}`         | The active `--env` value, empty if none  | All six points ([ADR-0055](../adr/0055-env-hook-template-variable.md)) |

Validation parses and executes every `run` and `stage` template against these fields, so a template
that doesn't parse or names another field (`{{ .Tga }}`) is a config error at load, reported by
`heraut check config`, never a failure at its hook point after the tag is pushed.

Because these are real Go templates, a single command can branch per platform with
`{{ if eq .Platform "github" }}...{{ end }}` or per environment with
`{{ if eq .Env "prod" }}...{{ end }}`, rather than needing separate per-platform or
per-environment config keys ([ADR-0053](../adr/0053-release-lifecycle-hooks.md),
[ADR-0055](../adr/0055-env-hook-template-variable.md)) — `hooks:` itself stays a single flat
block regardless of how many environments or platforms a config targets.

#### Quoting and trust

A template value is inserted into the command text **as it is, with no quoting or escaping**, and
the shell then parses that text. Quoting is the hook author's job: `echo {{ .Tag }}` is parsed as
shell, so a value holding a space, `;`, `|`, `$(...)` or a backtick changes the command. Single
quotes keep a value inert; double quotes do not stop a `$(...)` or backtick substitution. heraut
keeps this contract on purpose (ADR-0053): quoting for one shell would be wrong for another
(ADR-0054), and a hook author knows where the value lands.

What reaches a hook: `Version`, `Tag` and `PreviousTag` are built from the `tag_format` in your
config plus a parsed version, and `Platform` is a name from your config. Two values can also come from
the command line, and heraut restricts both ([ADR-0074](../adr/0074-command-line-values-that-reach-tags-and-hooks.md)):
`Env` (`--env`) must name an environment of a per-env strategy, and the build ID (`--set-build-id`,
which ends up in `Tag`) is limited to letters, digits, `.`, `_` and `-`. Anything else a pipeline
passes to heraut from untrusted text (a branch name, a PR title) should still be quoted in the hook.
The config file is the trust boundary: **anyone
who can change `.heraut.yml` can run any command the invoking user or CI job can run.** Do not run
`heraut release` or `heraut changelog` with hooks from a config that an untrusted pull request
supplied: a CI job that checks out a fork's head and runs heraut there executes the fork's hooks with
that job's credentials. Run heraut from the base branch's config, or pass `--no-hooks` for
untrusted input.

### `stage` (ADR-0061)

A hook step's `stage` field lists the file path(s)/pattern(s) that step's `run` command
produces. Every `stage` entry, from every step across **both** `post_bump` and
`pre_changelog` for the current run, is staged into the same commit as `CHANGELOG.md`, in
the order those hooks executed — alongside the changelog file, not instead of it. There is
no blanket "stage everything dirty" mode; only paths a hook explicitly names are ever staged
beyond the changelog file itself ([ADR-0061](../adr/0061-hook-file-staging.md)).

**Staging only happens when a changelog commit happens.** `stage` patterns reach `git add`
only as part of the "Commit changelog" step, so they only ever get committed in a run where
that step actually runs. Two situations follow
([ADR-0061](../adr/0061-hook-file-staging.md) addendum):

- **The changelog can never run — a config error.** `stage` on a `post_bump` or
  `pre_changelog` step is rejected when no run of the config produces a changelog commit: no
  `changelog:` block at the top level or in any environment, or a per-env strategy whose
  every environment sets `disable_changelog: true`. The error is reported at
  `hooks.<point>[i].stage` ("no changelog commit to join") by `heraut check config` and by
  every `release` and `changelog` run.
- **This run makes no commit — a warning.** A single environment with
  `disable_changelog: true`, a `--pre-release` run, or `heraut changelog` without
  `--commit`/`--tag` still executes the hook's `run` command, but its declared `stage` files
  stay as ordinary uncommitted changes in the working tree. The run prints a warning naming
  those patterns (`hook-staged files not committed`) and carries on.

`stage` entries are Go `text/template` strings, rendered through the same engine as `run`
(§ Template variables above), so `stage: ["dist/app-{{ .Version }}.json"]` works.

**Scope**: `stage` is only valid on the two hook points that run before the changelog
commit. Declaring it anywhere else is a config validation error, not a silent no-op:

| Hook point      | `stage` allowed? |
|------------------|:---:|
| `post_bump`      | Yes |
| `pre_changelog`  | Yes |
| `pre_tag`        | No — config error |
| `post_tag`       | No — config error |
| `pre_release`    | No — config error |
| `post_release`   | No — config error |

The four disallowed points all run at or after tagging, once the changelog commit (if any)
already landed — there is no commit left for a staged file to join.

**No glob-matching dependency.** A rendered `stage` entry passes straight to `git add`
unchanged; git's own pathspec matching handles wildcards (`dist/*.json`) with no shell
involved and no new dependency in heraut itself.

**A `stage` pattern matching zero files is an error**, not a warning: `git add <pattern>`
already exits non-zero when nothing matches, and that failure propagates like any other
`git add` failure, aborting the run — the same "a failing step aborts the run" behavior
every other hook failure already has. There is no separate zero-match detection code; git's
own exit code is the detection.

### Failure semantics

`post_bump`/`pre_changelog`/`pre_tag`/`post_tag` behave like every other pipeline step: a failing
hook aborts the run immediately, with no rollback of anything that already happened (e.g. a
changelog commit made before a failing `pre_tag` hook stays committed, locally: it is pushed with the
tag, so the remote has not changed, [ADR-0083](../adr/0083-atomic-release-push.md)). `pre_release`/
`post_release` are isolated **per platform** — a failing hook skips (`pre_release`) or warns
(`post_release`, since publishing already happened) for that platform only, and the loop still
attempts the remaining `release.targets`. The command still exits non-zero if any platform was
affected, even though every platform was attempted. This per-platform isolation is the one
deliberate exception to "a hook failure aborts like any other step failure" — a real publish
failure (not a hook) still aborts the whole loop as it always has.

To finish or undo a run that stopped part-way, see
[Guide: Recovering from a failed release](../guides/failure-recovery.md).

### Execution

Commands run via a shell selected per OS ([ADR-0054](../adr/0054-windows-hook-execution.md)):
`sh -c "<command>"` on POSIX, `cmd /D /C "<command>"` on Windows. Either way, the hook command
string itself is a single, OS-specific shell string the user writes — heraut never translates
or dual-authors one command for both shells, the same portability contract a CI YAML `run:` step
already has. A `.heraut.yml` targeting Windows needs `cmd.exe`-shaped hook syntax; one targeting
POSIX needs `sh`-shaped syntax. Output streams live to the terminal (the same mechanism used for
a GPG pinentry prompt during a signed commit/tag) rather than being captured and summarized, so a
long-running hook's progress is visible as it happens.

### `--no-hooks`

Both `heraut release` and `heraut changelog` accept `--no-hooks`, which skips every configured
hook for that one run without editing `.heraut.yml` — useful for CI troubleshooting or a one-off
run where a hook shouldn't fire. `--dry-run` never executes a hook either way; it shows the
rendered command each configured hook would run instead.

### `--skip-hook` and `HERAUT_SKIP_HOOKS`

`--no-hooks` is all-or-nothing. To skip only some hook **points** for one run
([ADR-0062](../adr/0062-selective-hook-skipping.md)), pass `--skip-hook <point>` to
`heraut release` or `heraut changelog` — repeatable, comma-separable:

```bash
heraut release --skip-hook post_release                 # no notification this time
heraut release --skip-hook pre_tag --skip-hook post_tag
heraut changelog --tag --skip-hook pre_tag,post_tag
```

The valid points are the six in [Hook points](#hook-points). `heraut changelog` accepts only the
four it runs — `pre_release`/`post_release` are rejected, since that pipeline never publishes. A
name that isn't a hook point at all is rejected too, with the valid list in the message; both are
config errors, raised before the config file is read. Every step at a skipped point is skipped
(there is no per-step selection — steps have no identifier), and a skipped step's `stage`
patterns are not staged, since its command never ran. `--dry-run` prints nothing for a skipped
point, exactly as for one that isn't configured.

The `HERAUT_SKIP_HOOKS` environment variable carries the same comma-separated list
(`HERAUT_SKIP_HOOKS=post_release,pre_tag`, surrounding whitespace ignored) and applies whenever the
flag is absent — handy for a CI job that shouldn't fire a given hook in any of its steps. It is
validated exactly like the flag, per command, so a `HERAUT_SKIP_HOOKS` naming a release-only point
fails any `heraut changelog` step it reaches; scope the variable to the steps that need it.

Precedence and conflicts:

| Given                                     | Result                                                        |
|-------------------------------------------|---------------------------------------------------------------|
| `--skip-hook` only                        | Those points are skipped.                                     |
| `HERAUT_SKIP_HOOKS` only                  | Those points are skipped.                                     |
| `--skip-hook` **and** `HERAUT_SKIP_HOOKS` | The flag wins outright; the variable is ignored (no merging). |
| `--no-hooks` **and** `--skip-hook`        | Error — `--no-hooks` already skips everything.                |
| `--no-hooks` **and** `HERAUT_SKIP_HOOKS`  | `--no-hooks` wins; not an error.                              |
