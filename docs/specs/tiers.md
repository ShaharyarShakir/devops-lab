# Tiers

Status: `lab doctor` detects the tier. Modules do not enforce it yet.

## Detection

`lab doctor` prints RAM, CPUs, free disk (home directory), KVM, GPU and architecture, then the tier.

- Total RAM alone picks the tier, with 10% slack: 7.3 GiB counts as 8 GB.
- Fewer than 4 CPUs or less than 20 GiB free disk only warns.
- Below lite: no tier and a warning; exit status stays 0.
- `LAB_TIER=<id>` forces a tier; an unknown ID is an error.
- `TODO(verify)`: minimum CPU and free disk per tier, by measuring the labs.

## Tiers

| ID | RAM | Adds |
| --- | --- | --- |
| `lite` | 8 GB | containers, Ansible, CI, Terraform + Floci (Docker-backed), single-node kind |
| `standard` | 16 GB | multi-node kind, GitOps, observability, MLOps, Kata, 1-3B LLMs |
| `full` | 32 GB | whole core, libvirt VMs, KubeVirt, `lab-compute` (needs KVM), 7B LLMs, Incident Simulator |
| `pro` | 64 GB | VMs as k8s nodes, multi-cluster, Kubeflow |
| `max` | 128 GB+ | everything in parallel, classroom mode, GPU |

The ID `max` is a proposal; the others come from the plan.

## Rules

- Tiers are cumulative.
- Modules scale within a tier.
- A module beyond the tier is refused with a message saying what is missing.
- KVM is a separate requirement: no KVM means no microVMs or VMs, whatever the RAM.
- Re-running `doctor` after an upgrade unlocks the next tier. Progress carries over.
- `TODO(verify)`: whether Kata fits the `standard` tier under rootless Podman.
