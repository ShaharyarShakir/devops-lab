# Tool audit

Maintenance and license status of every tool. Filled from research passes. Rows with a date were checked against GitHub's latest release and license data on 2026-12-10; the rest are unverified.

- Verdict: `KEEP`, `WATCH`, `REPLACE`, or `unverified`.
- `-` means not researched. Listed alternatives are candidates from the plan, not recommendations.
- Prefer maintained, permissively licensed tools; avoid BUSL, relicensed or abandoned ones.
- Traefik appears once (Kubernetes); it is also used in Networking.

## Core and existing repo

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Go | - | - | unverified | - |
| Cobra | - | - | unverified | - |
| Bubble Tea | - | - | unverified | - |
| Nix | - | - | unverified | - |
| podman-compose | v1.6.0 (2026-06-03) | GPL-2.0 | KEEP | Docker Compose |
| code-server | - | - | unverified | - |
| Ubuntu base image | - | - | unverified | - |

## 0 Foundations

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Bash | - | - | unverified | - |
| Git | - | - | unverified | - |
| tmux | - | - | unverified | - |
| curl | - | - | unverified | - |
| dig | - | - | unverified | - |
| ss | - | - | unverified | - |
| tcpdump | - | - | unverified | - |
| systemd | - | - | unverified | - |

## 1 Config management

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Ansible | - | - | unverified | - |
| ansible-lint | - | - | unverified | - |
| Molecule | - | - | unverified | - |
| Semaphore UI | - | - | unverified | - |

## 2 Containers

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Podman | v6.2.1 (2026-11-24) | Apache-2.0 | KEEP | - |
| Docker | Engine 29.10.1 (2026-11-24) | Apache-2.0 | KEEP | - |
| Buildah | v1.46.1 (2026-11-11) | Apache-2.0 | KEEP | - |
| Compose | v5.8.1 (2026-11-27) | Apache-2.0 | KEEP | podman-compose |
| local registry | Distribution v3.1.4 (2026-12-08) | Apache-2.0 | KEEP | zot v2.1.24 (Apache-2.0) |
| Dive | v0.13.1 (2025-03-29) | MIT | WATCH | - |

- Podman 6 drops cgroups v1, CNI, slirp4netns, iptables and BoltDB. Support 5.8 LTS (ends 2027-06-07) as well.
- podman-compose is GPL-2.0. We only run it, never link or vendor it.
- Dive has had no release since 2025-03, though its repository is active. Keep it optional.
- Docker means Docker Engine. Docker Desktop is not used.

## 3 CI/CD

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Gitea | v28.4.0 (2026-11-15) | MIT | KEEP | Forgejo |
| Forgejo | v17.0.3 (2026-12-10) | GPL-3.0-or-later | KEEP | Gitea |
| Actions runner | Forgejo Runner v13.3.0 (2026-12-01) | GPL-3.0-or-later | KEEP | Gitea runner v6.2.0 (MIT) |
| act | v0.2.99 (2026-11-28) | MIT | KEEP | - |
| gitlab-ci-local | 4.78.0 (2026-12-08) | MIT | KEEP | - |
| Jenkins | 2.594 (2026-12-08) | MIT | KEEP | - |

- Forgejo and Gitea are one choice (`TODO(decision)` in PLANNING.md). Pair each forge with its own runner: Forgejo Runner for Forgejo, Gitea runner (formerly `act_runner`, now `gitea/runner`) for Gitea.
- Forgejo is GPL-3.0-or-later from v9; earlier versions were MIT. Gitea stays MIT. We only run the forge, never link or vendor it, so GPL is acceptable.
- Governance: Forgejo is run by its contributors, with domains held by the non-profit Codeberg e.V. Gitea is MIT but company-backed (Gitea Ltd). TODO(verify): current Gitea governance.
- Cadence: both release often. Forgejo shipped v17.0.3 and v15.0.13 (the LTS line) on 2026-12-10. Gitea ships a minor about every two weeks. Forgejo Runner has a v12.13.3 LTS line next to v13.
- Both support Actions workflows. TODO(verify): telemetry (neither is known to send any; check config defaults), rootless Podman (runners need a Docker-compatible socket from `podman system service`), and idle RAM on each.
- Recommendation: Forgejo, for community governance and an LTS line. Gitea is the fallback if the project wants a permissive license. Switching is cheap, since both use the same workflow syntax. The decision stays with the owner.
- act and gitlab-ci-local run workflows locally, with no server. Jenkins is optional.
- The Gitea release page lists `jenkins-2.592.1-rc` as the newest tag. Jenkins 2.594 is the latest stable weekly.

