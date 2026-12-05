# <PROJECT_NAME> plan

The human source of truth. Agent rules are in [../AGENTS.md](../AGENTS.md).

## Goal

A local-first, Linux-only DevOps lab: one repo plus a `lab` CLI to learn the DevOps / Ops landscape on your own machine, with no cloud account and no cost. Real tools over mocks; where an emulator only fakes a service, we build a real backend.

1. **Learn mode** (Rustlings-style): broken config or broken live system plus an error; the learner fixes it; `lab watch` re-checks on save and advances.
2. **Sandbox mode:** learners bring their own YAML, services and projects and run them on the lab's real infrastructure.

## Starting point

A Podman Ansible lab: Ubuntu SSH hosts `atlas`, `beacon`, `ledger`, `vaultbox` on loopback ports 2226-2229, an on-demand Ansible container, `control` and `studio` containers, a Semaphore service, and a Bash `./lab` CLI. `.lab/config/hosts.yml` is the source of truth for generated inventories.

- Fresh start: no existing runtime data needs preserving. Existing code is kept and reused.
- Known Bash bugs are not patched; they are fixed in the Go port. See `modules/ansible/AGENTS.md`.

## Architecture

- Linux only. NixOS is the primary dev host; also test Ubuntu and Fedora. Needs cgroups v2 and systemd.
- Podman rootless by default, Docker fallback. Tools needing a Docker socket use the Podman socket via `DOCKER_HOST`.
- `TODO(verify)`: which of k3d, kind, libvirt, Kata and KubeVirt work rootless, and what host setup needs root.
- Toolchain pinned by a Nix flake.
- CLI in Go (Cobra + Bubble Tea). Bash `./lab` is ported one command at a time and becomes a thin shim; all existing commands keep working.
- Every lab is a module under `modules/`. Anything repeatable is its own module, so it is written once.
- No telemetry, ever. Disable it in third-party tools.
- Every YAML format carries `apiVersion` so `lab upgrade` can migrate.
- Prefer maintained, permissively licensed tools. Avoid BUSL, relicensed or abandoned ones where an open alternative exists.
- Agents never merge or run destructive git operations.

## AWS emulation

- Front end: **Floci** (MIT; Docker-backed Lambda, ECS, EC2, RDS, EKS-as-k3s) by default, **AWS Emulator** (github.com/aws/aws-emulator; API fidelity; disable its default telemetry) as an option: `lab aws up --backend floci|aws-emulator`. LocalStack is excluded (account/paid gating).
- `TODO(verify)`: AWS Emulator's status and release (stated GA Nov 2026); Floci's capabilities, including under Podman.
- **`lab-compute`** (our own Go service, later): real Firecracker microVMs for
  - Lambda MicroVMs (AWS service announced June 2026): `create-microvm-image` builds a rootfs from Dockerfile + code zip, boots and snapshots it; `run-microvm` restores the snapshot; idle suspend/resume.
  - Fargate: `RunTask` runs the task's OCI image in a microVM (Firecracker or Kata) with awsvpc-style networking.
  - Optionally classic Lambda functions.
- ECS and Lambda calls route to `lab-compute` when KVM is available on the 32 GB tier and up; otherwise Docker.
- Cloud Hypervisor is the fallback VMM if Firecracker snapshots are painful.
- Flintlock is dropped: we drive Firecracker directly.
- `TODO(verify)`: whether Floci's "Lambda MicroVMs" (listed since 1.7.0) is real or a stub; Firecracker and Kata release cadence.

## Core concepts

### Module contract

Every module (built-in, Ops Pack, user-made) provides `up`, `down`, `status`, `doctor`, pinned versions, health checks with wait-for-ready, declared tier requirements, idempotent up/down/reset, and a README with exercises and break-and-fix scenarios. Modules are auto-discovered from `modules/` and `~/.lab/modules/`.

`TODO(decision)`: how shared building blocks (such as `modules/hosts/`) are marked so discovery does not treat them as labs.

### Exercises

- `exercises/<module>/<nn_name>/`: broken files, `exercise.yaml` (title, difficulty, required modules, progressive hints, docs link, cert-track tags) and a check.
- Types: fix the config, fix the live system (fault injection), build to spec.
- Checks verify outcomes (clean `terraform plan`, `kubectl wait`, HTTP 200), never exact text.
- Each exercise sets up and tears down its own environment. Progress lives in `.lab/progress`.
- Solutions are on a separate branch; CI applies each and confirms its check passes.
- CLI: `lab watch|list|hint|verify|reset <ex>|new-exercise|pack add <git-url>|track <cert>`.

### Sandbox

- `lab init <project> [--template]` creates `workspace/<project>/lab.yaml` declaring `needs` (modules), `aws_backend`, `deploy` steps (compose, k8s, helm, kustomize, terraform, ansible, script) and `ci` (github, gitlab).
- `lab up <project>` starts only the needed modules and deploys in order.
- Guardrails: per-project namespace, network and state; `lab validate`; resource limits; SOPS/OpenBao secrets; `lab snapshot` / `restore`.

### Tiers

`lab doctor` detects RAM, CPU, disk, KVM, GPU and arch, and picks a tier. Modules scale within a tier; modules beyond it are refused with a helpful message. Re-running doctor after an upgrade unlocks the next tier; progress carries over.

