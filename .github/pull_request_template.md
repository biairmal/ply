<!--
Title (becomes the squash commit on main): <type>(<scope>)?: <what it does, lower case> (<slice>)
  e.g. feat(init): write the Go stack into an empty folder (S3)
Branch: <type>/<slice>-<slug>, e.g. feat/S3-init
Keep sections in this order. Delete a section only when it has nothing to say; never write "N/A".
Write facts in present tense with exact names. Delete these comments.
-->

## <Slice> <Name>

<One or two sentences: what changes for someone using ply.>

<!-- Only in a stack: **Stacked on** #<n>: review and merge that first, then retarget this PR to `main`. -->
**Risk:** low | medium | high, because <one line>
**Start reviewing at:** `<file>`, because <why that file first>

### Why

**Kind:** requirement | bug fix | security / dependency | refactor / tech debt | tooling / docs

<The slice, symptom and root cause, advisory, or problem this answers.>

### What changed

- **<Behaviour>.** The mechanism, with exact command, flag and file names.

### Effect on projects using ply

<!-- Only when standards/, .ply.yml, .ply.lock or generated files changed. -->
- What `ply sync` changes in a project, and whether a passing project can start failing.

### Verification

<!--
Quote what each command printed on the last run of the pushed head, never "tests pass".
Keep a failed or skipped check in the table with its result. Add rows for anything else you ran.
-->

| Check | Command / tool | Result |
|---|---|---|
| Lint, tests, vulnerabilities | `task verify` | `0 issues.`, tests `ok`, `No vulnerabilities found.`, exit 0 |
| CI on the pushed head | `gh pr checks` | <each check and its state> |

**Not verified:** <what was not run and why, or "nothing">

### Demo

<The slice's demo: the command to run and what it prints.>

### Judgement calls

<!-- Every choice the slice did not settle, so a reviewer can overrule it cheaply. -->
-

### Not covered / follow-ups

-
