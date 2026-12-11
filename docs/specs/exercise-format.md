# Exercise format

Status: draft. `watch`, `list`, `verify`, `hint` and `reset <exercise>` use it.

## Layout

```text
exercises/<module>/<nn_name>/
  exercise.yaml
  ...                 # broken files the learner gets
solutions/<module>/<nn_name>/
  ...                 # fixed versions of those files
```

Starting an exercise copies its files, except `exercise.yaml`, to `workspace/<module>/<nn_name>/`. The learner edits only the copy.

## exercise.yaml

```yaml
apiVersion: lab/v1alpha1
title: Fix the failing ping
difficulty: easy          # easy | medium | hard
type: fix-config          # fix-config | fix-live | build
requires: [ansible]       # modules
setup: []                 # commands run when the exercise starts
teardown: []              # commands that undo it
checks:
  - run: ansible all -m ping
    exit: 0               # expected status, default 0
    fail: Some hosts do not answer. Check the ports in inventory.yml.
hints:                    # revealed one at a time
  - Look at the inventory.
docs: https://docs.ansible.com/
tracks: []                # cert-track tags
```

Starting an exercise starts each module in `requires` (the module named by the first part of its ID, when `requires` is empty). That ID prefix still decides where commands run, so a `requires` list never moves them.

Commands run with `sh -c`, from the learner's copy: for `ansible` in its tool container, for other modules on the host as your user. Exercises that run on the host prefix everything they create with `lab-`. Unknown fields are errors.

## Types

| Type | Learner does |
| --- | --- |
| `fix-config` | Repairs broken files |
| `fix-live` | Repairs a running system after fault injection (done in `setup`) |
| `build` | Builds to a written spec |

## Rules

- A check verifies outcomes (a clean run, a file on a host), never exact text of the learner's files.
- Each exercise sets up and tears down its own environment.
- Setup and teardown are idempotent.
- The checks fail before the fix and pass after it.
- `fail` says what went wrong and how to fix it.

## Progress

`.lab/progress.yaml` at the repository root, never committed, with `apiVersion: lab/v1alpha1`.

## Solutions

Kept in `solutions/` on `main`; never copied to the workspace. CI applies each one and confirms the checks fail before and pass after.

## Commands

See [cli.md](cli.md): `watch`, `list`, `hint`, `verify`, `reset`, `new-exercise`, `pack add`, `track`.
