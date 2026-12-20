# Contributing

How a change gets from an idea to `main`. It applies to everyone, human or AI agent.

## Before you start

1. Run `mise install`, then `lefthook install` to turn on the git hooks.
2. Agree on the slice before building it. A slice is one reviewable piece of work that ends in something you can run.
   Planned slices have an ID: `S1`, `S2` and so on.

## Git conventions

The commit-msg hook checks commit subjects, and `.github/workflows/pr-conventions.yml` checks every PR. Squash-merge PRs
and use the PR title as the commit on `main`.

- **Branch:** `<type>/<slice>-<slug>`. Leave out `<slice>` for unplanned work. Examples: `feat/S3-init`,
  `fix/windows-paths`.
- **Commit and PR title:** [Conventional Commits](https://www.conventionalcommits.org/),
  `<type>(<scope>)?: <what it does, lower case>`, plus ` (<slice>)` on the PR title of a planned slice. Types:
  `feat fix refactor perf test docs build ci chore revert`. The commit body says why, not how. Claude's
  `Co-Authored-By` and `Claude-Session` trailers are fine.
- **Scope:** optional. Use `standards` for anything under `standards/`, the command name for one command (`init`,
  `sync`), and `deps` for dependency bumps.
- **Type for standards:** these files ship inside the binary, so a changed rule is `feat(standards)` or
  `fix(standards)`, not `docs`.
- **Breaking change:** add `!` and a `BREAKING CHANGE:` footer. This covers commands, flags, `.ply.yml`, `.ply.lock`,
  and any standards change that makes a passing project fail its gates after `ply sync`.
- **PR body:** fill in [.github/pull_request_template.md](.github/pull_request_template.md). `### Why`,
  `### What changed` and `### Verification` are required. Verification quotes each command's real output from the final
  pushed head, keeps failed or skipped checks in the table, and lists what was not verified.

## Definition of Done

- [ ] `task verify` passes, and CI is green.
- [ ] New behaviour has tests.
- [ ] New exported symbols have doc comments.
- [ ] The README matches the change when it touches install, commands or config.
- [ ] `goreleaser check` passes when the change touches the release config.

## Releases

Pushing a `v*` tag on `main` runs GoReleaser and publishes the binaries. A release is also a standards version, because
the standards are embedded in the binary. Versions follow [SemVer](https://semver.org/); before `v1.0.0`, a breaking
change bumps the minor version.
