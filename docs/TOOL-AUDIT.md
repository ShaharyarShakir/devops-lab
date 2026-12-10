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
| KVM/QEMU | QEMU v11.1.4 (2026-11-28) | GPL-2.0 | KEEP | - |
| libvirt | v12.10.0 (2026-12-01) | LGPL-2.1 | KEEP | - |
| Terraform libvirt provider | v0.9.9 (2026-08-30) | Apache-2.0 | WATCH | - |
| cloud-init | 26.2.1 (2026-12-10) | GPL-3.0-only OR Apache-2.0 | KEEP | - |
| KubeVirt | v1.10.0 (2026-11-18) | Apache-2.0 | KEEP | - |
| Vagrant | v2.4.9 (2025-08-21) | BUSL-1.1 | WATCH | Incus, kcli, Lima |
| Packer | v1.16.3 (2026-11-25) | BUSL-1.1 | REPLACE | mkosi |
| Incus | v7.7.0 (2026-11-27) | Apache-2.0 | KEEP | - |
| kcli | 99.0.202612081618 (2026-12-08) | Apache-2.0 | WATCH | - |
| Lima | v2.3.1 (2026-12-07) | Apache-2.0 | KEEP | - |
| mkosi | v27.1 (2026-09-28) | LGPL-2.1-or-later | KEEP | - |

- QEMU and libvirt are not GitHub-release projects. Their dates are the tag commit dates of the latest stable tag (QEMU v11.2.0 is at rc3, not final). QEMU is GPL-2.0 as a whole; some bundled firmware has separate licenses.
- The Terraform libvirt provider states Apache-2.0 only in its README (no LICENSE file). It is a 0.9.x rewrite, so expect breaking changes.
- Vagrant: v2.4.9 is BUSL-1.1, and no later release exists. `main` went back to MIT on 2026-11-02, but no tagged release carries it. Re-check at the next release. Packer v1.16.3 is BUSL-1.1.
- kcli has no GitHub releases. The version is the PyPI version, which is a date stamp, so it is hard to pin. Keep it optional.
- Replacement for Vagrant, local and Linux-only:
  - **Incus** runs containers and QEMU VMs, with cloud-init, images and a stable API. Best fit for VM lifecycle (`incus launch --vm`), but the daemon runs as root and users join `incus-admin`.
  - **Lima** is the rootless-first option: per-user QEMU VMs on Linux. Weaker on multi-host networks and not a full lifecycle API.
  - **kcli** is libvirt-only and rolling-versioned. **mkosi** builds images, not VM lifecycle.
  - Recommend **Incus** for VM lifecycle, **mkosi** for image builds (replaces Packer; outputs disk images that Incus, libvirt and Firecracker can import). Decision stays with the user. TODO(decision): accept the `incus-admin` root-equivalent model, or use Lima for the rootless path.
- Without root:
  - **libvirt `qemu:///session`**: works as a normal user once KVM is usable. Networking is limited to user-mode (passt/slirp). No bridges or libvirt-managed NAT networks.
  - **Incus**: the daemon runs as root. Users in `incus-admin` are root-equivalent. There is no supported rootless daemon. Installing it, `/etc/subuid` and `/etc/subgid` need root. The `incus-user` socket gives restricted per-user projects, but the daemon is still root.
  - **KubeVirt**: needs a Kubernetes cluster. TODO(verify): upstream docs do not describe a rootless setup (rootless kind or k3d with `/dev/kvm`).
  - **Host setup that needs root**: installing packages, `/dev/kvm` access (the `kvm` group), `/etc/qemu/bridge.conf` and the setuid bridge helper for bridged networks, subuid/subgid ranges, and Incus.

## 7 MicroVMs

| Tool | Latest release | License | Verdict | Alternative |
| --- | --- | --- | --- | --- |
| Firecracker | v1.18.0 (2026-11-09) | Apache-2.0 | KEEP | Cloud Hypervisor |
| Kata Containers | 4.4.0 (2026-11-17) | Apache-2.0 | KEEP | - |
| Cloud Hypervisor | v55.0 (2026-11-19) | Apache-2.0 AND BSD-3-Clause | KEEP | - |

- Firecracker ships a minor release about every 2 to 3 months (v1.15.0 2026-03-09, v1.16.0 2026-06-04, v1.17.0 2026-09-10, v1.18.0 2026-11-09), with patch releases in between. It needs read/write `/dev/kvm`. Its jailer needs root; running Firecracker directly does not.
- Kata ships about monthly (4.0.0 2026-07-20, 4.1.0 2026-08-21, 4.2.0 2026-09-15, 4.3.0 2026-10-20, 4.4.0 2026-11-17). It needs a container runtime (containerd or CRI-O) and `/dev/kvm`. Only the VMM can run unprivileged (runtime-rs QEMU and `clh-runtime-rs` shims); the shim and virtiofsd still run as root. No fully rootless Kata.
- Cloud Hypervisor ships a numbered release every 1 to 3 months (v52.0 2026-05-14, v53.0 2026-07-12, v54.0 2026-10-14, v55.0 2026-11-19), plus point releases. Its snapshot/restore is documented (`ch-remote snapshot` and `restore`, VM restored paused) and has a `clock_restore_mode` option. So it is a usable fallback VMM for snapshots. TODO(verify): run a snapshot and restore on the lab's tier before relying on it. Firecracker diff snapshots are still developer preview.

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
