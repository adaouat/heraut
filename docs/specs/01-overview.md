# Spec 01 — Overview

## What Héraut does

Héraut is a Go CLI that orchestrates a release: it resolves the next version, generates
the changelog and release notes, creates the git tag, and publishes the release to
GitHub and/or GitLab. Changelog/release-notes generation is built in (the `native`
generator, no external binary — ADR-0045); publishing calls the GitHub and GitLab REST APIs directly (ADR-0077, ADR-0069). Héraut handles
the custom logic those tools cannot handle natively — version resolution for prefixed
tag strategies, platform composition, strict config validation.

**Primary users**: developers and release engineers who want a single command to drive
the full release pipeline of a Go / Node / Python / … project, without writing custom
shell scripts to glue the underlying tools together.

The name is a French pun. *Héraut* means herald — the medieval messenger who announces
news. It sounds like *hero*, which is what good release automation should feel like.
See [ADR-0002](../adr/0002-tool-name-heraut.md).

## Architecture overview

```
Project repo (consumer)
└── .heraut.yml                     per-project config (versioning + generators + forges/platforms)

heraut binary
├── reads .heraut.yml from project root
├── invokes git via port.Runner (changelog/release-notes generation is built in)
├── enriches commits with PR/MR metadata via direct HTTP against the GitHub/GitLab/Azure DevOps
│   APIs (ADR-0043); GitHub and GitLab releases are created over their REST APIs too
└── publishes release(s) on configured platforms
```

Héraut is distributed as a raw cross-platform binary via GitHub Releases and as a
container image at `ghcr.io/adaouat/heraut`. There is no daemon, no server, no plugin
system. Users install it with `go install`, download the binary from GitHub Releases,
or run the Docker image. See [ADR-0013](../adr/0013-raw-binary-goreleaser-format.md).

### Internal architecture (high level)

```
cmd/heraut/         entry point: forge/cli.Run(ctx, cmd.NewRootCmd(version), …)
   ↓
internal/cmd/       cobra commands: parse flags, call app.*, display UI
   ↓
internal/app/       wiring layer — NewResolver(), BuildPipeline(), BuildChangelogPipeline()
   ↓
internal/pipeline/  release + changelog flows
   ↓
internal/{versioning, generators, platforms, forge}/   ports & adapters
   ↓
forge/exec (github.com/adaouat/forge)                   shell runner (port.Runner)
```

