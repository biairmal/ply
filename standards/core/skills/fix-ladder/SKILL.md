---
name: fix-ladder
description: Make a repeated mistake impossible or caught by a check. Use when the same mistake has happened twice, or when someone asks for a new rule.
---

# Fix ladder

1. **Name the mistake** and find at least two real cases of it, as commits or review comments. With only one, fix it and
   stop.
2. **Take the highest rung that works:**
   1. **Architecture:** the code has no place to make the mistake. One module owns the operation.
   2. **Types:** the mistake does not compile.
   3. **Lint:** a rule finds it, and its message names the fix. Use the stack's linter, or a Semgrep rule with severity
      `ERROR` in `.ply/local/semgrep/`.
   4. **Test:** a test fails when it happens.
   5. **Written rule:** a row in a `Rule | Enforced by` table under "Project notes" in `AGENTS.md`, with `written rule only`
      as its enforcer, for judgement that no tool can make. `ply audit` lists these.

   For each rung you skip, say why in one line.
3. **Prove it.** Run the new check against the code from a past case and see it fail, then against today's code and see
   it pass. Keep both outputs for the pull request.
4. **Update the table.** Under "Project notes" in `AGENTS.md`, add the rule and its check to a
   "Rule | Enforced by" table, and delete any prose that the check replaces.
5. **Offer it upstream.** If every project would want this check, propose it for `standards/` in the ply repository.
