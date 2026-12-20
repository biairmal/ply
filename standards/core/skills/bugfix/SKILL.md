---
name: bugfix
description: Playbook for behaviour that is wrong today, from a reproduction and a failing test to the root cause and its fix. Usually reached through the work skill.
---

# Bug fix

1. **Reproduce it.** Run the steps from the report and record the wrong result. If you cannot reproduce it, report what
   you tried and what you need, and stop there.
2. **Write a failing test** that shows the same symptom, as close to the user's entry point as is practical. See it fail
   for the reported reason.
3. **Find the root cause.** Follow the wrong value back to where it is first wrong. You have the cause when you can
   explain every part of the symptom and predict another input that breaks.
4. **Fix it there.** Check the other callers of that code for the same fault.
5. **Verify.** The new test passes, then `task verify` passes.
6. **Prove it end to end.** If the project has `task verify:e2e`, run it and keep the evidence.
7. **Open the pull request** with the symptom, the root cause, the fix and the `task verify` output.
8. **STOP: a person reviews and merges.**

If this kind of bug has happened before, use the `fix-ladder` skill once the fix is up.
