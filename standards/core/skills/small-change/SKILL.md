---
name: small-change
description: Playbook for a typo, copy, config value or version bump that needs no spec. Usually reached through the work skill.
---

# Small change

1. **Make the change,** and update every other place that states the same thing.
2. **Verify.** `task verify` passes. For a config value or a version bump, also run the thing it affects.
3. **Open the pull request** with what changed, why, and the `task verify` output.
4. **STOP: a person reviews and merges.**

If the change needs a new test or a design choice, go back to the `work` skill and pick again.