The layout is hexagonal: `internal/port/` defines the contracts (`Runner`, `Generator`,
`Platform`, `Forge`); `internal/forge/`, `internal/generators/`, and `internal/platforms/`
implement them, and `port.Runner` is a type alias onto the concrete runner in
`github.com/adaouat/forge/exec` (heraut's shared plumbing library). Domain wiring lives only in
`internal/app/` — `internal/cmd/` never constructs concrete implementations directly.

## Key concepts

**Strategy** — one of four versioning approaches: `semver`, `calver`, `semver-per-env`,
`calver-per-env`. The strategy is selected in `.heraut.yml` and determines how the next
version is computed. See [Spec 04 — Versioning](04-versioning.md).

**Generator** — produces text. `native`, heraut's sole built-in generator (ADR-0045), used
independently for `changelog` (writes a `CHANGELOG.md` to the repo) and `release.notes`
(text attached to the platform release). See
[Spec 05 — Generators and Platforms](05-generators-and-platforms.md).

**Forge** — a code-hosting platform heraut talks to, configured under `forges:`: `github`,
`gitlab`, or `azure_devops`. Every forge type can supply PR/MR commit-enrichment metadata; only
`github` and `gitlab` have a publish driver — a `release.targets[]` entry naming an `azure_devops`
forge is rejected, since Azure DevOps has no equivalent of a GitHub/GitLab Release. See
[Spec 05 — Generators and Platforms](05-generators-and-platforms.md).

**Platform** — creates a release on a hosting service: `github` (via the GitHub REST API) or
`gitlab` (via the GitLab REST API). A project can publish to multiple platforms in the same release.

**Environment** — a deployment target (e.g. `dev`, `staging`, `prod`) with its own tag
namespace and bump policy. Only used by the per-env strategies.

**Promotion** — copying a version from one environment to another (e.g. `dev/1.2.3` →
`prod/1.2.3`). The destination's tag format is rendered against the source's bare
version. Guards: E001 (target exists), E002 (destination ahead), E003 (no source tags).
See [ADR-0007](../adr/0007-version-promotion-error-handling.md) and
[ADR-0008](../adr/0008-promote-source-env.md).

**Dry-run** (`--dry-run`) — the commands that commit, tag, publish or rewrite the config
(`release`, `changelog`, `commit create`, `version sprint bump`) produce a human-readable plan of what it would
do instead: no git writes, no network calls, no file writes outside `/tmp`. One
exception: version resolution always uses a real (non-dry-run) runner for its
read-only git calls (`git tag -l`, `git log`), so the printed next version is the actual
resolved version rather than a fallback to `initial_version`. See
[Spec 06 — DX and Testing § Dry-run](06-dx-and-testing.md#dry-run).

## Exit codes

| Code | Meaning                                                              |
|------|----------------------------------------------------------------------|
| 0    | Success                                                              |
| 1    | Usage error (bad flags or arguments)                                 |
| 2    | Configuration error (invalid YAML, missing required fields, semantic validation failure, a `tag_format` containing `{build}` when no build ID was supplied, a missing or unknown `--env` on a per-env strategy, a per-env branch guard refusal ([ADR-0068](../adr/0068-env-selection-and-branch-guard-exit-code.md)), an automatic major bump that `versioning.bump.confirm_major` asks `--allow-major` for ([ADR-0078](../adr/0078-confirm-major-bumps.md))) |
| 3    | Runtime error (binary missing from PATH, token env var unset, network failure, git operation failed, a hook command exiting non-zero, a shallow clone, a branch with no commit yet, or a detached `HEAD` with no branch to push the changelog commit to (`release`/`changelog`), a GitHub or GitLab API call failing during publish — including a run that skipped a target because its `pre_release` hook failed) |
| 4    | Promotion guard tripped (E001 / E002 / E003) — see [ADR-0007](../adr/0007-version-promotion-error-handling.md) |
| 5    | Nothing to release: no commits since the last release tag, no releasable commits (including a range made only of commits reverted in the same release, ADR-0084), or (`version current`) no release tag yet — see [ADR-0082](../adr/0082-nothing-to-release-exit-code.md) |
| 70   | Internal software error (unexpected panic or unhandled condition)    |

## Boundaries

### In scope

- Single-repo projects (one `.heraut.yml`, one version per project)
- Four versioning strategies: SemVer, CalVer, SemVer per env, CalVer per env
- Three forge types for commit-enrichment metadata: GitHub, GitLab, Azure DevOps — two of
  them (GitHub, GitLab) also have a publish driver, since Azure DevOps has no equivalent of
  a GitHub/GitLab Release
- One built-in content generator: `native` (no external binary — ADR-0045)
- JSON Schema for IDE validation of `.heraut.yml`
- Raw binary distribution via GitHub Releases + GHCR Docker image
- Update-availability check via the GitHub Releases API — a daily hint with the upgrade
  command; upgrades go through the package manager, not binary self-replacement (forge
  `updatecheck`; [ADR-0014](../adr/0014-self-update-architecture.md) superseded)

### Out of scope (revisit later)

- **Monorepo support** — multiple packages with independent versions in one repo
- **Artifact publishing** — npm publish, PyPI, Docker Hub, etc. heraut creates the
  release and uploads pre-built assets via `release.assets` / `release.targets[*].assets`,
  but it does not build or publish the assets themselves
- **Rollback** — no command to undo a release
- **Notification integrations** — Slack, email, etc. on release
- **Plugin system** — custom platforms / generators require modifying the heraut source

## What heraut does not do

- It does not bundle `git`, the one external CLI it needs (the Docker image does).
  Users install it separately. `heraut check runtime` verifies it is on `PATH`.
- It does not commit your code. The user is responsible for the commits being released
  before `heraut release` runs. The one exception is the `CHANGELOG.md` commit that
  heraut creates as part of the release flow
  ([ADR-0012](../adr/0012-changelog-commit-ownership.md)).
- It does not push to remote outside the explicit operations documented in
  [Spec 03 — Commands](03-commands.md).
