# Spec 03 — Commands

This spec covers every heraut subcommand, its flags, and its behaviour. Configuration
fields referenced here are defined in [Spec 02 — Configuration](02-configuration.md).

## Global flags

Present on every subcommand — defined on the root command in `internal/cmd/root.go`.
Every other flag (`--dry-run`, `--env`, `--force`, `--offline`, and each command's own
flags) is declared locally on exactly the commands that use it, not inherited from root —
see each command's own section below for its flags (T266: these four used to be root
persistent flags, silently inherited-but-unused by commands that had no need for them,
e.g. `heraut init --help` used to list a `--force` that did nothing for `init`).

| Flag                 | Default     | Description                                                                                                                |
|----------------------|-------------|----------------------------------------------------------------------------------------------------------------------------|
| `--config <path>`    | _(auto)_    | Path to `.heraut.yml`. Defaults to `.config/heraut.yml` if present, else `.heraut.yml`. See [ADR-0005](../adr/0005-config-file-discovery.md). |
| `--verbose`          | `false`     | Log each external command (`[exec] <cmd> <args>`) before running it, then echo its captured output (indented). Also raises the pipeline's structured logger to debug level. |
| `--version` / `-v`   | —           | Print the heraut version (see § `heraut --version` below).                                                                 |
| `--help` / `-h`      | —           | Print usage and exit.                                                                                                      |

## Command groups

`heraut --help` lists the root commands in four groups, in this order, so the commands a user
reaches for first come first. Within a group they are alphabetical.

| Group    | Commands                                    |
|----------|---------------------------------------------|
| Release  | `release`, `changelog`, `notes`, `version`  |
| Commits  | `commit`                                    |
| Setup    | `init`, `check`, `skill`                    |
| More     | `whatsnew`, `completion`, `help`            |

Every root command belongs to a group: the help shows ungrouped commands above all groups, and a
command naming an unknown group stops heraut at start-up (`TestRootCmd_GroupsEveryCommand` guards
both). The subcommands of `commit`, `check`, `version` and `skill` are not grouped. The generated
reference (`docs/reference/commands/`) lists the root's subcommands under the same headings. The help
layout is not part of the stable surface (ADR-0080).

## Machine-readable output

Commands that support it take a local `--json` flag ([ADR-0071](../adr/0071-machine-readable-output.md)); each
command's section says whether it does. With `--json`, stdout carries exactly one line:

```json
{"ok":true,"data":{"tag":"v1.4.0"},"warnings":[]}
{"ok":false,"warnings":[],"error":{"code":"config","message":"...","hint":"..."}}
```

| Field | Meaning |
|-------|---------|
| `ok` | `true` on success, `false` on any failure |
| `data` | the command's result object (shape documented per command), on success only: a failed command has no `data`, except `check`, whose failure still carries its findings |
| `warnings` | always present; the notices the text mode writes to stderr |
| `error.code` | `usage`, `config`, `runtime`, `promotion`, `nothing_to_release` or `internal` (the exit-code classes of Spec 01), or `E001` / `E002` / `E003` for a promotion guard |
| `error.message` | the error text |
| `error.hint` | optional: what to try next |

The process exit code is the same with and without `--json`. On failure stderr still shows the usual
error output, so a script reads stdout only. An error raised before the command runs (unknown flag or
subcommand) is not enveloped: stdout is empty and the exit code is 1.

## `heraut --version`

Prints the heraut version banner (logo + tagline + `heraut <version>`), with the version
string injected from ldflags. To check the external CLI heraut orchestrates (`git`) — whether
it is on `PATH` — and each publish destination's token, use `heraut check runtime` instead.

## `heraut init`

Generate a new `.heraut.yml` interactively or non-interactively.

```
heraut init                # interactive wizard (huh-based prompts)
heraut init --defaults     # write an opinionated default config, no prompts
heraut init --overwrite    # overwrite an existing config without prompting
```

The wizard needs a terminal on both stdin and stdout. Without one (a script, CI, an agent) and without `--defaults`, `init` exits with the Usage code (1) before prompting, and the message names `--defaults` (with `--overwrite` for an existing file) and the hand-written alternative.

| Flag          | Default | Description                                                                                                  |
|---------------|---------|--------------------------------------------------------------------------------------------------------------|
| `--defaults`  | `false` | Write a non-interactive default config (semver, prefix `"v"`, `CHANGELOG.md`, a release with notes) and skip the wizard. It writes no `forges:` entry: each run finds the forge from the CI job or the git origin, as for a hand-written minimal config. After writing, `init` names the GitHub or GitLab forge it detects that way (CI markers first, then an origin on github.com or gitlab.com), or warns that `heraut release` needs a `forges:` entry when it detects none (a self-hosted origin outside its CI, say); the file is written either way. Requires `--overwrite` when a config already exists at the destination — see `--overwrite` below. |
| `--overwrite` | `false` | Interactive mode: overwrite an existing config file without prompting. `--defaults` mode: **required** to overwrite an existing config at all — without it, `heraut init --defaults` errors rather than silently replacing the file. Unrelated to the `--force` flag on `release`/`changelog`/`version next`/`version current` (which bypasses version-promotion guards and required PR/MR metadata) — `init` doesn't accept `--force` at all. |

**Wizard flow**: strategy → version prefix (or CalVer format, with a custom-format option)
→ common tag format (per-env strategies only) → generate a changelog? (if yes, changelog
output file) → sprint number (only when the CalVer format uses the `SPRINT` token) →
create a release (generate notes and publish) on your forge? (if yes, platform setup —
platform type, repository/project, GitLab CI/CD advisory, token env, API mode) → PR/MR
enrichment policy (+ enrichment forge, only when 2+ forges are configured) →
environments (for per-env strategies, loops to add N envs). Existing config (if any)
pre-populates the answers, so re-running `heraut init` updates instead of replacing.

**Updating keeps what the wizard doesn't ask.** On "Update it?" (and with `--defaults` on an
existing file) the answers are laid over the existing config instead of replacing it: the wizard's
own keys (strategy, `tag_prefix`, CalVer `format`, `sprint`, `tag_format`, each environment's `bump`,
`tag_format`, `source`, `branch` and `disable_*` flags, whether there is a changelog and its
`output`, whether there is a release and its forges, the enrichment policy and forge) take the
answers, and every other key is kept as it was: `hooks`, `git`, `versioning.bump`, `branches`,
`initial_version`, `tag_type`, `commit_message`, `commits.*`, `rendering.*`, `notes`, release
`notes`, `allow_missing_assets`, per-target `assets`, a forge's `api_url`, an environment's `git`,
`changelog` and `release` overrides, and a forge no release target uses (PR data only). Comments
and key order in the file are not kept: the file is rewritten. An unset `tag_prefix` is offered as
the strategy's default (`"v"` for SemVer, `""` for CalVer), so accepting it keeps the tags heraut
reads. The only warnings `heraut init` prints are post-wizard ones: if the platform list or the
environment list itself was edited (an entry added, removed, reordered, or its type changed) such
that the rebuilt list can no longer be matched to the original, it lists exactly which
per-platform or per-environment fields couldn't carry through.

For each platform step, the project/repository field is pre-populated from
`git remote get-url origin` when the current directory is a git repo (SSH and HTTPS
remotes are both supported; falls back silently if detection fails). When GitLab is
selected, the wizard shows an advisory page reminding users running `heraut release`
in a GitLab CI/CD pipeline to use `CI_JOB_TOKEN` instead of `GITLAB_TOKEN` and to
enable "Allow Git push requests to the repository" (Settings › CI/CD › Job token
permissions).

