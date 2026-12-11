# Run your own steps during a release

Hooks run your own commands at fixed points of a release: write the new version into another file,
build or test before tagging, publish a package or a Docker image after the tag, send a message once
the release is out.

```yaml
hooks:
  post_bump:
    - run: "npm version {{ .Version }} --no-git-tag-version"
      stage: [package.json]          # commit this file with the changelog
  pre_tag:
    - run: "make test"
  post_tag:
    - run: "npm publish"
  post_release:
    - run: "curl -X POST \"$SLACK_WEBHOOK\" -d 'Released {{ .Tag }} on {{ .Platform }}'"
```

Each hook point takes a list of steps, run in order. A step is an object with `run`, the command,
and for two points `stage`, the files it changes (see below).

## Where each hook runs

### `heraut release`

```mermaid
flowchart TD
    A["Preflight<br/>config validate + branch guard + runtime check"] --> B["Resolve version"]
    B --> H1{{"hook: post_bump"}}
    H1 --> C{"--dry-run?"}
    C -- yes --> DR["Render remaining steps as a plan<br/>(nothing executes)"]
    C -- no --> D{"changelog configured and<br/>not disabled for this env?"}
    D -- yes --> H2{{"hook: pre_changelog"}}
    H2 --> E["Generate changelog"]
    E --> F["Commit changelog, locally<br/>(skipped if byte-identical)"]
    F --> H3{{"hook: pre_tag"}}
    D -- no --> H3
    H3 --> G["Create tag"]
    G --> I["Push commit and tag, in one push<br/>(the tag alone when the branch has nothing new)"]
    I --> H4{{"hook: post_tag"}}
    H4 --> J["Generate release notes<br/>(single-target runs only, upfront)"]
    J --> T
    subgraph T["For each release.targets entry, in declared order"]
        direction TB
        H5{{"hook: pre_release<br/>failure skips this target only"}} --> K["Regenerate notes<br/>(multi-target runs only)"]
        K --> L["Create release via GitHub / GitLab API"]
        L --> M["Upload assets"]
        M --> H6{{"hook: post_release<br/>failure warns — target already published"}}
    end
    T --> N["Print summary"]
```

Hooks are the hexagons. `--dry-run` runs none of them: it prints each command as it would run, with
the values filled in.

### `heraut changelog`

```mermaid
flowchart TD
    A["Resolve version"] --> H1{{"hook: post_bump<br/>always fires, even in the disabled-and-no-tag case below"}}
    H1 --> B{"disable_changelog<br/>for this env?"}
    B -- yes --> W["Warn: changelog disabled"]
    W --> C2{"--tag?"}
    C2 -- no --> END1["Exit"]
    C2 -- yes --> R
    B -- no --> R{"--dry-run?"}
    R -- yes --> DR["Render remaining steps as a plan<br/>(nothing executes)"]
    R -- no --> S{"changelog configured and<br/>not disabled?"}
    S -- yes --> H2{{"hook: pre_changelog"}}
    H2 --> Gen["Generate changelog"]
    Gen --> Cd{"--commit or --tag?"}
    Cd -- yes --> Com["Commit changelog, locally"]
    Cd -- no --> Tg
    Com --> Tg{"--tag?"}
    S -- no --> Tg
    Tg -- no --> Pc{"committed and<br/>not --no-push?"}
    Pc -- yes --> PushC["Push commit"]
    Pc -- no --> SUM["Print summary"]
    PushC --> SUM
    Tg -- yes --> H3{{"hook: pre_tag"}}
    H3 --> Tag["Create tag"]
    Tag --> Np{"--no-push?"}
    Np -- no --> Push["Push commit and tag, in one push"]
    Np -- yes --> H4
    Push --> H4{{"hook: post_tag<br/>fires regardless of --no-push"}}
    H4 --> SUM
```

`pre_release` and `post_release` never run here, since `heraut changelog` publishes nothing.

## The hook points

| Point | Runs |
|---|---|
| `post_bump` | Right after the version is known, every time, even in a run that will change nothing else. |
| `pre_changelog` | Before the changelog is written, when one is written this run. |
| `pre_tag` | Before the tag is created, when one is created this run. The release commit is not pushed yet. |
| `post_tag` | After the tag is pushed, and also with `--no-push`. |
| `pre_release` | `heraut release` only: before publishing, once per target. |
| `post_release` | `heraut release` only: after publishing (and uploading files), once per target. |

## Values you can use

Commands are templates: heraut fills these in before running them.

| Value | Example | Available in |
|---|---|---|
| `{{ .Version }}` | `1.2.3` | every point |
| `{{ .Tag }}` | `v1.2.3` | every point |
| `{{ .PreviousTag }}` | `v1.2.2`, empty for the first release | every point |
| `{{ .Env }}` | the `--env` value, empty without one | every point |
| `{{ .Platform }}` | the target's name, e.g. `github` | `pre_release`, `post_release` |

