# cli/

The lab CLI in Go (Cobra; Bubble Tea later). Project overview: [../AGENTS.md](../AGENTS.md).

Read [../docs/specs/cli.md](../docs/specs/cli.md) first: command list and rules.

Test gate, from the repo root:

    nix develop -c sh -c 'cd cli && test -z "$(gofmt -l .)" && go vet ./... && go test ./...'

- Entry point `cmd/lab/`; commands in `internal/commands/`, registered in `New()`.
- Return errors; only `main` prints them and exits. A tool's `*exec.ExitError` passes its exit status on, unprinted.
- Logic goes in `internal/<name>/` with the machine passed in, so tests need no real tools.
- `./lab` at the repository root builds the CLI and runs it in `modules/ansible/`; `modules/ansible/lab` calls it.
- One command per branch. Keep each name, arguments, exit status and file effects.
- Fix [known bugs](../modules/ansible/AGENTS.md) with a test each.
- Host configuration: `internal/labhosts`. Generated files: `internal/generate`. Host commands: `internal/hostcmd`. Atomic writes: `internal/atomicfile`. Test module copies: `internal/labtest`. Modules with a `module.yaml`, as containers or as a host service: `internal/module`. Firecracker microVMs: `internal/microvm`. The Lambda MicroVMs API: `internal/lambdamicrovm`. The process inside a microVM and its protocol: `cmd/lab-guest`, `internal/guest`. Running podman-compose, the SSH key and the forge container: `internal/compose` (`composeEnv` in commands). Reuse them; do not parse `hosts.yml` again.
- Shared logic goes in packages used by every command; do not duplicate it per module.
- Every error says what went wrong and how to fix it. No telemetry.