For GitHub, the token step starts on **default chain**, which writes no `token_env`, so publishing
reads `GH_TOKEN`, then `GITHUB_TOKEN` (the enterprise names on GitHub Enterprise Server; Spec 05 §
GitHub). Choosing `GH_TOKEN` or a custom name writes it as `token_env`, which then is the only
variable read. Re-running `heraut init` keeps an existing `token_env` as it is.

When `SPRINT` is chosen as part of the CalVer format, the wizard adds an extra step
asking for the current sprint number. This value is written to `versioning.sprint` and
can be advanced later with `heraut version sprint bump`.

**Output destination**, in priority order: `--config <path>` if passed, else the
`HERAUT_FILE` environment variable if set, else `.config/heraut.yml` if that directory
already exists, else `.heraut.yml`. The file starts with a
`# yaml-language-server: $schema=…` header so IDEs pick up the schema automatically.

## `heraut release`

Run the full release pipeline.

Ctrl-C (SIGINT) or SIGTERM stops the forge requests in flight, and the run fails with the Runtime
code: the preflight token check, the pull-request lookups behind the changelog and the notes, and
publishing. During publishing, a GitHub draft created for assets is deleted on the way out (Spec 05 §
GitHub); by then the tag is pushed, so the repository is in [failure-recovery](../guides/failure-recovery.md)
state C. A GitHub or GitLab publish request whose answer does not start within two minutes fails the
same way.

```
heraut release [--set-version <version>] [--set-build-id <id>] [--pre-release <label>] [--regenerate-changelog] [--dry-run] [--env <name>] [--force] [--offline] [--no-hooks] [--skip-hook <point>[,<point>…]] [--allow-major]
```

