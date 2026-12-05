---
name: port-bash-command
description: Port one command of the Bash ./lab CLI to the Go CLI in cli/. Use for any Bash-to-Go porting work.
---

# Port a Bash command

Read first: `docs/specs/cli.md` (porting rules), `cli/AGENTS.md`, `modules/ansible/AGENTS.md` (known bugs, test gate).

1. Port exactly one command. Branch `feat/cli-<command>` in its own worktree.
2. Read its Bash code in `modules/ansible/lab` and `modules/ansible/scripts/lab_hosts.sh`.
3. Record current behaviour (arguments, exit status, file changes) as tests. Run destructive cases on a temporary copy.
4. Implement in Go. Parse YAML with a library.
5. Fix any known bug in that command, with a test. Do not patch the Bash version.
6. Make `./lab` call Go for this command only.
7. Run the module test gate.
8. Remove the replaced Bash code after the gate passes.
9. Update `docs/specs/cli.md` and `docs/STATUS.md`, open a PR, stop.

If no Go module exists in `cli/` yet, setting it up is a separate PR: ask for the open decisions in `docs/specs/cli.md`.
