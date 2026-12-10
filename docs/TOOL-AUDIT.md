# Tool audit

Maintenance and license status of every tool. Filled from research passes. Rows with a date were checked against GitHub's latest release and license data on 2026-12-10; the rest are unverified.

- Verdict: `KEEP`, `WATCH`, `REPLACE`, or `unverified`.
- `-` means not researched. Listed alternatives are candidates from the plan, not recommendations.
- Prefer maintained, permissively licensed tools; avoid BUSL, relicensed or abandoned ones.
- Traefik appears once (Kubernetes); it is also used in Networking.

## Core and existing repo

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Go | go1.27.5 (2026-12-08) | BSD-3-Clause | KEEP | - |
| Cobra | v1.10.2 (2025-12-04) | Apache-2.0 | WATCH | urfave/cli |
| Bubble Tea | v2.3.0 (2026-12-09) | MIT | KEEP | - |
| Nix | 2.36.0 (2026-11-19) | LGPL-2.1 | KEEP | - |
| podman-compose | v1.6.0 (2026-06-03) | GPL-2.0 | KEEP | Docker Compose |
| code-server | v4.150.0 (2026-12-10) | MIT | KEEP | - |
| Ubuntu base image | 26.04 LTS (2026-04-23) | Mixed (distro) | WATCH | - |

- `cli/go.mod` pins Go 1.26.10 and Cobra v1.10.2. Go 1.26 is still supported; plan the move to 1.27. Bubble Tea is not used yet; v2 is current.
- Cobra has had no release since 2025-12 though the repository is active. Keep it, and watch for a successor.
- Nix has no GitHub releases; the version is the latest tag.
- Ubuntu: `modules/hosts/Dockerfile` pins 24.04. Keep 24.04 until the hosts are tested on 26.04 LTS (supported to 2031), then pin 26.04.

## 0 Foundations

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Bash | 5.3 (2025-07-05) | GPL-3.0 | KEEP | - |
| Git | v2.56.1 (2026-10-26) | GPL-2.0 | KEEP | - |
| tmux | 3.8a (2026-12-09) | ISC | KEEP | - |
| curl | 8.24.0 (2026-12-09) | curl | KEEP | - |
| dig | BIND v9.20.31 (2026-11-06) | MPL-2.0 | KEEP | - |
| ss | iproute2 v7.3.0 (2026-10-21) | GPL-2.0 | KEEP | - |
| tcpdump | 4.99.7 (2026-09-21) | BSD-3-Clause | KEEP | - |
| systemd | v262.2 (2026-11-05) | LGPL-2.1-or-later | KEEP | - |

- Dates for Git, Nix, BIND, tcpdump and iproute2 are tag dates (no GitHub releases). Bash 5.3 date is from the announcement; its patch level is unverified.
- BIND: use the stable 9.20 line, not the 9.21 development line. `dig` ships in the BIND tools.
- `ss` ships in iproute2.
- These are GPL system tools we only run; Ubuntu supplies the pinned versions.

## 1 Config management

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Ansible | ansible-core v2.22.1 (2026-11-30) | GPL-3.0 | KEEP | - |
| ansible-lint | v26.11.1 (2026-11-25) | GPL-3.0 | KEEP | - |
| Molecule | v26.12.0 (2026-12-02) | MIT | KEEP | - |
| Semaphore UI | v2.20.23 (2026-11-10) | MIT | KEEP | - |

- Ansible, ansible-lint and Molecule moved to calendar-style or new major versions (core 2.22, 26.x). Check playbooks against the version the hosts run.
- Ansible and ansible-lint are GPL-3.0. We only run them, never link or vendor them.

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
| Gitea | - | - | unverified | - |
| Forgejo | - | - | unverified | - |
| Actions runner | - | - | unverified | - |
| act | - | - | unverified | - |
| gitlab-ci-local | - | - | unverified | - |
| Jenkins | - | - | unverified | - |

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
