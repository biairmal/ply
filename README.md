# ply

ply is a personal CLI that composes AI-coding standards into projects. It layers a shared core with stack-specific rules, so every project gets the same agent instructions and quality gates. It is at an early stage: `ply init` sets up a project, `ply render` applies changes to its settings, and `ply sync` moves it to the
standards of a newer ply, after showing the difference.

## Install

Available once the first release is published:

```sh
mise use -g github:biairmal/ply
```

## Use

```sh
ply init --stack go
```

This writes the agent instructions, skills, checks and CI into the current folder, for Claude Code and Codex. It stops if a
file it needs already exists. The output lists what to run next. [standards/README.md](standards/README.md) describes what
you get.

### Change the standards for one project

Edit `.ply.yml`, then run `ply render`. Every override needs a `reason`, and does one thing:

```yaml
overrides:
  - set: coverage_min # or tools.<name>, sast_baseline, secrets_baseline
    to: 60
    reason: The legacy importer has no tests yet.
  - add: docs:check # `task verify` also runs this task from .ply/local/Taskfile.yml
    reason: The docs are published from this repository.
  - merge: .golangci.yml # lists grow, other values are replaced
    with:
      linters:
        enable: [gocyclo]
    reason: The parser keeps growing.
  - replace: .claude/skills/go-testing # ply leaves this file or folder to you
    reason: We test with Ginkgo.
```

The secret scan, Semgrep and the files that run them are locked. A baseline lets an older project fail on new findings
only.

`.ply/local/` holds what you add: `Taskfile.yml`, `skills/` and `semgrep/`. `ply render` refuses to overwrite a generated
file that you edited by hand, unless you pass `--force`.

### Check a project

`ply audit` lists hand edits, missing files, overrides with their reasons, newer standards, and rules that no tool
enforces. It exits 1 on errors and 0 on warnings. `--json` prints the report for other tools.

## Development

`mise install` installs the pinned tools, and `lefthook install` sets up the git hooks. See [CONTRIBUTING.md](CONTRIBUTING.md) for the git conventions.

```sh
task verify   # lint, test and vulnerability check
task build    # build into bin/
```

On Windows, `task test` runs without the race detector because it needs a C compiler. CI always runs it.
