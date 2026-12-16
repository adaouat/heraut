# What goes into the changelog

heraut writes two documents from the same commits: `CHANGELOG.md`, which keeps every release in the
repository, and the release notes published with each release. This page says which commits appear,
where, and where their links come from.

## One section per release

Each release adds a section at the top of `CHANGELOG.md`, under the title:

```markdown
<!-- heraut-release: v2.0.0 -->
## [2.0.0](https://github.com/acme/app/compare/v1.0.0..v2.0.0) - 2026-11-06

### 🚀 Features

- *(api)* Add search - ([838b0e3](https://github.com/acme/app/commit/838b0e3…)) by @ada in [#12](https://github.com/acme/app/pull/12)
- [**breaking**] Drop the v1 sync endpoint - ([ee745a2](https://github.com/acme/app/commit/ee745a2…))

### 🐛 Bug Fixes

- Crash on empty query - ([e894217](https://github.com/acme/app/commit/e894217…))
```

The section lists the commits between the previous release and this one. Earlier sections are left as
they are: heraut inserts the new one and doesn't rewrite the rest. The `<!-- heraut-release: … -->`
comments mark where each section starts; keep them. `heraut changelog --regenerate` rebuilds the whole
file from the history, for instance after you change a template.

## Which commits, and in which section

Each commit goes to the section of its type:

| Type | Section |
|---|---|
| `feat` | 🚀 Features |
| `fix` | 🐛 Bug Fixes |
| `security` | 🛡️ Security |
| `refactor` | 🚜 Refactor |
| `docs` | 📚 Documentation |
| `perf` | ⚡ Performance |
| `style` | 🎨 Styling |
| `test` | 🧪 Testing |
| `chore`, `ci` | ⚙️ Miscellaneous Tasks |
| `revert`, and the `Revert "…"` commits `git revert` writes | ◀️ Revert |
| `build`, other types, messages that aren't conventional commits | 💼 Other |

### A commit reverted in the same release

When a commit and its revert land in the same release, the commit stays in its section, marked as
reverted, and the revert's own line is left out. Readers who look for the feature find it, and see
that it did not ship. For `feat: add flowers` followed by `git revert` and `fix: water the plants`,
the changelog reads:

```markdown
### 🚀 Features

- [**reverted**] Add flowers - 744aa32 (reverted in e9d3367)

### 🐛 Bug Fixes

- Water the plants - fea77ec
```

With a forge, the hashes link to the commits, and the line names the author and pull request of the
revert. The pair also leaves the version alone: a reverted `feat` no longer makes the release a minor
one. If every commit since the last tag is such a pair, there is nothing to release and `heraut
release` exits 5 ([exit codes](../reference/exit-codes.md#5-nothing-to-release)).

Only reverts inside the release are paired. A revert of a commit from an earlier release stays in the
Revert section. So does a revert heraut can't match to a commit: a merge revert (`git revert -m`), or a
hand-written one whose subject differs from the original. To match one by hand, end its message with a
`Refs: <commit>` footer naming the commit it reverts.

`heraut notes` marks the line the same way, without the hashes. To show the revert differently, or to
leave reverted commits out, see [Template customization](../guides/template-customization.md).

Some commits never appear:

- release commits (`chore(release): …`) and dependency updates (`chore(deps): …`, `chore(deps-dev): …`),
  and the `chore(pr)` / `chore(pull)` commits some bots make;
- merge commits, and `fixup!` / `squash!` commits;
- anything matching your own `rendering.excludes`:

```yaml
rendering:
  excludes:
    - type: style
    - regex: '^docs\(typo\)'
```

Hidden commits still count for the version: a release of only `chore(deps)` commits is still a patch,
with an empty section. To stop them releasing, see
[How the next version is found](next-version.md#changing-the-levels).

Sections and their names come from `commits.types`: rename one with `render`, reorder them with
`order`, or give a new type its own section. See the configuration reference's
[`commits`](../reference/configuration.md#commits) keys.

## Breaking changes

A commit with `!` (`feat!: …`) or a `BREAKING CHANGE:` footer stays in its type's section, marked
`[**breaking**]`. It is what makes the release a major one.

## The release notes

The release notes of a version use the same sections and lines, with a few differences:

| | `CHANGELOG.md` | Release notes |
|---|---|---|
| Covers | every release, newest first | this release only |
| Lives | in the repository, committed | on the forge's release page |
| Commit bodies and footers | no | yes, under each line |
| New Contributors ❤️ | no | yes, people whose first contribution is in this release ([counted twice?](../guides/pr-data-and-tokens.md#someone-listed-as-new-twice)) |
| Commit Statistics | no | yes: commit counts, days covered, tickets |
| A pre-release | adds nothing | has its own notes, covering the changes since the previous candidate |

`heraut notes <tag>` prints a third, plainer form, for an app store: see
[Release notes for an app store](../guides/store-release-notes.md).

## Where the links come from

| Link | Comes from |
|---|---|
| The commit hash, the compare link in the heading | the forge the document is for: the CI job's forge, or each publish target's |
| The pull request (`#12`, `!12`) and `@handle` | the forge's API, when a token can read it; see [Pull request data in the changelog](../guides/pr-data-and-tokens.md) |
| Tickets (`APP-12`) | your `commits.tickets` patterns; see [Link tickets](../guides/tickets.md) |

Commit and compare links come from the forge heraut knows. In CI, that is the job's own (GitHub Actions
or GitLab CI), even with `--offline`. On your machine, it is the forge of your `forges:` entry or your
git origin, which `--offline` (or `enrichment_policy: disabled`) skips, so the hashes are then plain
text. With no forge at all, they are plain text too. When you publish to several forges, each one's notes link commits on that forge, while
the pull request links all come from the one forge named by `commits.enrichment_forge`.

To change any of this, the lines, headings, footer or whole layout, see
[Customize the changelog and release notes](../guides/template-customization.md).
