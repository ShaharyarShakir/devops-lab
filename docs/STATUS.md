# Status

Read at session start; update at the end. Last updated: 2026-12-26.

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
- Tool audit, every section.
- `aws` module (Floci 2.6.0 on 127.0.0.1:4566), OpenTofu exercises, CI gate.
- Container exercises 06-10.
- Hosts test checks exit codes; `down` keeps a network another checkout uses; Semaphore verified after the move.
- v0.1 complete.
- `lab-compute` spike: Firecracker boot, snapshot and restore in `modules/compute/`, CI gate.
- Floci cannot delegate to `lab-compute`; routing for Lambda MicroVMs accepted (decision 15).
- Lambda MicroVMs API in `lab-compute` (#54); a resume survives the vsock reset and keeps the console.
- Project name (`devops-lab`) and license (Apache 2.0) decided.
- OpenTofu is the default; Terraform is optional with `LAB_TF=terraform` (decision 17).
- `compute` module: `up|down|status|reset|doctor compute`; modules can run a host service and require others.
- Image updates and versions in the Lambda MicroVMs API.
- `forgejo` module: Forgejo 17.0.3 on 127.0.0.1:3001, CI gate. No runner or exercises yet.

## In progress

- None.

## Next

1. Lambda MicroVMs: outbound network. See [specs/compute-backend.md](specs/compute-backend.md).
2. CI/CD: Forgejo Runner and exercises. Then the Kubernetes (kind) module. See [decisions](decisions/README.md).

## Known problems

- Other known bugs: see [modules/ansible/AGENTS.md](../modules/ansible/AGENTS.md).
- `.claude/settings.json` rules are untested in a live session.

## Open questions

- How should Fargate calls reach `lab-compute`? See [specs/compute-backend.md](specs/compute-backend.md).
- Protect `main` on GitHub?
- Other `TODO(decision)` and `TODO(verify)` items: `grep -rn "TODO(" docs`.