| Flag                     | Description                                                                          |
|--------------------------|--------------------------------------------------------------------------------------|
| `--set-version`          | Override the auto-computed version for **any** strategy. Bypasses bump resolution entirely — no git call is made to resolve it. The run still probes for an existing tag (`git tag -l <tag> <tag>+*` under the SemVer strategies, the exact tag under CalVer) and fails with `ErrTagExists` (Runtime exit code) if the version is already released, before anything is committed or pushed ([ADR-0073](../adr/0073-set-version-always-probes-for-an-existing-tag.md), extending [ADR-0065](../adr/0065-branch-aware-semver-resolution.md)). `--force` never skips the probe ([ADR-0081](../adr/0081-force-means-release-from-here.md)); `heraut version next --set-version` probes only with `semver` and a `versioning.branches` block. The value is rendered through the active strategy's tag shape exactly like an auto-resolved version would be: through the effective `tag_format` when one applies (per-env strategies, or a top-level `tag_format`; an optional leading `v` is stripped first, since a template has no single prefix), otherwise through `versioning.tag_prefix` (default `"v"` for SemVer strategies, `""` for CalVer; the configured prefix is what is stripped and re-applied). A full tag already carrying the right prefix round-trips unchanged. Under `semver`/`semver-per-env`, the prefix-stripped value must be a valid SemVer v2 version (`MAJOR.MINOR.PATCH[-pre-release]`, e.g. `1.4.0` or `1.4.0-rc.1`) — with `tag_prefix: "rel-"`, both `--set-version 1.2.3` and `--set-version rel-1.2.3` give `rel-1.2.3`; build metadata (`+…`) is rejected with a hint to use `--set-build-id` instead, and a value that fails to parse names the configured prefix in the error when it isn't the `"v"` default (ADR-0064). Under `calver`/`calver-per-env` the prefix-stripped value must be the canonical form of `versioning.format`: it must parse under the format and equal its own rendering, so with `YYYY.MM.PATCH` `2026.05.3` is accepted while `2026.5.3` and `2026.05.03` are config errors naming the format. Under every strategy the value may contain only `[0-9A-Za-z._+/-]`, so `x$(id)`, `;`, quotes, `*` and `{` are config errors before any strategy check ([ADR-0074](../adr/0074-command-line-values-that-reach-tags-and-hooks.md) addendum). |
| `--set-build-id`         | CI build ID for the tag. Per-env strategies: substituted into the `{build}` token of `tag_format` (which must be `"+{build}"`). Plain semver without `tag_format`: appended as SemVer build metadata (`v1.4.0+158404`). Under `semver`/`semver-per-env` the resulting `<version>+<id>` must itself be valid SemVer — the build ID must be dot-separated `[0-9A-Za-z-]` identifiers — or heraut rejects it with a config error (ADR-0064); `calver`/`calver-per-env` accept letters, digits, `.`, `_` and `-` (every strategy rejects other characters, [ADR-0074](../adr/0074-command-line-values-that-reach-tags-and-hooks.md)). Requires `--set-version`. `--set-version` must not itself carry build metadata (`"+…"`) when `--set-build-id` is also given. |
| `--regenerate-changelog` | Rebuild the entire changelog and re-enrich every section (batched per platform; one API call per commit on GitLab) instead of incrementally splicing just the new section. See [ADR-0038](../adr/0038-incremental-changelog.md). |
| `--dry-run`              | Print the action plan; execute nothing. No git writes, no network calls, no file writes outside `/tmp`. Read-only git calls (tag list, log) still execute so the resolved version is accurate. |
| `--json`                 | Only with `--dry-run` (otherwise a Usage error, exit 1): print the plan as one JSON envelope ([§ Machine-readable output](#machine-readable-output)) instead of the `[dry-run]` lines. `data` is `{tag, version, current_tag, pre_release, steps}`; `steps` lists, in the order a real run follows, `{action, point, target, commands, stage, notes, assets, pre_release, push_options}` entries (empty fields omitted). `action` is `hook` (with `point`: `post_bump`, `pre_changelog`, `pre_tag`, `post_tag`, `pre_release` or `post_release`, the rendered `commands` and `stage` patterns, and `target` the platform for the two per-platform points), `changelog`, `commit_changelog` (`target` the file), `tag`, `push_tag` (`target` the tag; it and `commit_changelog` carry `push_options`, the `git.push_options` their push sends; `push_tag` is the push step, and its `refs` lists the refspecs it sends — the branch refspec when a changelog commit goes with the tag, then `refs/tags/<tag>` — with `atomic: true` when they go in one `git push --atomic`, [ADR-0083](../adr/0083-atomic-release-push.md)), `notes` (single platform: generated once before publishing) or `publish` (`target` the platform; `notes`, `assets`, `pre_release` say what goes with it). Hooks are rendered, never run; `--no-hooks` and `disable_changelog` remove their steps as in a real run. Resolution warnings go in `warnings`. |
| `--env`                  | Active environment (required for per-env strategies, and an error under any other strategy, [ADR-0074](../adr/0074-command-line-values-that-reach-tags-and-hooks.md)). `auto` resolves it from the current git branch against each environment's `branch:` instead of naming one explicitly. |
| `--force`                | "Release from here" ([ADR-0081](../adr/0081-force-means-release-from-here.md)): lifts E002 (destination ahead, [ADR-0007](../adr/0007-version-promotion-error-handling.md)), the unlisted-branch refusal of `versioning.branches` (without `--force`, `release` exits with a Config error when the current branch matches no entry or cannot be determined — detached HEAD with no `CI_COMMIT_BRANCH` / `GITHUB_REF_NAME` (branch refs only) / `BUILD_SOURCEBRANCH` (`refs/heads/` refs only)), and the per-environment `branch:` guard. Nothing else: E001 (target tag exists) and E003 are never bypassed, and E001 stops the run before anything is written; the `--set-version` tag probe runs as usual; `commits.enrichment_policy: required` is never downgraded (use `--offline` to release without PR/MR data). `--dry-run` is not refused, and `version next` / `version current` previews are unaffected. |
| `--offline`              | Forces `commits.enrichment_policy: disabled` for this run regardless of what `.heraut.yml` sets, skipping PR/MR enrichment in changelog and release-notes generation. |
| `--no-hooks`             | Skip every configured `hooks:` command (`post_bump`/`pre_changelog`/`pre_tag`/`post_tag`/`pre_release`/`post_release`, [ADR-0053](../adr/0053-release-lifecycle-hooks.md); see [Spec 02 § `hooks`](02-configuration.md#hooks)) for this run, without editing `.heraut.yml`. Distinct from the git pre-commit hooks discussed below — see § Pre-commit hooks and the changelog commit. |
| `--skip-hook`            | Skip individual hook points for this run — one or more of `post_bump`/`pre_changelog`/`pre_tag`/`post_tag`/`pre_release`/`post_release`. Repeatable (`--skip-hook pre_tag --skip-hook post_release`) or comma-separated (`--skip-hook pre_tag,post_release`). When the flag is absent, the same comma-separated list is read from the `HERAUT_SKIP_HOOKS` environment variable. Cannot be combined with `--no-hooks` (error). Unknown names are a config error. See [ADR-0062](../adr/0062-selective-hook-skipping.md) / [Spec 02 § `--skip-hook`](02-configuration.md#--skip-hook-and-heraut_skip_hooks). |
| `--pre-release`          | Mint a pre-release `<core>-<label>.<N>` (e.g. `v1.4.0-rc.1`) instead of a final release; plain `semver` only, never writes `CHANGELOG.md`. The label is a single SemVer identifier (validated by `semver.ValidatePreReleaseLabel`). Config errors, all exit code 2 and raised before any version-resolution git call: combined with `--set-version` (pass a pre-release value such as `1.4.0-rc.1` to `--set-version` instead); `versioning.strategy` other than `semver`; `versioning.bump.mode: manual`; an invalid label. Series resolution: [Spec 04 § Pre-release lifecycle](04-versioning.md). Resolution failures (`ErrMajorEscalation`, `ErrPreReleaseRegression`) exit with the Runtime code. |
| `--allow-major`          | Lift `versioning.bump.stay_at_v0` for this run, allowing a `0.x` → `1.0.0` major bump that the setting would otherwise hold back to minor; confirm a major that `versioning.bump.confirm_major` would otherwise refuse ([Spec 04 § Confirming major bumps](04-versioning.md#confirming-major-bumps-confirm_major)); with `--pre-release`, also lifts the block on a pre-release series escalating to a new major. The two triggers are asymmetric: `stay_at_v0` downgrades the bump to minor with a warning, while the series block is an error that `--allow-major` turns into permission. No effect without one of them, with `--set-version`, once the major version is ≥ 1 (for `stay_at_v0` alone), or — for the `semver` strategy — under `bump.mode: manual`. Deliberately not `--force`. See [ADR-0063](../adr/0063-hold-major-at-v0.md) / [Spec 04 § Staying at v0](04-versioning.md#staying-at-v0-stay_at_v0). |

> **`{build}` tag formats:** with a `tag_format` containing `{build}`, pass `--set-build-id <id>`
> (requires `--set-version`) to render and publish a release per build — this creates one
> platform release per build, by design. Omitting the build ID is a configuration error (exit
> code 2). See [Spec 02 § `{build}` token](02-configuration.md#build-token--ci-build-ids).

Without a `release:` block (at the root or on the active environment), `heraut release` tags only:
it runs the changelog, commit, tag and push steps, creates no release-notes or publish step even
when a forge auto-detects, and warns `publishing is off: the config has no release: block, so no
forge release is created (add release: {} to publish)` (in `--json`, under `warnings`). With a
`release:` block it requires at least one **resolvable** publish destination — an explicit
`release.targets` entry, or a forge that auto-detects from CI/git origin and has a publish driver
(`github`/`gitlab`; `azure_devops` never counts, see
[Spec 02 § Platform drivers](02-configuration.md#platform-drivers)). A `release:` block with zero
resolvable destinations is a configuration error, naming both ways out: declare a target, or remove
the block to tag only.

**Action sequence** ([ADR-0011](../adr/0011-single-pipeline-release-via-pre-computation.md), [ADR-0012](../adr/0012-changelog-commit-ownership.md)) — for where the six `hooks:` points ([Spec 02 § `hooks`](02-configuration.md#hooks)) fall relative to these steps, see [Guide: Release pipeline and hook positions](../guides/release-pipeline-and-hooks.md):

1. **Preflight** — always: `config.Validate`. Unless `--dry-run`: also the branch guard
   (§ Per-environment fields → `branch` in [Spec 02](02-configuration.md)) and a runtime
   check (`git` on `PATH`, `git config user.name`/`user.email` set). There is no
   working-tree cleanliness check. Always, `--dry-run` included: a shallow clone
   (`git rev-parse --is-shallow-repository` prints `true`) is refused with the Runtime code (3)
   before the version is resolved, since a cut history can hide the last tag or part of the
   commit range and give a wrong version or changelog. The hint names `git fetch --unshallow
   --tags`, `fetch-depth: 0` (GitHub Actions) and `GIT_DEPTH: "0"` (GitLab CI). `--set-version` is
   not exempt: the changelog still reads the history. A branch with no commit yet (`git rev-parse
   --verify HEAD` fails while `git symbolic-ref HEAD` names a branch) is refused the same way:
   "the repository has no commits yet".
2. **Resolve next version** — strategy-specific (see [Spec 04](04-versioning.md))
3. **Generate changelog** (if `changelog` is configured and not disabled for the env)
   — writes to `changelog.output` (default `CHANGELOG.md`)
4. **Commit changelog** — `chore(release): <version>`, committed locally; it reaches `origin` with
   the tag in step 6 ([ADR-0083](../adr/0083-atomic-release-push.md)). If the
   regenerated changelog is byte-identical to the last commit (`git add` stages nothing —
   a re-run after a partial release within the same minute, since the footer carries a timestamp to
   the minute, or a release with no changelog-worthy commits), the
   commit is **skipped** with a warning naming the file, and the pipeline continues to tag
   and publish rather than failing on git's "nothing to commit" exit. The branch is still pushed
   in step 6 when `HEAD` is ahead of its upstream, so a retry after a failed push delivers
   the release commit the tag points at; a detached `HEAD` or a branch without upstream is
   left alone.
   On a detached `HEAD` (GitLab CI always checks out the commit, not the branch) the push names
   the CI job's branch instead: `HEAD:refs/heads/<branch>`, with the branch from
   `CI_COMMIT_BRANCH`, `GITHUB_REF_NAME` (when `GITHUB_REF_TYPE` is `branch`) or Azure's
   `BUILD_SOURCEBRANCH` (a `refs/heads/` ref). That branch must have been fetched
   (`refs/remotes/origin/<branch>` exists), so heraut never creates a branch on the remote. With no
   CI branch, or one that was not fetched, the run stops before anything is resolved or written,
   `--dry-run` included, with the Runtime code (3) and a hint to check out the branch. This
   lookup runs only when the run commits and pushes: `heraut release` with a changelog that is not
   disabled for the env, and `heraut changelog --commit`/`--tag` without `--no-push`.
5. **Create git tag** (annotated by default; set `versioning.tag_type: lightweight` to use a bare ref
   tag) on the changelog commit, locally, after the `pre_tag` hooks.
6. **Push** — one step that sends the branch (when step 4 committed, or `HEAD` is ahead of its
   upstream) and the tag, labelled "Push commit and tag", or "Push tag" when the run has no
   changelog commit step:
   - **Both refs, one atomic push:** `git push --atomic origin <branch refspec> refs/tags/<tag>`,
     where the branch refspec is `HEAD`, or `HEAD:refs/heads/<branch>` from a detached `HEAD`. The
     server applies both refs or neither. Used when `git.push_options.commit` and `.tag` are equal
     (both empty by default); the push carries that list.
   - **Two pushes,** the branch then the tag, each with its own list, when the two lists differ: one
     push carries one set of options, and the lists exist to treat the two pushes differently
     ([Spec 02 § `git`](02-configuration.md#git)). A server that refuses `--atomic` ("the receiving
     end does not support --atomic push", before anything is sent) gets the same two pushes, and the
     step says so under its line.
   - **The tag alone** (`git push origin refs/tags/<tag>`, carrying `git.push_options.tag`, no
     `--atomic`) when the branch has nothing new: the changelog is disabled, the run is a SemVer
     pre-release, or nothing was committed and `HEAD` is not ahead of its upstream.

   **When a push fails,** heraut deletes the local tag it created in step 5 and the step's error
   says what reached `origin` and what did not: "nothing was pushed: the release commit `<sha>` is
   only on your local `<branch>`", or, after a branch push in the two-push case, "`<branch>` on
   origin has the release commit `<sha>`, but the tag `<tag>` was not pushed". It ends with the next
   command: run the same heraut command again (from the branch's new tip in the second case). The
   retry regenerates the same version and changelog, commits nothing, and pushes what is missing. If
   the local tag cannot be deleted, the message gives `git tag -d <tag>` first. The `post_tag` hooks
   run after this step, so they run only once the tag is on `origin`.
7. **For each target** in `release.targets` (in declared order, or the single resolved
   forge with default options when `release.targets` is omitted):
   1. **Generate release notes** — regenerated independently for *this* target, using
      *its* link context, since a multi-target release can point at different forges
      with different URLs. `release.notes` (defaulted per [ADR-0046](../adr/0046-release-block-atomicity.md)
      when `release:` is present at all — see [Spec 02 § `release`](02-configuration.md#release))
      supplies rendering overrides.
   2. Create the release: a `POST /repos/{owner}/{repo}/releases` request for GitHub, or a
      `POST /projects/:id/releases` request for GitLab.
   3. Upload assets matching glob patterns (on GitHub the release is created as a draft, the
      files are uploaded, then the draft is published — see
      [Spec 05](05-generators-and-platforms.md)). Every matched file must lie under the
      repository root (the working directory) once symlinks are resolved; a match outside it
      fails the step before any request, so a pattern like `/etc/*` or `../*` cannot publish
      files that are not part of the project. Two matches with the same basename, or a match that is
      not a regular file, are refused too; for a GitHub target, so are two basenames GitHub would
      publish as one (it renames special characters and compares names without case, Spec 05 §
      GitHub). These rules are checked once before anything is
      committed or pushed (right after the `post_bump` hooks), so a refused asset stops the run
      before the changelog commit and the tag, and a `--dry-run` reports it too; a pattern that
      matches nothing is also an error at that point unless `release.allow_missing_assets: true` is set (a `--dry-run` only warns, since hooks do not run in it; [ADR-0076](../adr/0076-a-release-asset-pattern-must-match-a-file.md)).

The version is pre-computed in step 2 and re-used in every subsequent step
([ADR-0011](../adr/0011-single-pipeline-release-via-pre-computation.md)) — no driver
re-resolves it.

### The remote is always `origin`

heraut pushes the changelog commit (`HEAD`, or `HEAD:refs/heads/<branch>` from a detached
`HEAD`) and the tag (`refs/tags/<tag>`), § `heraut release` step 6, to a
remote named `origin`, and reads `git remote get-url origin` to detect the forge when none is configured
and no CI environment names it. There is no setting for another remote name. A checkout whose upstream
is called something else (a fork workflow, say) needs a remote called `origin` pointing at the repository
to release: `git remote rename`, or `git remote add origin <url>`. Making the name configurable was
considered and left out (T394): it would touch the schema, the sample and every recovery command for a
need nobody has reported.

### Pre-commit hooks and the changelog commit

heraut runs `git commit` without `--no-verify` — hooks always fire. If your pre-commit
hooks run linters (e.g. `typos`, `markdownlint`) against staged files, they will also
run against `CHANGELOG.md`. Because changelog content comes from commit messages
verbatim, linters frequently produce false positives on it (unusual words, non-standard
casing, etc.).

The correct fix is to **exclude the changelog file from those linters** in your project's
tool configuration — not to bypass hooks. Examples:

```toml
# .config/typos/config.toml (or typos.toml)
extend-exclude = ["CHANGELOG.md"]
```

```yaml
# .markdownlint.yml
# or add to .markdownlintignore
```

heraut will never pass `--no-verify` to `git commit`. Bypassing hooks removes safety
checks (commit-message validation, signing, etc.) that are unrelated to the linting
false-positive problem.

## `heraut changelog`

Resolve the next version, optionally generate a changelog, optionally commit and tag —
without publishing to any release platform.

Ctrl-C (SIGINT) or SIGTERM during the pull-request lookups stops them, and the run fails with the
Runtime code before the changelog is written.

Like `heraut release`, it refuses a shallow clone and a branch with no commit yet with the Runtime
code (3) before resolving, `--dry-run` and `--set-version` included
([§ `heraut release`](#heraut-release) step 1).

```
heraut changelog [--commit] [--tag] [--no-push] [--set-version <version>] [--regenerate] [--dry-run] [--env <name>] [--force] [--offline] [--no-hooks] [--skip-hook <point>[,<point>…]] [--allow-major]
```

| Flag           | Description                                                                                              |
|----------------|----------------------------------------------------------------------------------------------------------|
| `--commit`     | After generating, commit `CHANGELOG.md` and push.                                                        |
| `--tag`        | After committing, create and push a git tag on that commit. Implies `--commit`.                          |
| `--no-push`    | Commit and tag locally without pushing: the push step is left out. Only meaningful with `--commit`/`--tag`. |
| `--set-version`| Override the auto-computed version. Bypasses bump resolution. Same validation as `heraut release --set-version` (ADR-0064): non-empty, only `[0-9A-Za-z._+/-]` (so no whitespace or shell syntax), and — under `semver`/`semver-per-env` — a valid SemVer v2 version carrying no build metadata, or — under `calver`/`calver-per-env` — the canonical form of `versioning.format`. The tag-collision probe ([ADR-0073](../adr/0073-set-version-always-probes-for-an-existing-tag.md)) runs only with `--tag`: re-rendering the changelog of an already-released version without `--tag` is not a collision. |
| `--set-build-id` | CI build ID for the tag. Per-env strategies: substituted into the `{build}` token of `tag_format` (which must be `"+{build}"`). Plain semver without `tag_format`: appended as SemVer build metadata (`v1.4.0+158404`). Under `semver`/`semver-per-env` the resulting `<version>+<id>` must itself be valid SemVer — the build ID must be dot-separated `[0-9A-Za-z-]` identifiers — or heraut rejects it with a config error (ADR-0064); `calver`/`calver-per-env` accept letters, digits, `.`, `_` and `-` (every strategy rejects other characters, [ADR-0074](../adr/0074-command-line-values-that-reach-tags-and-hooks.md)). Requires `--set-version`. `--set-version` must not itself carry build metadata (`"+…"`) when `--set-build-id` is also given. |
| `--regenerate` | Rebuild the entire changelog and re-enrich every section (batched per platform; one API call per commit on GitLab) instead of incrementally splicing just the new section. See [ADR-0038](../adr/0038-incremental-changelog.md). |
| `--dry-run`    | Print the action plan; execute nothing.                                                                  |
| `--env`        | Active environment.                                                                                      |
| `--force`      | Same meaning as `heraut release --force` ([ADR-0081](../adr/0081-force-means-release-from-here.md)): lifts E002 and the branch guards (the per-environment `branch:` guard, and with `--tag` the unlisted-branch refusal of `versioning.branches`); E001 and E003 are never bypassed, and missing PR/MR data is never forced (use `--offline`). Without `--tag`, or with `--dry-run`, the unlisted-branch check does not run. |
| `--offline`    | Forces `commits.enrichment_policy: disabled` for this run, skipping PR/MR enrichment.                    |
| `--no-hooks`   | Skip every configured `hooks:` command (`post_bump`/`pre_changelog`/`pre_tag`/`post_tag` — this pipeline never publishes, so `pre_release`/`post_release` never apply) for this run, without editing `.heraut.yml`. See [ADR-0053](../adr/0053-release-lifecycle-hooks.md) / [Spec 02 § `hooks`](02-configuration.md#hooks). |
| `--skip-hook`  | Skip individual hook points for this run — one or more of `post_bump`/`pre_changelog`/`pre_tag`/`post_tag` (repeatable or comma-separated); `pre_release`/`post_release` are rejected, since this pipeline never publishes. Also read from `HERAUT_SKIP_HOOKS` when the flag is absent. Cannot be combined with `--no-hooks` (error). See [ADR-0062](../adr/0062-selective-hook-skipping.md) / [Spec 02 § `--skip-hook`](02-configuration.md#--skip-hook-and-heraut_skip_hooks). |
| `--allow-major` | Lift `versioning.bump.stay_at_v0` for this run, allowing a `0.x` → `1.0.0` major bump that the setting would otherwise hold back to minor, and confirm a major that `versioning.bump.confirm_major` would otherwise refuse ([Spec 04 § Confirming major bumps](04-versioning.md#confirming-major-bumps-confirm_major)). No effect without one of them, with `--set-version`, once the major version is ≥ 1 with `stay_at_v0` alone, or — for the `semver` strategy — under `bump.mode: manual`. Deliberately not `--force`. See [ADR-0063](../adr/0063-hold-major-at-v0.md) / [Spec 04 § Staying at v0](04-versioning.md#staying-at-v0-stay_at_v0). |

**Action sequence** (with `--tag`) — for where `hooks:` points fall
relative to these steps, see [Guide: Release pipeline and hook positions](../guides/release-pipeline-and-hooks.md):

1. Resolve next version (or use `--set-version`)
2. Generate and update `CHANGELOG.md` (only if `changelog` is configured)
3. Commit — `chore(release): <version>`, locally. If
   `git add` stages nothing (the changelog is byte-identical to the last commit), the
   commit is skipped with a warning naming the file; with `--tag` the tag is still created
   on the current `HEAD`. The branch is still pushed in step 5 when `HEAD` is ahead of its upstream
   (a retry after a failed push); a detached `HEAD` or a branch without upstream is left alone.
4. Create a git tag (annotated by default; set `versioning.tag_type: lightweight` for a bare ref tag) on that commit
5. Push — the same step as `heraut release` step 6: the branch and the tag in one
   `git push --atomic` when their `git.push_options` lists are equal, else two pushes; the tag alone
   when the branch has nothing new. A failed push deletes the local tag and says what reached
   `origin`. Without `--tag`, the step ("Push commit") pushes the branch only, with
   `git.push_options.commit`. Skipped with `--no-push`.

With `--no-push`, the commit and tag are created locally only; push them yourself (or
let a CI job own pushing) afterwards. The flag is a no-op without `--commit`/`--tag`,
since nothing is committed or tagged to push.

No heraut command publishes a platform release for a tag that already exists (`--set-version`
refuses a taken version, [ADR-0073](../adr/0073-set-version-always-probes-for-an-existing-tag.md)); to
publish one, see the failure-recovery guide's state C (tag pushed, no release).

If the active environment has `disable_changelog: true`, changelog generation and the
git commit are skipped. If `--tag` was also passed, the tag is still created and pushed
— only the changelog step is suppressed. If neither `--tag` nor any other work remains,
the command exits 0 with an info message.

### Tag-only workflow (no `release` block required)

`heraut changelog --tag` is valid even when no `changelog:` block is configured.
It resolves the next version, creates an annotated tag, and pushes — nothing else.
This is useful when:

- The changelog is maintained manually or by another tool.
- A CI pipeline needs a versioned tag to trigger downstream jobs, but the GitHub/GitLab
  release will be created separately.
- You want to use heraut purely for version resolution and tagging, without committing
  to any platform integration.

```yaml
# Minimal .heraut.yml for tag-only use
version: "1"
versioning:
  strategy: semver
  tag_prefix: "v"
# No changelog block, no release block — heraut changelog --tag still works.
```

Unlike `heraut release`, this command does **not** require a resolvable `release.targets`
entry.

## `heraut notes`

Print the release notes of one tag: the changelog's groups and commit lines for the range from the
tag's previous release to the tag. Read-only: no commit, tag, push, publish or hook. Meant for text
that leaves heraut, such as an app store submission.

```
heraut notes <tag> [--from <tag>] [--format markdown|text] [--template <file>] [--output <file> [--overwrite]] [--env <name>] [--offline]
```

| Flag         | Description |
|--------------|-------------|
| `--from`     | Lower bound of the range, instead of the tag's previous release. Must be a tag in the history of `<tag>`. Spans several pre-releases into one text, for example `--from v7.7.0` on `v7.8.0`. |
| `--format`   | `markdown` (default) prints the rendered template as it is. `text` converts that Markdown to plain text with a CommonMark parser: headings become plain lines, list items keep their `- `, emphasis, strong and code-span markers and link URLs are dropped. Text that is not formatting in CommonMark (`snake_case`) is untouched; text that is (`*stars*`) loses its markers, as a Markdown viewer would show it. |
| `--template` | Template file for this run; replaces `notes.template`. |
| `--output`   | Write the notes to this file instead of stdout. An existing path, a symlink included, is refused unless `--overwrite` is passed, so a mistyped or injected path cannot silently replace a file. |
| `--overwrite` | Let `--output` replace an existing file. Without `--output` it is a usage error (exit 1). |
| `--env`      | Active environment; required for the per-env strategies. |
| `--offline`  | Forces `commits.enrichment_policy: disabled` for this run. |

The bound is the previous release reachable **from the requested tag**, not from `HEAD`, so a tag cut
on a maintenance line is bounded by that line. A SemVer final skips pre-releases when looking for its
previous release; a pre-release is bounded by the previous tag of any kind
([ADR-0064](../adr/0064-semver-v2-compliance.md)).

By default the output has no release heading and no hash, author or PR reference on the commit lines:

```markdown
### 🚀 Features

- *(auth)* Add biometric login

- [**breaking**] Drop the v1 sync API ([PROJ-12](https://example.com/PROJ-12))


### 🐛 Bug Fixes

- *(ui)* Fix crash when rotating the settings screen
```

The group headings are the `commits.types` labels (emoji included), and the blank lines are the
changelog's own spacing; `--format text` collapses them.

The `notes:` block ([Spec 02 § `notes`](02-configuration.md#notes)) reshapes it.

| Situation | Result |
|---|---|
| tag, or `--from` tag, does not exist | Runtime error (3) naming it; nothing is written |
| `<tag>` is not a release tag of the strategy and `--env` (a build marker, another environment's tag) | Runtime error (3) |
| `--from` is not in the history of `<tag>` | Runtime error (3) |
| git itself fails (not a repository, git missing) | Runtime error (3) carrying git's message |
| interrupted (Ctrl-C, SIGTERM) during a pull-request lookup | Runtime error (3); nothing is printed or written |
| `--format` is neither `markdown` nor `text` | Usage error (1) |
| per-env strategy without `--env` | Config error (2) |
| no commit survives `commits.types` / `rendering.excludes` | empty stdout, exit 0, a notice on stderr |
| `--output` names an existing file or symlink and `--overwrite` is not passed | Usage error (1); the file is untouched and nothing is printed |
| `--overwrite` without `--output` | Usage error (1) |
| `--output` cannot be written | Runtime error (3) |
| empty range with `--output` | an empty file |

Warnings and degraded-run notices go to stderr, so `heraut notes v7.8.0 > store.txt` captures only
the notes. A pipeline that publishes to a store can run
`heraut release && heraut notes "$(heraut version current)" --format text --output store.txt`
(add `--overwrite` when `store.txt` survives from an earlier run).

## `heraut version next`

Compute and print the next version without side effects. Useful in CI to capture the
version before invoking other tools.

```
heraut version next [--env <name>] [--force] [--allow-major] [--pre-release <label>] [--set-version <version>] [--set-build-id <id>] [--json]
```

With `--json` ([§ Machine-readable output](#machine-readable-output)), `data` is `{"tag", "version", "current_tag", "bump"}`: the tag that would be created, its bare version, the tag it bumps from and the bump (`patch`, `minor` or `major`). `current_tag` and `bump` are omitted when there is no previous tag or the strategy has no bump (CalVer, `--set-version`). Hold-back and ordering warnings go in `warnings` instead of stderr.

Before resolving, runs the same semantic validation as `heraut check config`. A config
error prints the same path/hint output and exits with the Config code (2) without
attempting resolution.

Exits non-zero if a promotion guard trips (E001/E002/E003).

In a shallow clone it still prints the version, with a warning on stderr (in `--json`, in
`warnings`) that the history may be cut off and the version wrong; `release` and `changelog`
refuse the same clone. On a branch with no commit yet it prints no version and exits with the
Runtime code (3): "the repository has no commits yet".

With `--pre-release <label>`, `version next` prints the pre-release tag `heraut release --pre-release` would create (`v1.4.0-rc.1`), with the same config errors as on `release` (exit code 2) and any series-escalation warning on stderr. See the `--pre-release` row of the [`heraut release` flag table](#heraut-release).

With `--set-version`, `version next` renders instead of computing: it skips version resolution from
git history entirely and prints the tag `heraut release` / `heraut changelog` would create for that
version (`--set-version 1.2.3` → `v1.2.3`; a leading `v` is accepted with the default prefix or a
`tag_format`, but a custom `tag_prefix` strips only itself — see the `--set-version` row of the
[`heraut release` flag table](#heraut-release)). The config is still loaded and validated, and the
`--env` / branch checks still run, and with `versioning.branches` set the maintenance collision
guard probes for an existing release of that version ([Spec 04 § Maintenance
branches](04-versioning.md#maintenance-branches)), failing with the Runtime code. This is what lets it work under
`bump.mode: manual`, which otherwise always fails with "manual bump mode requires --set-version" (exit
code 3). `--set-build-id` requires `--set-version`; `--allow-major` has no effect with it (an explicit
version is never held back). The flags are validated exactly as on `release` / `changelog` — before the
config is read, exiting with the Config code (2) on a bad value. The SemVer v2 check under
`semver`/`semver-per-env` (ADR-0064) runs later, once the strategy is known from the loaded config —
still the Config code (2), but after `--config` is read rather than in that earlier flag-only pass.

With `versioning.bump.stay_at_v0` set, a breaking change at `0.x` prints a hold-back warning on stderr
(stdout stays exactly the tag); `--allow-major` prints the `v1.0.0` tag it would otherwise hold back. See
[ADR-0063](../adr/0063-hold-major-at-v0.md) / [Spec 04 § Staying at v0](04-versioning.md#staying-at-v0-stay_at_v0).
With `versioning.bump.confirm_major` set, a major is printed as usual and exits 0, with a warning on stderr
(in `--json`, in `warnings`) that `release` and `changelog` refuse it without `--allow-major`
([ADR-0078](../adr/0078-confirm-major-bumps.md)).

> **`{build}` tag formats:** a tag that requires a build ID cannot be inferred from git history, so
> without `--set-version` and `--set-build-id` `version next` exits with the configuration-error
> code (2). Pass both to render it
> (`heraut version next --env uat --set-version 7.4.1 --set-build-id $CI_PIPELINE_ID` → `uat/7.4.1+158404`);
> `heraut changelog` and `heraut release` accept the same two flags (see
> [Spec 02 § `{build}` token](02-configuration.md#build-token--ci-build-ids)).

## `heraut version current`

Print the latest released tag for the active strategy / environment.

```
heraut version current [--env <name>] [--bare] [--include-pre-release] [--force] [--json]
```

With `--json`, `data` is `{"tag", "version"}` (the raw tag and its bare version); `--bare` has no effect.

For SemVer strategies (`semver`, `semver-per-env`), prints the highest-precedence
**release** tag (SemVer §11, decided by heraut, not git's sort); pre-release tags are
skipped. `--include-pre-release` prints the highest tag including pre-releases
(`v1.4.0-rc.2`). CalVer strategies print the latest tag and ignore
`--include-pre-release`. For per-env strategies, resolution is scoped to the active
environment's tag namespace (e.g. the latest `prod/*` tag when `--env prod`). The common
top-level `tag_format` is honoured (no per-environment override required).

Under `semver` with `versioning.branches`, the current branch is detected and matched first
(see [Spec 04 § Maintenance branches](04-versioning.md#maintenance-branches)). On a maintenance
branch the answer is the line's own tag: the highest tag reachable from `HEAD`
(`git tag -l <prefix>* --merged HEAD`) whose core lies in the branch's range — the same base
`version next` and `release` bump from — so `release/1.3` prints `v1.3.1`, never `v2.0.0` from
`main`. With no qualifying tag in range the command fails naming the range (`no tags found in
range 1.3.x reachable from release/1.3`); a glob-matched branch whose range cannot be derived
fails with the same Config error as automatic resolution. Release branches, unlisted branches
and repos without the block are unchanged (no branch detection at all without the block).

By default prints the **raw tag** (including any `{build}` suffix). `--bare` prints the
bare semantic version instead: single-env strips the tag prefix; per-env parses the tag
through the effective `tag_format`, so `main/7.4.1+158404` → `7.4.1`. The
`main/7.4.1-rc.1+158404` → `7.4.1-rc.1` example only applies when `--include-pre-release` is
also passed — without it, a pre-release-only tag set is an error (see below), not a bare
pre-release version. Plain `semver` strips build metadata the same way: `--bare` on
`v1.4.0+158404` prints `1.4.0`.

Before resolving, runs the same semantic validation as `heraut check config`. A config
error prints the same path/hint output and exits with the Config code (2) without
attempting resolution.

Exits non-zero if no qualifying tag exists; when only pre-release tags exist, the error
suggests `--include-pre-release`. In a shallow clone it warns on stderr (in `--json`, in
`warnings`) that tags outside the fetched history are missing, as `version next` does.
With `versioning.branches` set, a branch matching more than one entry, or a glob match whose
range cannot be derived from the branch name, exits with the Config code (2), as on `version
next` and `release`.

## `heraut version sprint bump`

For `calver` / `calver-per-env` strategies whose `format` includes the `SPRINT` token:
increments `versioning.sprint` in `.heraut.yml` and writes the file back.

```
heraut version sprint bump [--dry-run]
```

Run this at the start of each sprint. The next `heraut release` will use the new sprint
number and reset `PATCH` to `0`.

With `--dry-run`, prints the sprint number it would bump to without writing the file.

## `heraut commit verify`

Validate a single commit message against the Conventional Commits grammar
(`type(scope)!: description`, with structural body/footer parsing — see
[ADR-0027](../adr/0027-builtin-conventional-commit-checker.md)).

```
heraut commit verify [message] [--file <path>] [--json]
```

With `--json` ([§ Machine-readable output](#machine-readable-output)), `data` is `{type, scope, breaking, description, tickets}` (`scope` and `tickets` omitted when empty), or `{"skipped": true}` for a merge or fixup commit. An invalid message is `ok:false` with `error.code` `usage` and exit code 1; config findings go to stderr so stdout stays the envelope.

| Flag     | Description                                                                          |
|----------|---------------------------------------------------------------------------------------|
| `--file` | Read the commit message from a file instead of the positional argument. `--file -` reads from stdin. |

Exactly one of a positional `message` argument or `--file` must be given — both or
neither is a usage error.

Validates grammar, then checks the parsed type against `commits.types` (or the
default 11-type list) and, when configured, evaluates every matching
[`commits.rules`](02-configuration.md#commitsrules) entry — unless the message is a
git-generated merge commit or a `fixup!`/`squash!` commit, which are always skipped
(see [Spec 02 § `commits`](02-configuration.md#commits)). The subjects `git revert`
writes, `Revert "<header>"` and `Reapply "<header>"`, are valid when the header they wrap is:
`git revert` commits without running the `commit-msg` hook, so `commit check` sees them as
written. A commit can trip more than
one rule at once; every violation is collected into a single error instead of stopping
at the first. An invalid message exits with the Usage code (1); an invalid
`.heraut.yml` (if one is present) exits with the Config code (2) — same semantic
validation `heraut check config` runs.

On success, prints a recap of the parsed commit — type, scope (when present), the
breaking flag, the description, and any `commits.tickets` matches (matched text and
resolved URL) found anywhere in the message, using the same matching
[`heraut commit tickets`](#heraut-commit-tickets) applies. A skipped merge/fixup commit
prints nothing, same as before this recap existed.

heraut's own `.config/hk.pkl` `commit-msg` hook runs this command via
`go run ./cmd/heraut commit verify --file {{ commit_msg_file }}` instead of `cog verify`.

## `heraut commit check`

Validate every commit in a range — or the full history reachable from `HEAD` when no
range is given — against the same grammar and type allow-list `heraut commit verify`
checks for a single message (see [ADR-0030](../adr/0030-commit-check-rev-range-validation.md)).

```
heraut commit check [rev-range] [--from-latest-tag] [--env <name>]
```

`rev-range` is passed straight through to `git log` — `A..B`, `A...B`, a single ref, or
omitted entirely for every commit reachable from `HEAD`. No heraut-specific range syntax;
git's own range syntax and its own errors on a malformed range are reused as-is.

`--from-latest-tag` checks only commits since the latest tag (for the active `--env`, on
per-env strategies) instead — mutually exclusive with a positional `rev-range` (passing
both is a Usage error). When no tags exist yet, it warns "no tags found — checking full
history" and falls back to the same full-history scan as no range at all. Under `semver` with
`versioning.branches`, the latest tag is the one `version current --include-pre-release` would
print (the line's own tag on a maintenance branch); on a branch those rules cannot place (a
glob match with no derivable range, or several matching entries) it uses the global latest tag
instead of failing.

Every commit in the range is evaluated — an invalid commit does not stop the scan. Merge
and fixup commits are skipped (the same unconditional skip `heraut commit verify` already
applies). By default only invalid commits are printed (short SHA, subject, reason) plus a
summary line (`N of M commits invalid`); the global `--verbose` flag additionally prints
every commit, valid ones included. Exits with the Usage code (1) if any commit is invalid,
or if the range itself cannot be resolved (e.g. malformed `rev-range`, git not on `PATH`)
— same classification as `heraut commit verify`'s single-message case.

## `heraut commit tickets`

Validate `commits.tickets` patterns against a range of commits — or the full history
reachable from `HEAD` when no range is given — using the exact same matching
`heraut release`/`heraut changelog` apply when rendering ticket links in the changelog and
release notes (subject, then body on its own line when non-empty).

```
heraut commit tickets [rev-range] [--from-latest-tag] [--env <name>]
```

`rev-range` and `--from-latest-tag` behave identically to
[`heraut commit check`](#heraut-commit-check) above (same git range syntax, same
mutual-exclusivity error, same "no tags found" fallback).

Requires at least one `commits.tickets` entry to be configured — with none configured,
the command exits with the Usage code (1) rather than silently reporting zero matches,
since running it with nothing to check is a configuration oversight, not a valid result.

For each commit with at least one match, prints the commit (short SHA, subject) followed
by one line per matched ticket (matched text and the resolved URL); `--verbose` also lists
commits with no matches. Always prints a summary line
(`N ticket reference(s) found across M commit(s) analysed`). This is a diagnostic tool, not
a gate: even when **no** commit in the range matches **any** configured pattern — the
strongest signal that a pattern's regex is broken — the command prints a warning but still
exits 0, since a genuinely quiet range (no ticket-referencing work) is also possible.

## `heraut commit create`

Interactively author a Conventional Commits message and run `git commit`. Requires an
interactive terminal (TTY); invoking it from a script or CI pipeline where stdout is not a
TTY is a Usage error (exit code 1) whose message points at the non-interactive route: write the message and check it with `heraut commit verify`, then `git commit -m`.

```
heraut commit create [--all/-a] [--dry-run] [--config <path>]
```

| Flag         | Description                                                                      |
|--------------|----------------------------------------------------------------------------------|
| `--all`/`-a` | Stage all tracked modifications before committing (`git commit -a`).             |
| `--dry-run`  | Print the assembled commit message without staging or committing.                |
| `--config`   | Path to `.heraut.yml` (inherits global default discovery).                       |

**Interactive flow:**

1. **Staging check** — if neither `--all` nor `--dry-run` is set and nothing is staged,
   the wizard first inspects the working tree: a clean tree (nothing to commit) exits
   cleanly with `nothing to commit — working tree clean`; otherwise it asks to confirm a
   `git add -A` before proceeding. Declining cancels cleanly. All these no-ops exit with
   code 0.
2. **Type** — select from `commits.types` in `.heraut.yml` (or the default 11-type
   list when absent): `feat`, `fix`, `security`, `docs`, `chore`, `refactor`, `test`,
   `style`, `perf`, `ci`, `build`. Each built-in type shows a one-line description in the menu.
3. **Scope** — if `commits.scopes` is configured, a select from the list; otherwise
   a free-text field (optional, press Enter to skip).
4. **Subject** — short, imperative description (the commit header after `type(scope): `).
5. **Breaking change** — yes/no; if yes, an optional description populates the
   `BREAKING CHANGE` footer and appends `!` to the header.
6. **Body** — optional multi-line commit body (press Enter twice to finish).
7. **Footers** — optional trailer lines in `Token: value` format (e.g.
   `Closes: #123`); one per line, blank line to stop.
8. **Preview + confirm** — the assembled message is shown in full; confirm to commit or
   cancel (exit code 0, no commit made).

The assembled message is validated with the same logic as `heraut commit verify` before
the confirmation prompt. If validation fails (assembled message violates grammar or type
allow-list), the wizard exits with the Usage code (1) and prints the error — this
situation indicates a bug in the wizard rather than user error.

**`--dry-run`** prints the assembled commit message and a `[dry-run] would run: git commit`
line, then exits with code 0. Staging checks and the interactive confirmation prompt are
both skipped.

**Config** (optional — wizard works without `.heraut.yml`):

- `commits.types` customizes the type menu — merged over the built-in defaults (`remove:` drops one).
- `commits.scopes` switches the scope field from free text to a select menu (and, with `scopes_restricted: true`, is enforced by `heraut commit verify`).

**Exit codes:**

| Code | Meaning                                                    |
|------|------------------------------------------------------------|
| 0    | Commit created, or cancelled/declined by user, or dry-run. |
| 1    | Usage error: non-TTY, guard failure, invalid footer syntax. |
| 2    | Config error: `.heraut.yml` fails to parse or validate.    |

## `heraut check`

Run preflight validations. Both `heraut release` and `heraut changelog` run these
automatically before doing any work; running them directly is useful in CI as a
separate validation step.

```
heraut check [--env <name>] [--offline] [--json]    # runs config + runtime
heraut check config [--json]                        # offline only: parse + semantic validation
heraut check runtime [--env <name>] [--json]        # online: binaries + tokens + git user
```

**`--json`** ([§ Machine-readable output](#machine-readable-output)) replaces the report with one envelope.
`data.config` is `{path, source, found, valid, errors: [{path, message, hint}]}` (`check config` returns that
object as `data`); `data.runtime` is `{checks: [{section, name, status, detail}]}` with `status` one of `ok`,
`warn` (advisory, does not fail the run) or `fail` (`check runtime` returns that object as `data`). A failing run
sends `ok:false` and the exit code of the text mode, with `data` still carrying the findings; a config that cannot
be read at all (malformed YAML) has no `data`.

`--env` and `--offline` apply to bare `check` (and `--env` to `check runtime`) — `check
config` takes neither, since it's pure offline YAML validation with no runtime or
per-environment dimension.

Runs both sections in sequence (Config, then Runtime) and reports a combined summary.
Ctrl-C (SIGINT) or SIGTERM during a token check stops the request, and the check fails with the
Runtime code.

**No config file found**: like `heraut check runtime`, bare `check` degrades instead of
hard-failing — the Config section prints a warning and is skipped, and the Runtime
section falls back to the all-tools-required probe (see § `heraut check runtime` below).
**`heraut check config` run standalone does not degrade** — with no config file, it
hard-fails with the Config exit code (2), since running the config subcommand at all is an
explicit request to validate a specific file; there is nothing to skip.

**Exit code**: if the Config section reports any errors, `heraut check` exits with the
Config code (2) — even if Runtime also failed, since a broken config makes that result
unreliable. Otherwise, if Runtime failed, it exits with the Runtime code (3).

### `heraut check config`

Offline. Parses `.heraut.yml` and runs the full semantic validator. No token or
network access required. Errors include the key path, the invalid value, and a hint.

After a successful load, a supplementary line shows the resolved path and the source
that determined it:

```
  .heraut.yml  (from .heraut.yml)
✓ config: ok
```

The source label is one of `--config`, `HERAUT_FILE`, `.config/heraut.yml`, or
`.heraut.yml`.

Example output (with errors):
```
✗ versioning.strategy: invalid value "semvr"
  hint: must be one of: semver, calver, semver-per-env, calver-per-env

✗ versioning.environments.prod.source: cycle detected (prod → staging → prod)
  hint: each promotion source must trace back to an auto env without revisiting envs

2 errors
```

### `heraut check runtime`

Online checks:

- `git` is on `PATH` (publishing calls the forge APIs in process, and the `native`
  generator has no external binary of its own)
- Each effective release target's token is set and can read the target's releases
- `git config user.name` and `git config user.email` are set (required for the
  changelog commit)
- **Working tree** (advisory) — `git status --porcelain`; a dirty tree prints the count
  of uncommitted changes as a warning, never a hard failure.
- **History** — `git rev-parse --is-shallow-repository`; a shallow clone is a hard failure, since
  `heraut release` and `heraut changelog` refuse it. When git cannot answer, the row passes: the
  other git rows report a broken repository.
- **Forge resolution** — hard failure if it fails *and* a publish destination was
  actually requested (an explicit `forges:` block, or a non-empty effective
  `release.targets`); otherwise (zero-config auto-detection with nothing configured)
  the same failure is only an advisory warning, since a changelog-only user may never
  publish.
- **PR data** — its own section, one `pr data` row naming the forge that `changelog`, `release` and
  `notes` ask for pull request data (`<type> <project> on <host>`): `off` under
  `enrichment_policy: disabled` or `--offline`, `none` when no forge resolves, and a warning when
  that forge has no token, since those commands still call its API (unauthenticated, and GitHub's
  GraphQL refuses it) and go without PR data. Only `--dry-run` and `--offline` keep them off the
  network. Never a hard failure.

- **Publishing off** — without a `release:` block, one `publish` row reads `off (no release:
  block)` and no destination is checked (no token probe; the origin is read once, for PR data).
- **No publish destination** (advisory) — when a `release:` block is set but no effective release
  target resolves to a `github` or `gitlab` forge, one `publish` row warns `no release target
  resolves to github or gitlab`; it never fails the check.

When no config file is found, `heraut check runtime` proceeds rather than failing: it prints
`no config found at <path> — checking git only`, checks git, and the `publish` row warns `no
config found, destinations not checked`.

**`--env`**: the Platforms section checks the *effective* `release.targets` list for
the given environment — the env's `release.targets` when non-empty, replacing the root
list entirely; otherwise the root list (same replace semantics as the release pipeline,
see [ADR-0025](../adr/0025-multi-instance-platforms.md)/[ADR-0044](../adr/0044-publishing-config-unification.md)).
Without `--env`, or for an env with no `release.targets` override, the root list is
checked (or the single resolved forge with default options when `release.targets` is
empty). `heraut check` (bare) applies the same `--env`-aware resolution.

## `heraut skill`

Bundles the agent skill that teaches an AI coding agent how to drive heraut ([ADR-0072](../adr/0072-agent-skill.md)):
the safe order of commands, which ones change things, the `--json` contract, the exit codes, and how to show
heraut in docs written for people (no `--json`, the interactive `init`). The file is
embedded in the binary, so it always matches the version it ships with.

```
heraut skill install [--dir <path>] [--force]
heraut skill print
```

| Command | Behaviour |
|---------|-----------|
| `skill print` | writes the `SKILL.md` text to stdout |
| `skill install` | writes it to `<dir>/heraut/SKILL.md` (default `--dir .claude/skills`), creating directories; prints the path |

An installed file identical to the bundled one is left alone (`… is up to date`). A file that differs is not
replaced silently: the command fails with the Usage code (1) naming `--force`. Other agents use
`skill print` and place the text where their tool reads instructions. Write failures exit with the Runtime
code (3).

## Background update hint

After any successful command, heraut performs a non-blocking check against the GitHub
Releases API (timeout 500ms). If a newer version is available, it prints a single line to
stderr after the command's normal output, naming the upgrade command for however the binary
was installed:

```
heraut 1.2.3 available — run: mise upgrade heraut
```

The check is delegated to forge's shared `updatecheck` package and runs at most once per 24
hours (cached under `$XDG_CACHE_HOME/heraut/`). heraut does **not** self-replace its binary —
upgrades go through the package manager (see [ADR-0014](../adr/0014-self-update-architecture.md),
superseded). Disabled in `dev` builds and when `HERAUT_CHECK_UPDATE=false` is set, and skipped
after a `--dry-run`, `--offline` or `--json` run and after `heraut check config`: those promise no
network (Spec 01) or output a script reads.

## `heraut whatsnew`

Show release notes for every version newer than the running build, rendered as
formatted markdown.

```
heraut whatsnew
```

Fetches release notes from the GitHub Releases API for `adaouat/heraut` and renders
every version newer than the current `--version`. If the API is unreachable, falls back
to a local cache (`$XDG_CACHE_HOME/heraut/`), and finally to the changelog embedded in
the binary at build time — so the command still produces useful output offline.

Delegated to forge's shared `updatecheck.WhatsNewCommand` (see
[ADR-0014](../adr/0014-self-update-architecture.md), superseded) — heraut supplies its
repo, current version, cache file, and embedded changelog; forge handles fetching,
caching, version comparison, and rendering.
