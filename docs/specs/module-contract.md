# Module contract

Status: draft. Nothing implements it yet. Field names are proposals until `TODO(decision)` items close.

Applies to every module: built-in, Ops Pack, user-made.

## Discovery

- Locations: `modules/` and `~/.lab/modules/`.
- A directory is a module when it holds `module.yaml`. `TODO(decision)`: manifest name.
- `TODO(decision)`: precedence when both locations have the same name.
- `TODO(decision)`: how shared building blocks (`modules/hosts/`) are marked so they are not listed as labs.

## Layout

```text
modules/<name>/
  module.yaml
  README.md      # what it teaches, exercises, break-and-fix scenarios
  AGENTS.md      # only if agents need module-specific rules
  ...            # compose files, images, scripts
```

## Manifest (proposal)

```yaml
apiVersion: TODO(decision)
name: ansible
description: Config management with real SSH hosts
tier: lite               # minimum tier, see tiers.md
requires: [hosts]        # other modules
versions:                # every third-party tool pinned
  semaphore: v2.19.12
```

`TODO(decision)`: how a module declares its commands and health checks.

## Required commands

| Command | Behaviour |
| --- | --- |
| `up` | Start. Return only when health checks pass or a timeout fails. |
| `down` | Stop. Keep data. |
| `status` | Report each service and its health. Change nothing. |
| `doctor` | Check prerequisites and tier. Change nothing. |
| `reset` | Return to a clean state. Confirm before destroying data. |

## Rules

- `up`, `down` and `reset` are idempotent.
- Pin image and tool versions. No `latest`.
- Publish ports on `127.0.0.1` only.
- Disable telemetry in third-party tools.
- Refuse to start below the declared tier, and say what is needed.
- Every error says what went wrong and how to fix it.
- Runtime state and secrets are never committed.
- Anything another module would repeat belongs in a shared module; reference it, do not copy it.
- Run under rootless Podman where possible; document any exception.

## Done when

- All required commands work twice in a row.
- Health checks wait for ready.
- README has exercises and break-and-fix scenarios.
- CI runs up, status, down. (CI does not exist yet.)

## Gaps in existing modules

- `ansible`: no manifest, health checks, tier or exercises; several unpinned versions; `reset` and `down` bugs (see [its rules](../../modules/ansible/AGENTS.md)).
- `hosts`: shared building block, no commands.
