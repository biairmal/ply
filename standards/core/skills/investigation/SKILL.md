---
name: investigation
description: Playbook for answering a question about the code or its history with evidence and no code changes. Usually reached through the work skill.
---

# Investigation

1. **Restate the question** so that its answer is checkable.
2. **Gather evidence.** Read the code paths involved, then the history (`git log -S`, `git blame`, the pull request) for
   why they are that way. Run the code where reading leaves doubt. Leave the working tree as you found it.
3. **Try to disprove your answer.** Look for the caller, config or version that would make it wrong.
4. **Answer.** Lead with the answer, then the evidence as `file:line` or commit links. Separate what you confirmed from
   what you infer, and say what you could not find out.

If the answer calls for a change, propose it as a new task.
