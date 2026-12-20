## How we work

Start every task with the `work` skill (`/work` in Claude Code, `$work` in Codex). It picks the playbook to follow.

**Done** means `task verify` passes on the final change. Quote its output. Name any check that failed or did not run.
If `task` is not found, run `mise x -- task verify`.

`task verify:fast` runs only the quick checks, such as lint and tests. Use it while you work. The full `task verify` must
pass before you open a pull request, even when a stop check has already passed.

**Human checkpoints.** Stop and wait for a person at exactly three points: the spec, the slices, and the review before
merge. Between them, keep going: take the simplest choice that fits the spec and list it under "Judgement calls" in the
pull request.

### Judgement

- Fix the cause in the code that owns it, then check its other callers.
- When a check fails, change the code. Suppress a false positive on its own line, with the reason beside it.
- Ask before anything that cannot be undone: deleting data, rewriting shared history, releasing, messaging people.
- When a mistake happens a second time, use the `fix-ladder` skill so that a check catches the third.

### Rules and their checks

ply replaces the files it generates, including this one down to "Project notes". The project's own instructions and rules
go under "Project notes", with a table like this one.

| Rule | Enforced by |
|---|---|
| No secrets in git | gitleaks: pre-commit and `task core:secrets` |
| No known insecure patterns | Semgrep: `task core:sast` |
| Test coverage stays above the project's minimum | the stack's `coverage` task |
