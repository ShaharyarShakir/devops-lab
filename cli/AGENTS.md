# cli/

The Go CLI (Cobra; Bubble Tea later). Ported: `doctor`, `regenerate-inventory`, `remove-host`, `add-host`, `hosts`, `inventory`, `version`, `status`, `down`, `reset`, `ping`, `facts`, `play`, `ansible*`, `lint`, `exec`, `shell`, `up`, `studio`, `help`. Project overview: [../AGENTS.md](../AGENTS.md).

Read [../docs/specs/cli.md](../docs/specs/cli.md) first: command list and porting rules.

Test gate, from the repo root:

    nix develop -c sh -c 'cd cli && test -z "$(gofmt -l .)" && go vet ./... && go test ./...'

- Entry point `cmd/lab/`; commands in `internal/commands/`, registered in `New()`.
- Return errors; only `main` prints them and exits. A tool's `*exec.ExitError` passes its exit status on, unprinted.
- Logic goes in `internal/<name>/` with the machine passed in, so tests need no real tools.
- Bash calls a ported command through `run_go` in `modules/ansible/lab`.
- Port one command per branch. Keep name, arguments, exit status and file effects.
- Test current Bash behaviour before porting it.
- Fix the [known Bash bugs](../modules/ansible/AGENTS.md) here, each with a test.
- Host configuration: `internal/labhosts`. Generated files: `internal/generate`. Host commands: `internal/hostcmd`. Atomic writes: `internal/atomicfile`. Test module copies: `internal/labtest`. Running podman-compose, the SSH key and the forge container: `internal/compose` (`composeEnv` in commands). Reuse them; do not parse `hosts.yml` again.
- Shared logic goes in packages used by every command; do not duplicate it per module.
- Every error says what went wrong and how to fix it. No telemetry.
