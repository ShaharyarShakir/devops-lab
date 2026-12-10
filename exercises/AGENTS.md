# exercises/

Learn-mode exercises. Project overview: [../AGENTS.md](../AGENTS.md).

Read [../docs/specs/exercise-format.md](../docs/specs/exercise-format.md) first.

- Path: `exercises/<module>/<nn_name>/`.
- Check outcomes, never exact text.
- The learner edits a copy in `workspace/`, never these files.
- Prove it: `modules/ansible/tests/test_exercises.sh`, in a fresh worktree.
- The check fails before the fix and passes after it.
- Each exercise sets up and tears down its own environment, using existing modules.
- Put the solution in `solutions/<module>/<nn_name>/`.
