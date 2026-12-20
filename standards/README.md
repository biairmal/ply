# Standards

The standards that ply composes into projects. They are embedded in the ply binary, so a ply release is also a standards
version.

## Layers

| Folder | Applies to |
|---|---|
| `core/` | every project |
| `stacks/<name>/` | projects that use that stack |

ply merges core first, then stacks, then the project's own settings. The last one wins, except for locked checks.

Each layer has:

- `manifest.yaml`: the files ply writes, the tasks that `task verify` and the quicker `task verify:fast` run, the tools to pin, and the minimum coverage.
  `Layer` in [internal/standards](../internal/standards/standards.go) documents every key.
- `agents.md`: the layer's section of `AGENTS.md`. It holds judgement calls only. A rule that a tool enforces is one row
  in its table.
- `skills/<name>/SKILL.md`: [Agent Skills](https://agentskills.io). ply finds them by folder.
- `skills/work/playbooks/`, in core only: the steps for each kind of task. They are files that the `work` skill opens, so
  every task starts there and only one description loads.
- `files/`: what the manifest's `files` refer to. A name ending in `.tmpl` is a Go template. Mark a file `locked` when it runs
  a locked check, so that no project can replace it.

A layer's Taskfile is complete on its own. A project includes it under the layer's name, so the tasks are `core:sast`,
`go:lint` and so on, and two stacks can both have a `lint`. The Go stack needs `COVERAGE_MIN` set by the project's
Taskfile.

## Semgrep

mise installs Semgrep through uv, with the same pinned version on Windows, macOS, Linux and CI. The rules
come from the [Semgrep](https://github.com/semgrep/semgrep-rules) and
[Trail of Bits](https://github.com/trailofbits/semgrep-rules) repositories, at the commits in `core/files/Taskfile.yml`.
`task core:sast` fetches them once, and then works offline. ply cannot ship the rules itself, because their license forbids
distributing them. Only findings with severity `ERROR` fail.

## Credits

The router with playbooks, the fix ladder, the prose pruning and the end-to-end proof skill adapt ideas from
[pstack](https://github.com/cursor/plugins/tree/main/pstack) by Lauren Tan (MIT). The text here is our own.
