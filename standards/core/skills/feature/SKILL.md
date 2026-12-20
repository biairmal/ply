---
name: feature
description: Playbook for new or changed behaviour, from an approved spec through test-first slices to a reviewed pull request. Usually reached through the work skill.
---

# Feature

1. **Interview.** Read the code the feature touches first, so you only ask what it cannot answer. Then ask one question
   at a time, each with the answer you recommend. Cover who uses it, what they see when it works, what happens when it
   fails, and what is out of scope. Finish when no open question would change what gets built.
2. **Write the spec** in `docs/specs/<slug>.md`: the problem, the behaviour, what is out of scope, and numbered
   acceptance criteria that a test or a demo can settle.
3. **STOP: a person approves the spec.**
4. **Cut vertical slices** and add them to the spec. Each slice runs through every layer it needs, leaves the project
   working, and ends in something a person can run. List its demo and the acceptance criteria it meets. Every
   criterion belongs to a slice. Put the riskiest slice first.
5. **STOP: a person approves the slices.**
6. **Build each slice test-first.** Write one failing test for the next behaviour, see it fail for the expected reason,
   write the least code that passes, then tidy up. Run `task verify` at the end of each slice.
7. **Verify.** `task verify` passes on the whole change.
8. **Prove it end to end.** If the project has `task verify:e2e`, run it and keep the evidence.
9. **Review your own diff** from a fresh context, such as a subagent, where you can. Check it against each acceptance
   criterion and each rule in `AGENTS.md`. Fix what you find and run `task verify` again.
10. **Open the pull request.** Map every acceptance criterion to the test or evidence that proves it. Include the
    `task verify` output, the demo and your judgement calls.
11. **STOP: a person reviews and merges.**
