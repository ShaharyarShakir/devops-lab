# modules/ansible/

Rules for agents working here. Project overview: [../../AGENTS.md](../../AGENTS.md).

## Preserve

- Hosts and loopback SSH ports: `atlas` 2226, `beacon` 2227, `ledger` 2228, `vaultbox` 2229.
- Every `./lab` command. The root `./lab` is a shim to `./lab` here.
- `.lab/config/hosts.yml` is the source of truth. `inventory/` and `compose.yml` are generated from it and [`templates/`](templates/README.md) by `./lab regenerate-inventory` (Go). Edit the template, then regenerate; a Go test fails if the committed output is stale.
- The host image comes from `../hosts`.

## Test gate

Needs `.env` here (see [README](../../README.md)). All must pass before and after a change:

    ./lab doctor && ./lab up && ./lab ping && ./lab play playbooks/00_ping.yml

## Known bugs: do not patch in Bash, fix in the Go port

- `up` and `ping` fail without `.env`.
- `tests/test_hosts_management.bats` is empty.
