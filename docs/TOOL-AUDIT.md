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
| Terraform | v1.17.3 (2026-12-02) | BUSL-1.1 | WATCH | OpenTofu |
| OpenTofu | v1.13.11 (2026-11-30) | MPL-2.0 | KEEP | - |
| tflint | v0.66.0 (2026-11-08) | MPL-2.0 | KEEP | - |
| Terragrunt | v1.2.4 (2026-12-03) | MIT | KEEP | - |

- Terraform is under the Business Source License 1.1 (licensor IBM; change date four years after each version is published, per the repo's LICENSE). GitHub reports it as `NOASSERTION`, and the repo calls it "source-available", not open source. Use of it to run your own infrastructure is allowed; offering a competing product is not.
- OpenTofu is the Linux Foundation fork of Terraform, under MPL-2.0 and actively released. Recommendation: teach OpenTofu as the default (`tofu`) and note that Terraform syntax and the HashiCorp AWS provider work the same. Keep Terraform as a documented option, not the default. The plan avoids BUSL where an open alternative exists.
- TODO(verify): provider and registry licensing and availability under OpenTofu (the HashiCorp AWS provider is MPL-2.0 in its repo, not checked here).
- tflint and Terragrunt work with both tools. Terragrunt is optional.

## 5 AWS emulation

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Floci | 2.6.0 (2026-11-30) | MIT | KEEP | AWS Emulator |
| AWS Emulator | v1.0.1172 (2026-12-10) | CC0-1.0 | WATCH | Floci |
| AWS CLI | 2.43.6 (2026-12-09) | Apache-2.0 | KEEP | - |

- Floci: repository is [floci-io/floci](https://github.com/floci-io/floci) (the old `hectorvent/floci` image no longer receives updates). MIT, not archived, pushed 2026-12-10. Emulates a very wide AWS service list on port 4566 (S3, SQS, DynamoDB, Lambda, ECS, EC2, EKS, RDS, ElastiCache, CloudFormation and more). Lambda, ECS, EC2, EKS, RDS and others run as real Docker containers through the Docker API.
- Floci under Podman: yes, documented. [Docker configuration docs](https://floci.io/floci/configuration/docker/) have a "Running on Podman (rootless)" section. It mounts the Podman socket at `/var/run/docker.sock`, uses a named network, `--security-opt label=disable` and `FLOCI_SERVICES_LAMBDA_DOCKER_NETWORK`. An explicit `DOCKER_HOST` or `docker-host` (`FLOCI_DOCKER_DOCKER_HOST`) takes priority. The `log-driver-mode` option does not work with Podman. TODO(verify): run it on this lab's Podman; not tested here.
- Floci "Lambda MicroVMs" (added in 1.7.0): real as an API, not as a VM. It emulates the images, versions, builds, MicroVM and network connector control plane, plus CloudFormation types. Per [its docs](https://floci.io/floci/services/lambda-microvms/) it does not emulate auth tokens, the per-VM endpoint, idle or suspend timers, or suspend/resume. TODO(verify): whether `RunMicrovm` starts any real workload (the docs describe state only). Do not count it as a Firecracker substitute for `lab-compute`.
- Floci delegation: no documented way to hand ECS or Lambda to an external backend. ECS tasks run as Docker containers, or as in-process stubs with `mock: true`. Only the Docker socket or host can be pointed elsewhere. `lab-compute` routing would need a change in Floci or a proxy in front. TODO(verify): ask upstream.
- AWS Emulator: [aws/aws-emulator](https://github.com/aws/aws-emulator), CC0-1.0 per GitHub and its LICENSE file; press coverage says vendored code is Apache-2.0 (TODO(verify)). Not archived, near-daily releases (`v1.0.x`). GA on 2026-11-11 per secondary coverage ([aws-news.com](https://aws-news.com/article/2026-11-11-aws-emulator-is-now-available-for-building-and-testing-aws-applications-locally)); TODO(verify) against the AWS News Blog post. Unimplemented operations return HTTP 501. Written in Rust; build from source needs about 100 GB of disk. Serves HTTPS on `127.0.0.1:9297` with a self-signed certificate. Installed through a prebuilt package or Docker.
- AWS Emulator telemetry is on by default. Turn it off with `aws-emulator --telemetry off`, `EMULATOR_TELEMETRY=off`, or `[telemetry] enabled = false` in `~/.aws/emulator/config.toml` ([README](https://github.com/aws/aws-emulator#telemetry)). The lab must set one of these.
- AWS CLI: GitHub reports `NOASSERTION`; the LICENSE.txt is Apache-2.0. The version is the latest tag (aws-cli publishes tags, not GitHub releases); the date is the tag commit date.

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
