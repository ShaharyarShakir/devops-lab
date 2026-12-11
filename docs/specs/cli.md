# CLI

The CLI is written in Go (Cobra; Bubble Tea later), in `cli/`. `./lab` builds `cli/bin/lab` when it is missing or older than the sources, with `go` or else `nix develop`, and runs it in `modules/ansible/`.

## Existing commands (must keep working)

| Command | Does |
| --- | --- |
| `doctor` | Print OS, tool paths, hardware and [tier](tiers.md); require podman and podman-compose |
| `up` | Create the SSH key if missing; build and start managed hosts |
| `studio` | Start hosts and browser VS Code on 127.0.0.1:8443; generate `STUDIO_PASSWORD` |
| `status` | Compose service status |
| `down` | Remove lab containers and network; keep volumes and keys. Keeps the shared network, exit 0, while containers of another checkout use it |
| `reset` | `down`, then delete the lab SSH key |
| `version` | First line of `VERSION` |
| `help`, `-h`, `--help` | Usage |
| `hosts` | List hosts from `.lab/config/hosts.yml` |
| `add-host NAME [--port PORT]` | Add a host in `linux`; regenerate inventories and `compose.yml`. Never takes a port of another host or lab service |
| `remove-host NAME` | Remove after typing `yes`; regenerate. Warns about the original hosts and running containers |
| `regenerate-inventory` | Regenerate inventories and `compose.yml` from `hosts.yml` and `templates/`; create `hosts.yml` from the default if missing |
| `inventory [ARGS...]` | Show the inventory graph; arguments go to `ansible-inventory` |
| `ping`, `facts` | Ping hosts; run `playbooks/01_facts.yml` |
| `play PLAYBOOK [ARGS...]` | Run a playbook |
| `shell HOST` | SSH to a host as `learner` |
| `ansible*` | Pass through to that tool in the `forge` container |
| `lint` | `ansible-lint` |
| `exec COMMAND` | Run a command in the `forge` container |

Behaviour to keep: extra arguments pass through; host names match `^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`, max 63 characters; free ports are taken from 2230-2299 first.

## Planned commands

| Area | Commands |
| --- | --- |
| Lifecycle | `up [project]`, `down`, `status`, `doctor`, `upgrade`, `uninstall`, `prune`, `selftest` |
| Learn | `watch`, `list`, `hint`, `verify`, `reset <ex>`, `new-exercise`, `pack add <git-url>`, `track <cert>` |
| Sandbox | `init <project> [--template]`, `validate`, `snapshot`, `restore` |
| AWS | `aws up --backend floci\|aws-emulator` |
| Other | `oncall`, `prefetch`, `ui`, `join`, `logs`, `bugreport` |

- `up`, `down`, `status`, `reset` and `doctor` take a module name (`up containers`). Without one, or with `ansible`, they act on the Ansible lab. An unknown name is an error. `reset <module>` asks for `yes`.
- `reset` without an exercise resets the Ansible lab; an argument with a `/` names an exercise to reset.
- `TODO(decision)`: where Ansible-specific commands live in Go (for example `lab ansible ...`) while old spellings keep working.

## Command rules

- Keep each existing name, arguments, exit status and file effects.
- Parse and write YAML with a library, never with text matching.
- Do not hardcode tool paths.
- Every error says what went wrong and how to fix it.
- No telemetry.

## Toolchain

- Go version pinned by `flake.nix` and `flake.lock`; use `nix develop`.
- Module path `github.com/ShaharyarShakir/devops-lab/cli`. `TODO(decision)`: rename with the project.
- The Go CLI keeps calling `podman-compose`. `TODO(decision)`: minimum supported version.
