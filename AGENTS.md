# AGENTS.md

For any coding agent. Read this first; load other files only when the task needs them.

## What we are building

`devops-lab`: a local-first, Linux-only DevOps lab. One repo plus a `lab` CLI that lets anyone learn the DevOps / Ops landscape on their own machine, with no cloud account and no cost.

- **Real tools, not mocks.** Where an emulator only fakes a service, we build a real backend.
- **Learn mode** (Rustlings-style): broken config or live system plus an error; the learner fixes it; `lab watch` re-checks and advances.
- **Sandbox mode:** learners run their own YAML, services and projects on the lab's real infrastructure.
- **Modules:** every lab is a module under `modules/`, with the same contract.
- **Adaptive tiers:** `lab doctor` reads the hardware and enables only what it can run.

Full plan (labs, tools, architecture, roadmap): [docs/PLANNING.md](docs/PLANNING.md). It is the source of truth.

## Current state

A working Podman Ansible lab: four Ubuntu SSH hosts and a Go CLI (Cobra; Bubble Tea later) run through `./lab`. See [cli/AGENTS.md](cli/AGENTS.md). `lab doctor` detects the tier; `lab watch` runs the Ansible exercises.

## Decisions

- Linux only. NixOS is the primary dev host; also test Ubuntu and Fedora.
- Podman rootless by default, Docker fallback.
- Toolchain pinned by the Nix flake: `nix develop`.
- No telemetry. Disable it in third-party tools.
- Every YAML format carries `apiVersion`.
- Prefer maintained, permissively licensed tools.
- OpenTofu by default; Terraform is optional (`LAB_TF=terraform`).
- The project is named `devops-lab` and licensed under [Apache 2.0](LICENSE).

## Hard rules

- **Reuse:** anything two or more labs would repeat becomes its own module. Do not copy it or write it again.
- **Keep what works.** Move and port existing code; do not reimplement it without a reason.
- Every existing `./lab` command, host name and port keeps working.
- Never use sudo. Never touch anything outside this repo and its sibling worktrees.
- Never delete or modify `.lab/` state or SSH keys unless the user asks.
- Never commit secrets, keys or `.env`.
- If something is ambiguous or contradicts the plan, ask.
- Mark unknowns `TODO(decision): ...` or `TODO(verify): ...`. Never invent details.
- Every error says what went wrong and how to fix it.
- Keep docs lean and imperative. Link instead of repeating.
- Keep answers to the user short.

## Git rules

- One branch and one PR per feature: `<type>/<short-kebab-description>`; types: docs, feat, fix, refactor, chore, test.
- Branch from an up-to-date `main`. Small, focused commits with clear messages.
- One worktree per branch, made with [Worktrunk](https://worktrunk.dev), as a sibling directory:
  `wt switch -c <type>/<description>` (creates `../<repo>.<branch-slug>` from the default branch).
  Needs the user-config entry in [CONTRIBUTING.md](CONTRIBUTING.md).
- Never edit in the main checkout. Never put a worktree inside the repo. Run commands from the worktree.
- Push, then `gh pr create` with: what changed, why, how to verify. Then stop.
- After the user confirms the merge: `git worktree remove` (never `--force`), say so, keep the branch.
- **Never:** merge a PR, push to `main`, force-push, rewrite history, delete branches, change git config, touch remotes other than `origin`.
- Never stack unrelated work. If a branch depends on an unmerged one, say so in the PR and ask.
- No AI attribution anywhere: no `Co-Authored-By`, no "Generated with", no session links.

## Task workflow

1. Read `docs/STATUS.md`.
2. Read only the files for your task (table below).
3. Keep the task small.
4. Branch, work, test, open a PR, stop for review.
5. Update `docs/STATUS.md`.

## Repo map

| Path | Content |
| --- | --- |
| `lab` | CLI entry point |
| `modules/ansible/` | The Ansible lab |
| `modules/aws/` | Local AWS API (Floci) |
| `modules/containers/` | Registry for the containers lab |
| `modules/compute/` | Lambda MicroVMs API on Firecracker microVMs |
| `modules/hosts/` | Reusable Ubuntu SSH host image |
| `cli/` | Go CLI |
| `exercises/`, `solutions/` | Learn-mode exercises and their solutions |
| `docs/` | Plan, specs, decisions, status, glossary, tool audit |

Planned: `workspace/` (learner projects).

## When working on X, read Y

| Task | Read |
| --- | --- |
| Anything | this file |
| Scope, architecture, labs, roadmap | `docs/PLANNING.md` |
| Any module | `modules/AGENTS.md` |
| The Ansible lab | `modules/ansible/AGENTS.md` |
| Go CLI | `cli/AGENTS.md` |
| Exercises | `exercises/AGENTS.md` |
| Why something was decided | `docs/decisions/` |
| Building a module | `docs/specs/module-contract.md` |
| Writing an exercise | `docs/specs/exercise-format.md` |
| Sandbox projects | `docs/specs/lab-yaml.md` |
| Hardware tiers | `docs/specs/tiers.md` |
| CLI commands | `docs/specs/cli.md` |
| MicroVMs | `docs/specs/compute-backend.md` |
| Adding or replacing a tool | `docs/TOOL-AUDIT.md` |
| Terms | `docs/GLOSSARY.md` |
| Adding a module or exercise | the matching `.claude/skills/*/SKILL.md` |
| Contributing | `CONTRIBUTING.md` |

## Definition of done

Code, tests, docs, and CI green ([.github/workflows/ci.yml](.github/workflows/ci.yml): Go test gate and module test gate).
