---
name: prune-prose
description: Shorten agent instructions by deleting lines that tools already enforce. Use when AGENTS.md or a skill has grown long, or after adding a new check.
---

# Prune prose

Work on "Project notes" in `AGENTS.md`, which is the project's own part. Edit generated sections and skills at their
source, `standards/` in the ply repository.

1. **Give every line one verdict:**
   - **Delete** if a tool enforces it. Prove it: break the rule and see the check fail.
   - **Delete** if the code or config already shows it, or an agent does it without being told.
   - **Convert** if a tool could enforce it. Use the `fix-ladder` skill, then delete the line.
   - **Keep** if it needs judgement. Shorten it to the decision and its reason.
2. **Show the result** as a table of line, verdict and evidence, with the line count before and after.
3. **Apply it** with the `small-change` playbook of the `work` skill.

You are finished when every remaining line would change what an agent does.
