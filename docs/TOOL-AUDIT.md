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
| Argo CD | v3.6.6 (2026-12-10) | Apache-2.0 | KEEP | Flux |
| Flux | v2.10.2 (2026-12-10) | Apache-2.0 | KEEP | Argo CD |

- Both are CNCF projects. Pick one for the lab; the other can be an optional exercise.

## 10 Observability

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Prometheus | v3.16.0 (2026-11-05) | Apache-2.0 | KEEP | - |
| Alertmanager | v0.35.1 (2026-11-24) | Apache-2.0 | KEEP | - |
| Grafana | v13.4.0 (2026-12-08) | AGPL-3.0 | WATCH | - |
| Loki | v3.7.11 (2026-11-27) | AGPL-3.0 | WATCH | - |
| Tempo | v3.1.2 (2026-12-10) | AGPL-3.0 | WATCH | - |
| OTel Collector | v0.167.0 (2026-12-09) | Apache-2.0 | KEEP | Alloy |
| node-exporter | v1.13.1 (2026-11-19) | Apache-2.0 | KEEP | - |
| Alloy | v1.22.1 (2026-12-10) | Apache-2.0 | KEEP | OTel Collector |

- Grafana, Loki and Tempo are AGPL-3.0. We only run them as separate services and never link, modify or vendor them. Verdict is WATCH for the license only.
- Alloy is Apache-2.0 per GitHub's license data (unlike Grafana, Loki and Tempo). TODO(verify): confirm against the LICENSE file before release.
- Usage stats are on by default in these tools. Turn them off (project rule: no telemetry):
-   - Grafana: `[analytics] reporting_enabled = false` (env `GF_ANALYTICS_REPORTING_ENABLED=false`). Also set `check_for_updates = false` and `check_for_plugin_updates = false`.
-   - Loki: `analytics: reporting_enabled: false`.
-   - Tempo: `usage_report: reporting_enabled: false`.
-   - Alloy: run with `--disable-reporting`.
-   - Prometheus, Alertmanager, OTel Collector and node-exporter send no usage stats.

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
| PostgreSQL | 19.0 (2026-11-19) | PostgreSQL | KEEP | - |
| Redis | 8.12.2 (2026-12-08) | RSALv2 / SSPLv1 / AGPL-3.0 | WATCH | Valkey |
| Valkey | 9.2.2 (2026-12-09) | BSD-3-Clause | KEEP | - |
| Restic | v0.20.0 (2026-11-19) | BSD-2-Clause | KEEP | - |
| Velero | v1.19.0 (2026-11-23) | Apache-2.0 | KEEP | - |
| schema migration tool (TODO(decision)) | - | - | unverified | goose, Atlas, dbmate, Flyway |

- PostgreSQL release from postgresql.org. 18.7 (2026-11-12) is the latest 18.x. The PostgreSQL license is an SPDX-listed permissive license.
- Redis relicensed twice. 7.2 and earlier are BSD-3-Clause. 8.0 and later are a choice of RSALv2, SSPLv1 or AGPL-3.0 (per Redis's own LICENSE.txt). Only the AGPL option is open source. Recommend Valkey (BSD-3-Clause, Linux Foundation) for the lab; use Redis only if a lesson needs a Redis-only feature. GitHub reports Redis as NOASSERTION because it is multi-licensed.
- Schema migration candidates (decision stays open):
-   - goose v3.30.2 (2026-11-25), MIT. SQL or Go migrations, single binary, active. GitHub shows NOASSERTION, but the LICENSE file is MIT.
-   - dbmate v2.39.0 (2026-12-09), MIT. Plain SQL files, single binary, simplest model. No Go migrations.
-   - Atlas v1.4.0 (2026-11-17), Apache-2.0 repository. Declarative and versioned workflows, the most powerful. TODO(verify): some features ship only in paid Atlas editions, and the community binary's own license may differ from the repository's.
-   - Flyway Community v13.14.0 (2026-12-10), Apache-2.0. Mature, JVM-based and heavier. Some features are paid Redgate editions. TODO(verify): usage and update checks in the CLI.
-   - Lean: goose or dbmate for Learn mode (small, SQL-first). Atlas only if a declarative-migration exercise is wanted.

## 14 SRE

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| k6 | v2.4.0 (2026-11-12) | AGPL-3.0 | WATCH | - |
| Chaos Mesh | v2.8.9 (2026-11-28) | Apache-2.0 | KEEP | - |

- k6 is AGPL-3.0. We only run it as a CLI and never link or vendor it. Disable usage reports with `--no-usage-report` or env `K6_NO_USAGE_REPORT=true`.
- Chaos Mesh needs Kubernetes. Use it only in the Kubernetes tier.

## 15 Platform engineering

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Crossplane | v2.5.0 (2026-11-24) | Apache-2.0 | KEEP | - |

- Crossplane needs Kubernetes. Use it only in the Kubernetes tier.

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
