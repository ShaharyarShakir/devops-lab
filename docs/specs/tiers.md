# Tiers

Status: draft. `lab doctor` does not detect tiers yet.

## Detection

`lab doctor` reads RAM, CPU, disk, KVM, GPU and architecture, then picks a tier.

- `TODO(decision)`: RAM tolerance. An "8 GB" machine can report about 7.3 GiB.
- `TODO(decision)`: minimum CPU and free disk per tier.
- `TODO(decision)`: whether total or available RAM counts.
- `TODO(decision)`: behaviour below the lite tier.
- `TODO(decision)`: manual override.

## Tiers

| ID | RAM | Adds |
| --- | --- | --- |
| `lite` | 8 GB | containers, Ansible, CI, Terraform + Floci (Docker-backed), single-node k3d |
| `standard` | 16 GB | multi-node k3d, GitOps, observability, MLOps, Kata, 1-3B LLMs |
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
