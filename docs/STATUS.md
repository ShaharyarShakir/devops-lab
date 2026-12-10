# Status

Read at session start; update at the end. Last updated: 2026-12-10.

## Done

- Ansible lab moved to `modules/ansible/`; host image extracted to `modules/hosts/`. Test gate passed before and after.
- `AGENTS.md`, plan, draft specs, tool audit table.
- Nested agent rules, decision records, glossary, this file.
- Claude skills, `.claude/settings.json`, `CONTRIBUTING.md`.
- Go CLI skeleton and Nix dev shell.
- `doctor` ported to Go; test gate passed.
- Worktrees now use Worktrunk (`wt switch -c`); sibling path `../<repo>.<branch>`.
- `regenerate-inventory` ported to Go, with templates in `modules/ansible/templates/`; test gate passed.
- `remove-host` ported to Go; fixes the `hosts.yml` corruption.
- `add-host` ported to Go; no longer picks ports of lab services (2225, 3000, 8443).
- `hosts` ported to Go; `up`, `studio` and `shell` read it.
- `inventory` ported to Go; passes arguments and exit status on. `scripts/lab_hosts.sh` deleted.
- Shared compose and SSH key helpers in `internal/compose`.
- `version` ported to Go.
- `status` ported to Go.
- `down`, `reset` ported to Go; they now match this folder's containers.
- `ping`, `facts`, `play` ported to Go.
- `ansible*`, `lint`, `exec` ported to Go.
- `shell` ported to Go.
- `up`, `studio` ported to Go.
- `help` ported to Go; every command is now Go.
- Bash CLI removed; `./lab` only builds and runs the Go CLI.
- CI: Go test gate and Ansible module gate on pull requests and `main`.
- `studio` fixed: it failed with "Exec format error", then crash-looped on `HOME=/root`.
- `doctor` detects the hardware tier.
- Learn mode: `watch`, `list`, `verify`, `hint`, `reset <exercise>`; 10 Ansible exercises, proven in CI.

- Tool audit: containers tools.
- Containers module: local registry, `up|down|status|reset|doctor containers`, 5 exercises, CI gate.

## In progress

Open PRs, merge in any order unless noted:
- Tool audit, every section: #36, #42-#47.
- `aws` module (Floci 2.6.0 on 127.0.0.1:4566): #40. OpenTofu exercises: #41, merge after #40.
- Container exercises 06-10: #48.
- Fixes: hosts test checks exit codes (#37), `down` keeps a network another checkout uses (#38), Semaphore verified after the move (#39).

## Next

1. v0.1 is done once #40 and #41 merge.
2. Decide: Gitea or Forgejo (#43), k3d or kind (#46), Vagrant/Packer replacements (#45). Then CI/CD and Kubernetes modules.

## Known problems

- Other known bugs: see [modules/ansible/AGENTS.md](../modules/ansible/AGENTS.md).
- `.claude/settings.json` rules are untested in a live session.
- Semaphore was not run after the move (fixed by #39).
- (Fixed by #38) `down` and `reset` stop at the shared `ansible-lab` network while another checkout has containers, even stopped ones.
- `tests/test_hosts_management.sh` passes, but does not check exit codes (fixed by #37).

## Open questions

- Project name and license (leaning Apache 2.0).
- Can Floci or AWS Emulator delegate ECS and Lambda calls to `lab-compute`? The compute design depends on it.
- Gitea or Forgejo (see #43). Terraform or OpenTofu as default (see #44). Vagrant and Packer or alternatives.
- Protect `main` on GitHub?
- Other `TODO(decision)` and `TODO(verify)` items: `grep -rn "TODO(" docs`.
