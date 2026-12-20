---
name: refactor
description: Playbook for changing structure while behaviour stays the same, held in place by tests that pass before and after. Usually reached through the work skill.
---

# Refactor

1. **Say what gets better,** in one sentence: what is hard today, and what will be easy afterwards.
2. **Confirm the tests cover the behaviour** you are about to move. Break the code on purpose and see a test fail. Where
   none does, add a test for what the code does today and commit it first.
3. **Change the structure in small steps,** running the tests after each one. Those tests stay as they are: a test that
   needs a new expected result means behaviour changed, so stop and switch to `feature` or `bugfix`.
4. **Delete what the new structure replaces,** including old callers and compatibility code.
5. **Verify.** `task verify` passes.
6. **Open the pull request** with the sentence from step 1, the tests that hold the behaviour, and the `task verify`
   output.
7. **STOP: a person reviews and merges.**