They are Go templates, so one command can branch:
`{{ if eq .Env "prod" }}./deploy.sh{{ end }}`.

## Commit the files a hook changes

A file a hook writes is not committed unless you say so. List it under `stage`, and heraut adds it to
the release commit, next to `CHANGELOG.md`:

```yaml
hooks:
  post_bump:
    - run: "echo {{ .Version }} > VERSION"
      stage: [VERSION]
```

- `stage` works on `post_bump` and `pre_changelog` only, the two points before the release commit.
  On any other point it is a configuration error.
- A pattern that matches no file stops the run.
- In a run that makes no release commit (no changelog, `disable_changelog`, a pre-release,
  `heraut changelog` without `--commit`), the command still runs and its files stay uncommitted,
  with a warning. When no run of the configuration can make that commit, `stage` is a configuration
  error.

## Build and push a Docker image

Build the image in `pre_tag` and push it in `post_tag`:

```yaml
hooks:
  pre_tag:
    - run: "docker build -t registry.example.com/acme/app:{{ .Version }} ."
  post_tag:
    - run: "docker push registry.example.com/acme/app:{{ .Version }}"
```

```console
$ heraut release --dry-run
✓ [1/9] Resolve version — v1.4.0
✓ [2/9] Generate changelog — [dry-run] would write CHANGELOG.md
✓ [3/9] Commit changelog — [dry-run] would commit
✓ [4/9] Run pre_tag hooks — [dry-run] would run: docker build -t registry.example.com/acme/app:1.4.0 .
✓ [5/9] Create tag v1.4.0 — [dry-run] would tag
✓ [6/9] Push commit and tag — [dry-run] would push HEAD and refs/tags/v1.4.0 atomically
✓ [7/9] Run post_tag hooks — [dry-run] would run: docker push registry.example.com/acme/app:1.4.0
✓ [8/9] Generate release notes — [dry-run] would generate
✓ [9/9] Publish to github — [dry-run] would create release
```

Each point is there for a reason:

- **The build runs in `pre_tag`.** The version is known and the changelog is committed, but nothing is
  pushed yet. A failed build stops the run with the remote untouched: fix it and run the same command
  again.
- **The push runs in `post_tag`.** The commit and the tag are on the remote by then, so the registry
  never holds an image for a version the remote refused. It also runs before publishing, so the
  release page never appears without its image. If the image push fails, the run stops with the tag
  pushed and no release: [Recover from a failed release](failure-recovery.md) says how to finish.
- **Not in `pre_release`.** That point runs once per target, so two targets push the image twice. A
  failing `pre_release` also skips only its own target, so the other target publishes without the
  image. `post_release` is too late: the release is already out.

Both hooks run on the machine that runs heraut, in the same run, so the image `pre_tag` builds is
still there when `post_tag` pushes it. In CI, keep them in one job.

## When a hook fails

A failing hook stops the run, and what already happened stays. The release commit and the tag go to
the remote together in one push, after `pre_tag`, so a failing `pre_tag` hook leaves the release commit
on your machine only: fix the hook and run the same command again. A failing `post_tag` hook comes
after that push. [Recover from a failed release](failure-recovery.md) says how to finish.

`pre_release` and `post_release` are the exception, because they run once per target. A failing
`pre_release` skips that target only; a failing `post_release` is reported, but the release is
already out. heraut still tries the other targets, then exits with an error.

## Skip hooks for one run

```bash
heraut release --no-hooks                  # skip them all
heraut release --skip-hook pre_tag         # skip one point (repeatable, or comma-separated)
HERAUT_SKIP_HOOKS=pre_tag,post_tag heraut release
```

`--skip-hook` wins over `HERAUT_SKIP_HOOKS`, and `--no-hooks` over both. `heraut changelog` accepts
the four points it runs.

## Quoting, and configs you didn't write

Values are pasted into the command as they are, then the shell reads it. Quote a value that could
hold a space or shell syntax: `notify '{{ .Tag }}'`. Single quotes keep it inert; double quotes still
run a `$(…)` inside it.

A hook runs with the permissions of whoever runs heraut, CI tokens included. **Never run heraut with
hooks from a `.heraut.yml` you haven't reviewed**, such as the one in a pull request from a fork. Run
it with the base branch's configuration, or pass `--no-hooks`.

## Which shell

Commands run with `sh -c` on Linux and macOS, and with `cmd` on Windows. Write them for the shell of
the machine that runs the release; heraut doesn't translate between the two. A hook's output shows
as it runs.