## 4 IaC

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Terraform | - | - | unverified | OpenTofu |
| OpenTofu | - | - | unverified | - |
| tflint | - | - | unverified | - |
| Terragrunt | - | - | unverified | - |

## 5 AWS emulation

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Floci | - | - | unverified | - |
| AWS Emulator | - | - | unverified | - |
| AWS CLI | - | - | unverified | - |

## 6 VMs

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| KVM/QEMU | - | - | unverified | - |
| libvirt | - | - | unverified | - |
| Terraform libvirt provider | - | - | unverified | - |
| cloud-init | - | - | unverified | - |
| KubeVirt | - | - | unverified | - |
| Vagrant | - | - | unverified | Incus, kcli, Lima |
| Packer | - | - | unverified | mkosi |
| Incus | - | - | unverified | - |
| kcli | - | - | unverified | - |
| Lima | - | - | unverified | - |
| mkosi | - | - | unverified | - |

## 7 MicroVMs

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Firecracker | - | - | unverified | - |
| Kata Containers | - | - | unverified | - |
| Cloud Hypervisor | - | - | unverified | - |

## 8 Kubernetes

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| k3d | - | - | unverified | - |
| kind | - | - | unverified | - |
| kubectl | - | - | unverified | - |
| k9s | - | - | unverified | - |
| Helm | - | - | unverified | - |
| Kustomize | - | - | unverified | - |
| Traefik | - | - | unverified | - |
| cert-manager | - | - | unverified | - |
| MetalLB | - | - | unverified | - |
| metrics-server | - | - | unverified | - |
| Gateway API | - | - | unverified | - |

## 9 GitOps

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Argo CD | - | - | unverified | - |
| Flux | - | - | unverified | - |

## 10 Observability

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Prometheus | - | - | unverified | - |
| Alertmanager | - | - | unverified | - |
| Grafana | - | - | unverified | - |
| Loki | - | - | unverified | - |
| Tempo | - | - | unverified | - |
| OTel Collector | - | - | unverified | - |
| node-exporter | - | - | unverified | - |
| Alloy | - | - | unverified | - |

## 11 DevSecOps

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| OpenBao | - | - | unverified | - |
| Vault | - | - | unverified | OpenBao |
| SOPS | - | - | unverified | - |
| age | - | - | unverified | - |
| Trivy | - | - | unverified | - |
| Gitleaks | - | - | unverified | - |
| cosign | - | - | unverified | - |
| Kyverno | - | - | unverified | - |
| Falco | - | - | unverified | - |
| Syft | - | - | unverified | - |
| Conftest | - | - | unverified | - |
| OPA | - | - | unverified | - |

## 12 Networking

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| CoreDNS | - | - | unverified | - |
| mkcert | - | - | unverified | - |
| Linkerd | - | - | unverified | - |

## 13 Data and backups

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| PostgreSQL | - | - | unverified | - |
| Redis | - | - | unverified | Valkey |
| Valkey | - | - | unverified | - |
| Restic | - | - | unverified | - |
| Velero | - | - | unverified | - |
| schema migration tool (TODO(decision)) | - | - | unverified | - |

## 14 SRE

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| k6 | - | - | unverified | - |
| Chaos Mesh | - | - | unverified | - |

## 15 Platform engineering

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Crossplane | - | - | unverified | - |

## Ops Packs

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| MLflow | - | - | unverified | - |
| DVC | - | - | unverified | - |
| BentoML | - | - | unverified | - |
| FastAPI | - | - | unverified | - |
| Kubeflow | - | - | unverified | - |
| Ollama | - | - | unverified | - |
| llama.cpp | - | - | unverified | - |
| LiteLLM | - | - | unverified | - |
| Langfuse | - | - | unverified | - |
| promptfoo | - | - | unverified | - |
| pgvector | - | - | unverified | - |
| Qdrant | - | - | unverified | - |
| OpenCost | - | - | unverified | - |
| Infracost | - | - | unverified | - |
| dbt | - | - | unverified | - |
| Dagster | - | - | unverified | - |
| Great Expectations | - | - | unverified | - |
| containerlab | - | - | unverified | - |
| Mattermost | - | - | unverified | - |
