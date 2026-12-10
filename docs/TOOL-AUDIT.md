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
| k3d | v5.9.0 (2026-06-02) | MIT | WATCH | kind |
| kind | v0.33.0 (2026-08-26) | Apache-2.0 | KEEP | k3d |
| kubectl | v1.37.4 (2026-12-09) | Apache-2.0 | KEEP | - |
| k9s | v0.60.0 (2026-12-06) | Apache-2.0 | KEEP | - |
| Helm | v4.3.3 (2026-12-06) | Apache-2.0 | KEEP | - |
| Kustomize | v5.8.3 (2026-10-08) | Apache-2.0 | KEEP | - |
| Traefik | v3.8.1 (2026-12-07) | MIT | KEEP | - |
| cert-manager | v1.21.3 (2026-10-23) | Apache-2.0 | KEEP | - |
| MetalLB | v0.16.2 (2026-11-04) | Apache-2.0 | KEEP | - |
| metrics-server | v0.9.1 (2026-10-29) | Apache-2.0 | KEEP | - |
| Gateway API | v1.7.0 (2026-10-29) | Apache-2.0 | KEEP | - |

- Default to kind. Its docs cover rootless Podman (`KIND_EXPERIMENTAL_PROVIDER=podman`). k3d calls Podman support experimental and is documented for Podman v4 and higher only. Both are checked against 2026-12-10 GitHub data.
- Both need the rootless Podman socket (`systemctl --user enable --now podman.socket`; k3d also needs `DOCKER_HOST` set to it) and cgroup v2.
- Rootless clusters need cgroup delegation. The cpu controller is delegated by default on systemd 252 and later. To delegate all controllers, add a `[Service]` drop-in with `Delegate=yes` under `/etc/systemd/system/user@.service.d/` and run `systemctl daemon-reload`. That edit needs root, so `lab doctor` should print the steps and the learner runs them.
- If the drop-in is not enough (reported on NixOS and openSUSE), wrap the command: `systemd-run --scope --user -p Delegate=yes kind create cluster`.
- TODO(verify): test both on NixOS, Ubuntu and Fedora with Podman 6 before `lab doctor` checks them.
- ingress-nginx is retired: `kubernetes/ingress-nginx` is archived (last push 2026-03-23, no releases after v1.15.1) and its README tells new users to pick a Gateway API implementation. Teach Gateway API (v1.7.0) with Traefik as the controller. Mention Ingress only as legacy.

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
| CoreDNS | v1.15.0 (2026-10-21) | Apache-2.0 | KEEP | - |
| mkcert | v1.4.4 (2022-04-26) | BSD-3-Clause | WATCH | - |
| Linkerd | edge-26.12.1 (2026-12-04) | Apache-2.0 | WATCH | - |

- Linkerd: GitHub's latest release is an edge release. Since February 2024 the open-source project publishes edge releases only. Stable artifacts come from vendors, for example Buoyant Enterprise for Linkerd (BEL 2.20 is the current stable line, per Buoyant's docs). The code stays Apache-2.0. Edge releases lack stable upgrade guarantees, so keep Linkerd optional and pin an edge tag. TODO(verify): whether Linkerd 2.20 (announced 2026-06-23) has a free package for learners, and BEL's terms for small or non-production use.
- mkcert has had no release since 2022-04 and no push since 2024-08. Keep it for local TLS and watch for a replacement (cert-manager with a self-signed issuer works inside the cluster).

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
