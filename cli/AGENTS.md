# cli/

The Go CLI (Cobra + Bubble Tea) goes here. No code yet. Project overview: [../AGENTS.md](../AGENTS.md).

Read [../docs/specs/cli.md](../docs/specs/cli.md) first: command list and porting rules.

- Port one command per branch. Keep name, arguments, exit status and file effects.
- Test current Bash behaviour before porting it.
- Fix the [known Bash bugs](../modules/ansible/AGENTS.md) here, each with a test.
- Shared logic goes in packages used by every command; do not duplicate it per module.
- Every error says what went wrong and how to fix it. No telemetry.
