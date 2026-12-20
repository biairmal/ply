# ply

ply is a personal CLI that composes AI-coding standards into projects. It layers a shared core with stack-specific rules, so every project gets the same agent instructions and quality gates. It is at an early stage: only `ply version` works today.

## Install

Available once the first release is published:

```sh
mise use -g github:biairmal/ply
```

## Development

`mise install` installs the pinned tools, and `lefthook install` sets up the git hooks. See [CONTRIBUTING.md](CONTRIBUTING.md) for the git conventions.

```sh
task verify   # lint, test and vulnerability check
task build    # build into bin/
```

On Windows, `task test` runs without the race detector because it needs a C compiler. CI always runs it.
