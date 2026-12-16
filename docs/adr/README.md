# Architecture Decision Records

ADRs document significant architectural choices: what was decided, why, and what
trade-offs were accepted.

| ADR | Title | Status |
|---|---|---|
| [0001](0001-language-go.md) | Implementation Language — Go | Accepted |
| [0002](0002-tool-name-heraut.md) | Tool Name — Héraut / heraut | Accepted |
| [0003](0003-cli-framework-cobra-fang.md) | CLI Framework — cobra + fang | Accepted (framework choice holds; entry point now routes through `github.com/adaouat/forge/cli`, which wraps cobra+fang internally — see body note) |
| [0004](0004-config-format-yaml.md) | Config File Format — YAML | Accepted |
| [0005](0005-config-file-discovery.md) | Config File Discovery — `.config/heraut.yml` and `.heraut.yml` | Accepted |
| [0006](0006-config-naming-generator-platform.md) | Config Naming — generator / platform / release | Accepted (naming superseded by 0044 — `release.platforms`→`release.targets`+`forges:` — and by 0045 — `generator: git-cliff`→native-only) |
| [0007](0007-version-promotion-error-handling.md) | Version Promotion Error Handling (E001 / E002 / E003) | Accepted |
| [0008](0008-promote-source-env.md) | Explicit `source` Field for `bump: promote` Environments | Accepted |
| [0009](0009-generic-perenv-resolver.md) | Generic Per-Env Resolver Design (`perenv` + `tagfmt`) | Accepted |
| [0010](0010-embedded-cliff-toml-default.md) | Embedded `cliff.toml` Default with Optional User Override | Superseded by ADR-0045 |
| [0011](0011-single-pipeline-release-via-pre-computation.md) | Single-Pipeline Release via Version Pre-computation | Accepted (pre-computation decision holds; the sketched step order is superseded by 0021's actual tag→push→notes→publish sequence — see body note) |
| [0012](0012-changelog-commit-ownership.md) | Changelog Commit Ownership and Release Workflow Order | Accepted (commit-ownership decision holds; see 0011's note on step order) |
| [0013](0013-raw-binary-goreleaser-format.md) | Raw Binary GoReleaser Format (No Archives) | Accepted |
| [0014](0014-self-update-architecture.md) | Self-Update Architecture | Superseded by forge ADR-0005 |
| [0015](0015-unified-logging-charm-log.md) | Unified Logging with `charm.land/log` | Rejected, later reversed through forge (`forge/log`) |
| [0016](0016-bundled-docker-image.md) | Bundled Docker Image (Full Release Runner) | Accepted |
| [0017](0017-pipeline-progress-reporter.md) | Pipeline Progress Reporter Pattern | Accepted |
| [0018](0018-ci-build-then-release-pipeline.md) | Self-Bootstrapping CI Release Pipeline | Accepted (decision holds; workflow details amended, see its 2026-11-09 note) |
| [0019](0019-perenv-content-driver-merge.md) | Per-Environment Content-Driver Overrides Deep-Merge | Accepted (merge mechanism holds; the generator-switch-triggers-full-replacement branch never existed, and the `release.platforms`/git-cliff example is superseded by 0044/0045) |
| [0020](0020-platform-base-url.md) | Per-Platform `base_url` for Self-Hosted Instances | Superseded by ADR-0025 |
| [0021](0021-per-platform-release-notes.md) | Release Notes Regenerated Per Platform | Accepted (per-platform regeneration still holds; §Context-injection shape's cocogitto/communique/git-cliff adapter examples are gone — native is the sole generator, 0045) |
| [0022](0022-fat-injection-thin-templates.md) | Fat Injection / Thin git-cliff Templates | Superseded by ADR-0045 (git-cliff templates removed; `internal/generators/gitcliff/` deleted) |
| [0023](0023-remote-metadata-policy.md) | Remote-Metadata Policy for Content Generation | Accepted (`remote_metadata` key renamed to `commits.enrichment_policy` by 0043) |
| [0024](0024-ticket-linking.md) | Ticket Linking via git-cliff link_parsers | Superseded by ADR-0033 (`tickets` moved to `commits.tickets`; git-cliff-only gate unreachable since 0045 made native the sole generator) |
| [0025](0025-multi-instance-platforms.md) | Multi-Instance Same-Platform Releases | Accepted (config surface — `release.platforms` list with unique `name`s — superseded by multiple `forges:` entries + `release.targets` by 0044) |
| [0026](0026-azure-devops-metadata-remote.md) | `changelog.remote` — Explicit Metadata Remote for git-cliff | Accepted (git-cliff-only gate + `api_url` superseded by 0040; `changelog.remote` block removed and replaced by `forges:` + `commits.enrichment_forge` by 0043) |
| [0027](0027-builtin-conventional-commit-checker.md) | Built-in Conventional-Commit Checker | Accepted (`commit_lint` superseded by 0033) |
| [0028](0028-drop-cocogitto-generator.md) | Drop the `cocogitto` Generator Entirely | Accepted |
| [0029](0029-pkl-builtin-commit-verify.md) | Publish a Pkl Builtin for `heraut commit verify` | Accepted |
| [0030](0030-commit-check-rev-range-validation.md) | `heraut commit check` — Rev-Range Conventional-Commit Validation | Accepted |
| [0031](0031-interactive-commit-wizard.md) | `heraut commit create` — Interactive Commit Wizard | Accepted (`commit_lint.*` fields renamed to `commits.*` by 0033) |
| [0032](0032-native-content-generator.md) | Built-in (Native) Content Generator | Accepted (config model + opt-in framing superseded by 0033; "additive, not a replacement" framing superseded by 0045 — native is now the sole generator) |
| [0033](0033-native-config-model.md) | Heraut-Native Config Model — Unified `commits` + `rendering` | Accepted (the `commits.remote_metadata` field it introduced was itself renamed to `commits.enrichment_policy` by 0043; "git-cliff stays functional but unreconciled" ended with 0045) |
| [0034](0034-native-remote-enrichment.md) | Native Remote Enrichment (Phase 2) | Accepted (§3 Azure transport superseded by 0035; first-timer mechanism superseded by 0036; §1 `gh api`/`glab api` transport superseded by 0043's P2 — all enrichment is native `net/http` now; publishing left `gh`/`glab` too, ADR-0069/0077) |
| [0035](0035-azure-enrichment-native-http.md) | Azure DevOps Enrichment via a Native `net/http` Client (not the `az` CLI) | Accepted (`changelog.remote.api_url` reference superseded by 0040; implementation now lives in `internal/forge/azure/`, not `internal/generators/native/enrich_azure.go`) |
| [0036](0036-unified-enrichment-model.md) | Unified Cross-Platform Enrichment Model | Accepted |
| [0037](0037-native-template-api.md) | Native Generator Public Template API | Accepted (block-set table superseded by 0048 — `header`→`release_header`, `release-notes`→`release_notes`, new `title`/`subtitle` blocks; see body note) |
| [0038](0038-incremental-changelog.md) | Incremental Changelog Generation (native) | Accepted (GitLab full-regeneration rate-limit warning superseded by 0042; "preamble preserved verbatim" superseded by 0050 — preamble/postamble now always render fresh) |
| [0039](0039-commit-author-attribution.md) | Commit-Author Attribution (native) | Accepted (GitHub-only scope superseded — GitLab by 0042, Azure by T151; `prFragment` moved from `internal/generators/native/enrich_github.go` to `internal/forge/github/graphql.go` by 0043) |
| [0040](0040-changelog-remote-native-base-url.md) | `changelog.remote` for native + unified `base_url` host override | Superseded by ADR-0043 (`changelog.remote` removed entirely; replaced by `forges:` + `commits.enrichment_forge`) |
| [0041](0041-remote-metadata-required-enforcement-and-force.md) | `remote_metadata: required` enforcement and `--force` override | Accepted (`commits.remote_metadata` renamed to `commits.enrichment_policy` by 0043; enforcement/`--force` semantics unchanged) |
| [0042](0042-gitlab-graphql-enrichment.md) | GitLab enrichment via batched GraphQL | Accepted (transport ported from `glab api graphql` to native `net/http` by 0043 P1; the GraphQL query shapes and behavior described here are otherwise still current) |
| [0043](0043-forge-abstraction.md) | Forge abstraction + unified forges: config | Accepted (P3 framing — publishing folds into `port.Forge` with a transport change — superseded by 0044, which unified config only; publishing later left `gh`/`glab` for `client-go` and `go-github`, ADR-0069/0077) |
| [0044](0044-publishing-config-unification.md) | Publishing config unification — `release.targets` replaces `release.platforms` | Accepted (decision holds; the migration example's `release.notes.generator` key is removed by 0045; its "`gh`/`glab` stay the transport" is amended by 0069/0077) |
| [0045](0045-native-sole-generator.md) | Native as Heraut's Sole Content Generator | Accepted |
| [0046](0046-release-block-atomicity.md) | Release block is one intent, not two | Accepted |
| [0047](0047-changelog-output-resolves-after-version.md) | Changelog output resolves after version, not at config-build time | Accepted |
| [0048](0048-changelog-title-subtitle-blocks.md) | Changelog/release-notes title & subtitle template blocks | Accepted (block-set table superseded by 0049 — `footer`→`release_footer`, new document-level `footer` block) |
| [0049](0049-changelog-release-notes-footer-block.md) | Document-level `footer` block, `footer` → `release_footer` rename | Accepted (the "frozen until `--regenerate`" framing superseded by 0050 — preamble/postamble now always render fresh; block-set table superseded by 0059 — nested `release.*`/`commit.*` namespacing) |
| [0050](0050-changelog-preamble-postamble-always-fresh.md) | Changelog preamble/postamble always render fresh — no more "frozen until regenerate" | Accepted |
| [0051](0051-footer-visual-separator.md) | Automatic blank-line + horizontal-rule separator before `footer` | Accepted |
| [0052](0052-versioning-bump-object-and-overrides.md) | `versioning.bump` becomes an object with mode + per-commit overrides | Accepted |
| [0053](0053-release-lifecycle-hooks.md) | Release lifecycle hooks — arbitrary shell execution via config | Accepted (POSIX-only-in-v1 limitation resolved by 0054 — Windows now runs hooks via `cmd /D /C`) |
| [0054](0054-windows-hook-execution.md) | Windows hook execution — `cmd /D /C`, no per-OS command syntax | Accepted |
| [0055](0055-env-hook-template-variable.md) | `{{ .Env }}` hook template variable — no per-env `hooks:` config | Accepted |
| [0056](0056-configurable-commit-message-rules.md) | `commits.rules` — configurable commit-message pattern rules | Accepted |
| [0057](0057-rendering-trailers.md) | `rendering.trailers` — per-token commit-footer rendering customization | Accepted (`Co-Authored-By`'s "no built-in trailer rule" merge semantics superseded by 0058; config path superseded by 0060 — moved to `rendering.templates.commit.trailers`) |
| [0058](0058-default-coauthored-by-trailer.md) | Built-in default `Co-Authored-By` trailer rendering | Accepted |
| [0059](0059-namespaced-template-blocks.md) | Namespaced template blocks (`release.*` / `commit.*`) | Accepted |
| [0060](0060-rendering-commit-trailers-path.md) | Move `rendering.trailers` to `rendering.templates.commit.trailers` | Accepted |
| [0061](0061-hook-file-staging.md) | Hook-declared file staging + object-only hook config | Accepted |
| [0062](0062-selective-hook-skipping.md) | Selective hook skipping — `--skip-hook` and `HERAUT_SKIP_HOOKS`, by hook point | Accepted |
| [0063](0063-hold-major-at-v0.md) | Hold major bumps at v0 — `versioning.bump.stay_at_v0` and `--allow-major` | Accepted |
| [0064](0064-semver-v2-compliance.md) | SemVer v2 compliance and pre-release lifecycle | Accepted |
| [0065](0065-branch-aware-semver-resolution.md) | Branch-aware SemVer resolution | Accepted |
| [0066](0066-e2e-test-lanes.md) | End-to-end test lanes — hermetic binary lane and opt-in forge lane | Accepted |
| [0067](0067-calver-iso-year-with-week.md) | CalVer `YYYY` is the ISO year when the format has `WW` | Accepted |
| [0068](0068-env-selection-and-branch-guard-exit-code.md) | A missing or unknown `--env` and the branch guard exit with the configuration code | Accepted |
| [0069](0069-gitlab-publish-transport.md) | GitLab publish transport — replace `glab` with `client-go` | Accepted |
| [0070](0070-notes-command.md) | `heraut notes` — release notes of a tag for any consumer | Accepted |
| [0071](0071-machine-readable-output.md) | Machine-readable output — `--json` and one envelope | Accepted |
| [0072](0072-agent-skill.md) | A bundled agent skill — `heraut skill` | Accepted |
| [0073](0073-set-version-always-probes-for-an-existing-tag.md) | `--set-version` always probes for an existing tag | Accepted |
| [0074](0074-command-line-values-that-reach-tags-and-hooks.md) | Command-line values that reach tags and hooks are restricted | Accepted |
| [0075](0075-security-is-a-built-in-commit-type.md) | `security` is a built-in commit type, and the body heuristic goes | Accepted |
| [0076](0076-a-release-asset-pattern-must-match-a-file.md) | A release asset pattern must match a file | Accepted |
| [0077](0077-github-publish-transport.md) | GitHub publish transport — replace `gh` with `go-github` | Accepted |
| [0078](0078-confirm-major-bumps.md) | Confirm major bumps — `versioning.bump.confirm_major` | Accepted |
| [0079](0079-push-options.md) | Push options for the release pushes — `git.push_options` | Accepted |
| [0080](0080-compatibility-after-1-0.md) | Compatibility after 1.0 — SemVer for the CLI, with a deprecation window | Accepted |
| [0081](0081-force-means-release-from-here.md) | `--force` means "release from here" (amends 0007) | Accepted |
| [0082](0082-nothing-to-release-exit-code.md) | "Nothing to release" exits 5 | Accepted |
| [0083](0083-atomic-release-push.md) | The release commit and its tag go in one atomic push | Accepted |
| [0084](0084-a-reverted-commit-is-marked-and-does-not-bump.md) | A commit reverted in its own release is marked, and does not bump | Accepted |
