# Status

Read at session start; update at the end. Last updated: 2026-12-05.

## Done

- Ansible lab moved to `modules/ansible/`; host image extracted to `modules/hosts/`. Test gate passed before and after.
- `AGENTS.md`, plan, draft specs, tool audit table.
- Nested agent rules, decision records, glossary, this file.
- Claude skills, `.claude/settings.json`, `CONTRIBUTING.md`.
- Go CLI skeleton and Nix dev shell.
- `doctor` ported to Go; test gate passed.
- Worktrees now use Worktrunk (`wt switch -c`); sibling path `../<repo>.<branch>`.

## In progress

- Nothing.

## Next

1. Tier detection in `doctor` (needs the decisions in `docs/specs/tiers.md`), or port the next command.
2. Tool audit research (separate pass).
3. v0.1: rest of the Go CLI, `lab watch` + 10 exercises, containers and Terraform/Floci modules, CI.

## Known problems

- Bash CLI bugs: see [modules/ansible/AGENTS.md](../modules/ansible/AGENTS.md). Fix in the Go port only.
- No CI.
- `.claude/settings.json` rules are untested in a live session.
- `tests/test_hosts_management.sh`, `studio` and Semaphore were not run after the move.

## Open questions

- Project name and license (leaning Apache 2.0).
- `reset`: the Ansible lab today, an exercise in the plan.
- Can Floci or AWS Emulator delegate ECS and Lambda calls to `lab-compute`? The compute design depends on it.
- Gitea or Forgejo. Vagrant and Packer or alternatives.
- Protect `main` on GitHub?
- Other `TODO(decision)` and `TODO(verify)` items: `grep -rn "TODO(" docs`.
