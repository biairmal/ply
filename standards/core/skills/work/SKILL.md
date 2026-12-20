---
name: work
description: Start any task in this repository. Picks the playbook (feature, bugfix, refactor, small-change, investigation or learn) and turns it into a todo list.
---

# Work

1. **Pick the playbook.** If the request starts with a playbook's name (`/work bugfix login crashes on empty email`),
   use that one. Otherwise take the first row that fits:

   | The request | Playbook |
   |---|---|
   | asks a question, with no change wanted | [investigation](playbooks/investigation.md) |
   | looks back on finished work to improve how we work | [learn](playbooks/learn.md) |
   | is a typo, copy, config value or version bump | [small-change](playbooks/small-change.md) |
   | reports behaviour that is wrong today | [bugfix](playbooks/bugfix.md) |
   | adds or changes behaviour | [feature](playbooks/feature.md) |
   | changes structure and keeps behaviour | [refactor](playbooks/refactor.md) |

2. **Say which one you picked and why, in one line.** If two fit, take the likelier one and name the other, so the
   person can redirect you.
3. **Read that playbook file and copy its steps into your todo list,** one item per step, including the steps that wait
   for a person.
4. **Work through the list.** If the task turns out to be another kind, say so, switch playbook and rebuild the list.
   A small change that needs a new test or a design choice is a feature or a bug fix.
