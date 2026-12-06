# DevOps Lab

Local-first, Linux-only lab for learning DevOps with real tools. Name and license are not decided yet.

## Modules

| Module | What it is |
| --- | --- |
| [modules/ansible](modules/ansible/README.md) | Ansible lab: SSH hosts, control container, Semaphore |
| [modules/hosts](modules/hosts/README.md) | Reusable Ubuntu SSH host image |

## Quick start

Run `./lab` from the repo root. It forwards to the Ansible module, so paths such as `playbooks/00_ping.yml` are relative to `modules/ansible/`.

`./lab doctor` runs the Go CLI, which is built on first use and needs Go or Nix (with flakes).

Compose needs `modules/ansible/.env` (not tracked) with `SEMAPHORE_ADMIN_PASSWORD`, `SEMAPHORE_ACCESS_KEY_ENCRYPTION` and `STUDIO_PASSWORD`.

```bash
./lab doctor
./lab up
./lab ping
./lab play playbooks/00_ping.yml
```
