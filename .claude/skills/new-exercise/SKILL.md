---
name: new-exercise
description: Create a Learn-mode exercise under exercises/. Use when adding a fix-config, fix-live or build-to-spec exercise.
---

# New exercise

Read first: `docs/specs/exercise-format.md`, `exercises/AGENTS.md`.

1. Confirm the module it needs exists. If not, stop and ask.
2. Work on `feat/exercise-<module>-<name>` in its own worktree (see `AGENTS.md`).
3. Create `exercises/<module>/<nn_name>/` with broken files, `exercise.yaml` and a check.
4. Check outcomes, never exact text. Errors say how to fix.
5. Prove it: the check fails as shipped, passes with your solution, and setup and teardown work twice.
6. Keep the solution off `main`. `TODO(decision)`: the solutions branch; ask before creating it.
7. Update `docs/STATUS.md`, open a PR, stop.

No exercise runner exists yet. If the check format is still undecided, ask before writing one.
