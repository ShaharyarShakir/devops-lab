# CLI

The Bash CLI in `modules/ansible/lab` is current. The Go CLI (Cobra + Bubble Tea, in `cli/`) has the commands marked (Go); every command is ported.

`./lab` builds `cli/bin/lab` when it is missing or older than the sources, with `go` or else `nix develop`.

## Existing commands (must keep working)

| Command | Does |
| --- | --- |
| `doctor` (Go) | Print OS and tool paths; require podman and podman-compose |
| `up` (Go) | Create the SSH key if missing; build and start managed hosts |
| `studio` (Go) | Start hosts and browser VS Code on 127.0.0.1:8443; generate `STUDIO_PASSWORD` |
| `status` (Go) | Compose service status |
| `down` (Go) | Remove lab containers and network; keep volumes and keys |
| `reset` (Go) | `down`, then delete the lab SSH key |
| `version` (Go) | First line of `VERSION` |
| `help`, `-h`, `--help` (Go) | Usage |
| `hosts` (Go) | List hosts from `.lab/config/hosts.yml` |
| `add-host NAME [--port PORT]` (Go) | Add a host in `linux`; regenerate inventories and `compose.yml`. Never takes a port of another host or lab service |
| `remove-host NAME` (Go) | Remove after typing `yes`; regenerate. Warns about the original hosts and running containers |
| `regenerate-inventory` (Go) | Regenerate inventories and `compose.yml` from `hosts.yml` and `templates/`; create `hosts.yml` from the default if missing |
| `inventory [ARGS...]` (Go) | Show the inventory graph; arguments go to `ansible-inventory` |
| `ping`, `facts` (Go) | Ping hosts; run `playbooks/01_facts.yml` |
| `play PLAYBOOK [ARGS...]` (Go) | Run a playbook |
| `shell HOST` (Go) | SSH to a host as `learner` |
| `ansible*` (Go) | Pass through to that tool in the `forge` container |
| `lint` (Go) | `ansible-lint` |
| `exec COMMAND` (Go) | Run a command in the `forge` container |

Behaviour to keep: extra arguments pass through; host names match `^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`, max 63 characters; free ports are taken from 2230-2299 first.

## Planned commands

| Area | Commands |
| --- | --- |
| Lifecycle | `up [project]`, `down`, `status`, `doctor`, `upgrade`, `uninstall`, `prune`, `selftest` |
| Learn | `watch`, `list`, `hint`, `verify`, `reset <ex>`, `new-exercise`, `pack add <git-url>`, `track <cert>` |
| Sandbox | `init <project> [--template]`, `validate`, `snapshot`, `restore` |
| AWS | `aws up --backend floci\|aws-emulator` |
| Other | `oncall`, `prefetch`, `ui`, `join`, `logs`, `bugreport` |

- `TODO(decision)`: `reset` means both "reset the Ansible lab" today and "reset an exercise" in the plan.
- `TODO(decision)`: where Ansible-specific commands live in Go (for example `lab ansible ...`) while old spellings keep working.

## Porting rules (Bash to Go)

1. Port one command per branch and PR.
2. Keep name, arguments, exit status and file effects. Output wording may improve.
3. Write tests for current behaviour first.
4. The Bash `./lab` becomes a thin shim: ported commands call Go, the rest stay in Bash.
5. Delete the Bash code for a command only after its Go version passes the [module test gate](../../modules/ansible/AGENTS.md).
6. Fix the known bugs listed there in the Go version, with a test for each. Never patch them in Bash.
7. Parse and write YAML with a library, never with text matching.
8. Do not hardcode tool paths.
9. Every error says what went wrong and how to fix it.
10. No telemetry.

## Toolchain

- Go version pinned by `flake.nix` and `flake.lock`; use `nix develop`.
- Module path `github.com/ShaharyarShakir/devops-lab/cli`. `TODO(decision)`: rename with the project.
- The Go CLI keeps calling `podman-compose`. `TODO(decision)`: minimum supported version.
