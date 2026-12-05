# Status

Read at session start; update at the end. Last updated: 2026-12-05.

## Done

- Ansible lab moved to `modules/ansible/`; host image extracted to `modules/hosts/`. Test gate passed before and after.
- `AGENTS.md`, plan, draft specs, tool audit table.
- Nested agent rules, decision records, glossary, this file.

## In progress

- Nothing.

## Next

1. `chore/claude-skills-and-settings`: skills `new-module`, `new-exercise`, `port-bash-command`; `.claude/settings.json`; `CONTRIBUTING.md`.
2. Tool audit research (separate pass).
3. v0.1: Go CLI, `lab watch` + 10 exercises, containers and Terraform/Floci modules, Nix flake, CI.

## Known problems

- Bash CLI bugs: see [modules/ansible/AGENTS.md](../modules/ansible/AGENTS.md). Fix in the Go port only.
- No CI.
- `tests/test_hosts_management.sh`, `studio` and Semaphore were not run after the move.

## Open questions

- Project name and license (leaning Apache 2.0).
- `reset`: the Ansible lab today, an exercise in the plan.
- Can Floci or AWS Emulator delegate ECS and Lambda calls to `lab-compute`? The compute design depends on it.
- Gitea or Forgejo. Vagrant and Packer or alternatives.
- Protect `main` on GitHub?
- Other `TODO(decision)` and `TODO(verify)` items: `grep -rn "TODO(" docs`.
