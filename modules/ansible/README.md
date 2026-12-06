# Ansible Lab

Linux-only disposable Ansible practice environment with four Ubuntu SSH hosts and an on-demand Ansible control container. Semaphore UI is the intended existing UI; this project does not build a custom web interface.

## Requirements

- Linux with Podman
- `podman-compose`
- OpenSSH client
- Go, or Nix with flakes (builds the CLI for `doctor` and host management)

On NixOS, use `nix shell nixpkgs#podman-compose` for a temporary development shell.

## Quick start

```bash
./lab doctor
./lab up
./lab ping
./lab facts
./lab play playbooks/00_ping.yml
./lab status
```

Hosts are available on the internal Compose network by names `atlas`, `beacon`, `ledger`, and `vaultbox`. Host-side SSH ports bind to loopback only: 2226–2229.

## Commands

```text
./lab up | status | ping | facts | inventory | down | reset
./lab play playbooks/00_ping.yml
./lab ansible all -m ansible.builtin.ping
./lab shell atlas
```

The first `up` creates a dedicated Ed25519 key in `.lab/ssh/`; the private key is ignored by Git. The `learner` account has passwordless sudo only for this disposable lab. Do not expose it to untrusted networks.

## Roadmap

- Semaphore UI integration using the existing product
- Optional systemd host mode via a Compose override
- Future KVM/QEMU + libvirt VM backend


## Host management (dynamic)

- `./lab hosts` – list hosts from the persistent configuration
- `./lab add-host NAME [--port PORT]` – add a host (port allocated if omitted)
- `./lab remove-host NAME` – remove a host (prompts for confirmation)
- `./lab regenerate-inventory` – regenerate lab/local/Semaphore inventories from config
- `./lab inventory` – show inventory graph

Host configuration is stored as the source of truth in `.lab/config/hosts.yml`. Inventories in `inventory/lab/`, `inventory/local/`, and `inventory/semaphore/` are generated from it and `templates/` atomically, together with `compose.yml`. Edit `templates/`, never the generated files. The original hosts (`atlas`, `beacon`, `ledger`, `vaultbox`) and their groups/ports are preserved.
