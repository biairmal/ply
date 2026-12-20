---
name: learn
description: Playbook for a retro after a task lands. Turns what went wrong or slowly into proposed changes to checks, skills or rules. Usually reached through the work skill.
---

# Learn

1. **Collect what happened.** Go through the pull request, its review comments, failed checks and the corrections a
   person made. List each moment that cost a redo.
2. **Keep what will happen again.** Drop one-off causes.
3. **Pick the remedy for each.** A mistake that has now happened twice goes through the `fix-ladder` skill. A step that
   was missing or unclear is an edit to a skill. A line that nobody needed is a deletion.
4. **Pick where it belongs.** Something true only of this project goes in `.ply/local/`. Something true of every project
   is a change to `standards/` in the ply repository, and reaches projects with its next version.
5. **Propose the edits** as a pull request through the `small-change` playbook. Beside each edit, name the moment that
   caused it. A person accepts or rejects them in the review.
