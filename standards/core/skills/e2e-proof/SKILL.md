---
name: e2e-proof
description: Build or extend a project's end-to-end check, which drives the real app like a user and runs as task verify:e2e. Use when the project has no verify:e2e task, or a feature it does not cover.
---

# End-to-end proof

Create a skill for this project, `.ply/local/skills/verify-<app>/`, and a script that it and `task verify:e2e` both run.

1. **Learn how a user reaches the app:** a browser, HTTP, a terminal or a phone. Start it by hand once and note what it
   needs.
2. **Write the script** with these parts:
   - **Doctor:** checks tools, ports and config first, and names the fix for whatever is missing.
   - **Launch:** starts the app on a free port with its own temporary data, and waits until it answers.
   - **Drive:** does what a user does, through the same interface, and checks what a user would see.
   - **Evidence:** saves screenshots, responses or output to `.ply/tmp/e2e/`.
   - **Clean up:** stops only the processes and deletes only the data that this run created, also after a failure.
3. **Map the features.** Add one file per feature in `features/`, with the steps a user takes, what proves it works, and
   how the script covers it. List the features that have no check yet.
4. **Write `SKILL.md`:** when to use it, the command, how to add a feature, and where the evidence goes.
5. **Add a `verify:e2e` task** in `.ply/local/Taskfile.yml`. ply replaces the main Taskfile, and includes this one in it.
6. **Prove it.** Run it and see it pass. Break a feature on purpose, see it fail at the right step, and restore it. Then
   check that no process or temporary data is left.