| Tier | Adds |
| --- | --- |
| 8 GB lite | containers, Ansible, CI, Terraform + Floci (Docker-backed), single-node k3d |
| 16 GB standard | multi-node k3d, GitOps, observability, MLOps, Kata, 1-3B LLMs |
| 32 GB full | whole core, libvirt VMs, KubeVirt, `lab-compute` (needs KVM), 7B LLMs, Incident Simulator |
| 64 GB pro | VMs as k8s nodes, multi-cluster, Kubeflow |
| 128 GB+ | everything in parallel, classroom mode, GPU |

`TODO(decision)`: detection tolerance (an "8 GB" machine can report about 7.3 GiB).

## Labs and tools

Numbering is final. Maintenance status and license of every tool is `TODO(verify)` (tool audit pending).

| # | Lab | Tools |
| --- | --- | --- |
| 0 | Foundations | Ubuntu hosts, Bash, Git, tmux, curl, dig, ss, tcpdump, systemd |
| 1 | Config management | Ansible, ansible-lint, Molecule, Semaphore UI |
| 2 | Containers | Podman, Docker, Buildah, Compose, local registry, Dive |
| 3 | CI/CD | Gitea or Forgejo (`TODO(decision)`), Actions runner, act, gitlab-ci-local, Jenkins (opt) |
| 4 | IaC | Terraform, OpenTofu, tflint, Terragrunt (opt) |
| 5 | AWS emulation | Floci, AWS Emulator, `lab-compute`, AWS CLI |
| 6 | VMs | KVM/QEMU, libvirt, Terraform libvirt provider, cloud-init, KubeVirt. `TODO(decision)`: Vagrant/Packer are BUSL; consider Incus, kcli, Lima, mkosi |
| 7 | MicroVMs | Firecracker, Kata. Path: containers, Kata, KubeVirt, Firecracker via `lab-compute` |
| 8 | Kubernetes | k3d, kind, kubectl, k9s, Helm, Kustomize, Traefik, cert-manager, MetalLB, metrics-server; teach Gateway API (ingress-nginx is retired) |
| 9 | GitOps | Argo CD, Flux (opt) |
| 10 | Observability | Prometheus, Alertmanager, Grafana, Loki, Tempo, OTel Collector, node-exporter, Alloy (not Promtail or Grafana Agent) |
| 11 | DevSecOps | OpenBao (or Vault), SOPS + age, Trivy, Gitleaks, cosign, Kyverno, Falco, Syft, Conftest/OPA |
| 12 | Networking | Traefik, CoreDNS, mkcert, Linkerd (opt; `TODO(verify)` OSS release policy) |
| 13 | Data and backups | PostgreSQL, Redis/Valkey, Restic, Velero, schema migrations |
| 14 | SRE | k6, Chaos Mesh |
| 15 | Platform engineering | Crossplane, mini internal developer platform |
| 16 | Capstone | Gitea/Forgejo, CI (build, test, scan), registry, Argo CD, k3d, observability; infra via Terraform on the AWS backend |

### Ops Packs

Optional, same module contract. Order: DevSecOps, MLOps, LLMOps, FinOps, AIOps, then the rest.

- MLOps: MLflow, DVC, BentoML/FastAPI, Kubeflow (64 GB+)
- LLMOps: Ollama/llama.cpp, LiteLLM, Langfuse, promptfoo, pgvector/Qdrant
- AIOps: `TODO(decision)` tools
- FinOps: OpenCost, Infracost
- DataOps: dbt, Dagster, Great Expectations
- NetDevOps: containerlab
- ChatOps: Mattermost + bot

A pack is accepted only if it runs locally on modest hardware and has real break-and-fix exercises.

## Platform features

Incident Simulator (`lab oncall`), offline mode (`lab prefetch`), cert tracks, optional offline AI tutor (Socratic), graduate-to-cloud (budget alarm + auto-destroy), portfolio output, classroom mode, TUI (`lab ui`), multi-machine (`lab join`), ARM, GPU detection, `lab prune`, `selftest`, `logs`, `bugreport`, `upgrade`, `uninstall`. Every error says what went wrong and how to fix it.

## Roadmap

- **Phase 0:** move the Ansible lab to `modules/ansible/` (branch `refactor/move-ansible-lab-to-modules`). Plain `mv`, move first and edit later in separate commits. Keep `./lab`, host names and ports. Gate: `doctor`, `up`, `ping`, `play playbooks/00_ping.yml` pass before and after. Rename the repo last.
- **v0.1 MVP:** Go CLI (up, down, status, doctor + tiers), Ansible module migrated, `lab watch` + 10 exercises, containers and Terraform/Floci modules, Nix flake, CI.
- **After v0.1:** `lab-compute` spike (one Firecracker microVM from a Dockerfile image, snapshot + restore), then the Lambda MicroVMs API, then Fargate `RunTask`.

## Documentation still to write

Each on its own branch and PR.

1. `docs/specs-and-tool-audit`: `docs/specs/` (module-contract, exercise-format, lab-yaml, tiers, cli with porting rules, compute-backend; max about 300 lines each) and `docs/TOOL-AUDIT.md` (tool, latest release, license, KEEP/WATCH/REPLACE, alternative; rows start "unverified", filled from a separate research pass).
2. `docs/nested-agents-adrs-status`: `AGENTS.md` in `exercises/` and `cli/`; `docs/decisions/` ADRs; `docs/STATUS.md`; `docs/GLOSSARY.md`.
3. `chore/claude-skills-and-settings`: skills `new-module`, `new-exercise`, `port-bash-command`; `.claude/settings.json`; `CONTRIBUTING.md`.

## Open items

- `TODO(decision)`: project name.
- `TODO(decision)`: license (leaning Apache 2.0).
