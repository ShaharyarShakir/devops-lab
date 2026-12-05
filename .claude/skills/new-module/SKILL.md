---
name: new-module
description: Create a new lab module or shared building block under modules/. Use when adding a lab, tool stack or reusable component.
---

# New module

Read first: `docs/specs/module-contract.md`, `modules/AGENTS.md`, `docs/specs/tiers.md`.

1. Check `modules/` for something reusable. Extend or reference it instead of copying.
2. Check each tool in `docs/TOOL-AUDIT.md`. Add missing ones as `unverified`; tell the user.
3. Work on `feat/<module>-module` in its own worktree (see `AGENTS.md`).
4. Create `modules/<name>/` following the spec. Pin versions, bind ports to `127.0.0.1`, disable telemetry.
5. Leave unsettled manifest details as `TODO(decision)`. Do not invent them.
6. Test: `up`, `status`, `up` again, `down`, `reset`.
7. Write the module README with exercises and break-and-fix scenarios.
8. Update `docs/STATUS.md`, open a PR, stop.
