# exercises/

Learn-mode exercises. Project overview: [../AGENTS.md](../AGENTS.md).

Read [../docs/specs/exercise-format.md](../docs/specs/exercise-format.md) first.

- Path: `exercises/<module>/<nn_name>/`.
- Check outcomes, never exact text.
- The learner edits a copy in `workspace/`, never these files.
- Prove it: `bash exercises/test.sh <module>`, in a fresh worktree.
- The check fails before the fix and passes after it.
- Each exercise sets up and tears down its own environment, using existing modules.
- `terraform` exercises source `exercises/terraform/env.sh` and run `"$tf"`, never `tofu` or `terraform`.
- Put the solution in `solutions/<module>/<nn_name>/`.
