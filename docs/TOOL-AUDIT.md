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
- Jenkins 2.594 is the latest weekly release. GitHub also lists a `2.592.1-rc` LTS candidate as the newest tag.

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
| OpenBao | v2.7.3 (2026-11-19) | MPL-2.0 | KEEP | - |
| Vault | v2.2.2 (2026-11-12) | BUSL-1.1 | REPLACE | OpenBao |
| SOPS | v3.13.3 (2026-07-23) | MPL-2.0 | KEEP | - |
| age | v1.4.0 (2026-12-01) | BSD-3-Clause | KEEP | - |
| Trivy | v0.77.0 (2026-12-01) | Apache-2.0 | WATCH | Grype |
| Gitleaks | v8.30.1 (2026-03-21) | MIT | KEEP | - |
| cosign | v3.1.6 (2026-11-25) | Apache-2.0 | KEEP | - |
| Kyverno | v1.20.0 (2026-11-12) | Apache-2.0 | KEEP | - |
| Falco | 0.45.2 (2026-10-29) | Apache-2.0 | WATCH | - |
| Syft | v1.57.2 (2026-11-16) | Apache-2.0 | KEEP | - |
| Conftest | v0.71.1 (2026-10-06) | Apache-2.0 | KEEP | - |
| OPA | v1.23.2 (2026-12-09) | Apache-2.0 | KEEP | - |

- Vault is BUSL-1.1 (licensor IBM). OpenBao (MPL-2.0, OpenSSF) is the default; use Vault only for comparison. Keep the lab on the OpenBao API.
- Trivy was compromised in March 2026 (CVE-2026-33634): malicious binary v0.69.4, tags of `trivy-action` and `setup-trivy` force-pushed, and Docker Hub images v0.69.5 and v0.69.6. Never pin by tag. Pin actions to a full commit SHA (`trivy-action` v0.35.0 is `57a97c7e7821a5776cebc9bb87c984fa69cba8f1`; re-check it on the release page) and pin binaries by version plus checksum or digest. Never use `latest`. Verify the signature with cosign. Treat secrets used by unpinned runs from 2026-03-19 to 2026-03-24 as leaked. Sources: [Aqua](https://www.aquasec.com/blog/trivy-supply-chain-attack/), [advisory](https://github.com/aquasecurity/trivy/security/advisories/GHSA-69fq-xp46-6x23). Grype (not audited) is the fallback.
- Falco needs kernel access: the modern eBPF probe needs BTF and a BPF ring buffer (about kernel 5.8+) and capabilities such as CAP_SYS_BPF, CAP_SYS_PERFMON, CAP_SYS_RESOURCE and CAP_SYS_PTRACE (or privileged), plus host PID visibility. It cannot run inside a rootless Podman container, so run it as a rootful container or host service. Gate it behind a tier that allows this. TODO(verify): rootless Podman behavior and the exact capability set for the current release.
- Gitleaks has had no release since 2026-03 but the repository is active.
- GitHub reports Conftest as NOASSERTION but its LICENSE is Apache-2.0.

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
| MLflow | v3.18.1 (2026-12-09) | Apache-2.0 | KEEP | - |
| DVC | 3.67.1 (2026-03-31) | Apache-2.0 | WATCH | - |
| BentoML | v1.4.40 (2026-10-23) | Apache-2.0 | KEEP | - |
| FastAPI | 0.166.0 (2026-12-09) | MIT | KEEP | - |
| Kubeflow | manifests 26.10.0 (2026-11-06) | Apache-2.0 | WATCH | - |
| Ollama | v0.40.21 (2026-12-04) | MIT | KEEP | - |
| llama.cpp | v1.1.1 (2026-12-04) | MIT | KEEP | - |
| LiteLLM | v1.113.1 (2026-12-09) | MIT (enterprise/ dir proprietary) | WATCH | - |
| Langfuse | v4.97.0 (2026-12-10) | MIT (ee/ dirs proprietary) | WATCH | - |
| promptfoo | 0.127.0 (2026-12-02) | MIT | KEEP | - |
| pgvector | v1.0.0 (2026-12-08, tag) | PostgreSQL | KEEP | - |
| Qdrant | v1.20.3 (2026-12-01) | Apache-2.0 | KEEP | - |
| OpenCost | v1.121.5 (2026-11-25) | Apache-2.0 | KEEP | - |
| Infracost | v0.10.54 (2026-12-03) | Apache-2.0 | WATCH | - |
| dbt | dbt-core v2.0.15 (2026-12-03) | Apache-2.0 | KEEP | - |
| Dagster | 1.13.32 (2026-12-04) | Apache-2.0 | KEEP | - |
| Great Expectations | 1.25.0 (2026-11-12) | Apache-2.0 | WATCH | - |
| containerlab | v0.83.0 (2026-11-07) | BSD-3-Clause | KEEP | - |
| Mattermost | v12.1.1 (2026-12-01) | AGPL-3.0 / MIT builds (EE commercial) | WATCH | - |

- LiteLLM: MIT core. The `litellm/enterprise/` directory is under a separate commercial license (SSO, audit logs and similar). Use only the OSS proxy.
- Langfuse: MIT core. `ee/` directories are under a commercial license. Self-host without a license key; do not use Langfuse Cloud. The v4 stack needs ClickHouse, which is heavy for low tiers.
- Mattermost: source is AGPL-3.0 or commercial, the compiled builds from Mattermost are MIT, and enterprise features need a paid license. Running the official image is fine. Consider Zulip or Rocket.Chat only if this becomes a problem (not audited).
- Great Expectations: now under the `fivetran` org (moved from `great-expectations`). Apache-2.0. The paid GX Cloud is optional; use GX Core only.
- Kubeflow: `kubeflow/kubeflow` no longer holds code. Each subproject (Pipelines, Trainer, Katib, ...) releases separately; the version shown is `kubeflow/manifests`. Heavy; needs a Kubernetes tier.
- DVC: the repo is now `treeverse/dvc`. Last release 2026-03-31. Watch activity.
- Infracost: free CLI works offline for estimates, but the pricing API needs a free API key (cloud sign-up). Check before using.
- dbt: `dbt-labs/dbt-core` now redirects to `dbt-labs/dbt` (v2.x). TODO(verify): confirm the dbt-core v2 license terms before use.
- pgvector: tag v1.0.0; no GitHub release is published. Date is the tagged commit.
- No audited Ops Pack tool is archived.
