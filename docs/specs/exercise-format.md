# Exercise format

Status: draft. No exercises or runner exist yet.

## Layout

```text
exercises/<module>/<nn_name>/
  exercise.yaml
  ...            # broken files the learner edits
  check          # TODO(decision): script, declarative YAML, or Go
```

## exercise.yaml (proposal)

```yaml
apiVersion: TODO(decision)
title: Fix the failing ping
difficulty: easy          # TODO(decision): scale
type: fix-config          # fix-config | fix-live | build
requires: [ansible]       # modules
hints:                    # progressive, revealed one at a time
  - Look at the inventory.
  - Compare the port with the one in the host config.
docs: https://docs.ansible.com/
tracks: []                # cert-track tags
```

## Types

| Type | Learner does |
| --- | --- |
| `fix-config` | Repairs broken files |
| `fix-live` | Repairs a running system after fault injection |
| `build` | Builds to a written spec |

## Rules

- A check verifies outcomes (clean `terraform plan`, `kubectl wait`, HTTP 200), never exact text.
- Each exercise sets up and tears down its own environment.
- Setup and teardown are idempotent.
- The check must fail before the fix and pass after it.
- Checks give an error that says what went wrong and how to fix it.
- `TODO(decision)`: how setup, teardown and fault injection are declared.

## Progress

Stored in `.lab/progress`, never committed. It survives `lab upgrade` and tier changes. `TODO(decision)`: file format (needs `apiVersion`) and its location now that module state lives under `modules/<name>/.lab/`.

## Solutions

Kept on a separate branch. CI applies each solution and confirms its check passes. `TODO(decision)`: branch name and how it stays in sync with `main`.

## Commands

See [cli.md](cli.md): `watch`, `list`, `hint`, `verify`, `reset`, `new-exercise`, `pack add`, `track`.
