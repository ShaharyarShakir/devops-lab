# lab-compute (microVM backend)

Status: not started. Comes after v0.1. Most of it is undecided.

Our own Go service that runs real Firecracker microVMs behind AWS-style APIs.

## Goals

1. **Lambda MicroVMs:** `create-microvm-image` builds a rootfs from a Dockerfile plus code zip, boots it and snapshots it; `run-microvm` restores the snapshot; idle suspend and resume.
2. **Fargate:** `RunTask` with the Fargate launch type runs the task's OCI image in a microVM (Firecracker or Kata) with awsvpc-style networking.
3. Optional: classic Lambda functions on microVMs.

## Routing and gating

- Floci or AWS Emulator receive ECS and Lambda calls and route them to `lab-compute`.
- Needs KVM and the `full` tier or higher ([tiers.md](tiers.md)). Otherwise fall back to Docker or Podman.
- `TODO(verify)`: whether Floci and AWS Emulator can delegate to an external backend at all, and how.
- `TODO(verify)`: whether Floci's "Lambda MicroVMs" (listed since 1.7.0) is real or a stub.

## API surface

| Operation | Notes |
| --- | --- |
| `create-microvm-image` | `TODO(verify)` real AWS request and response shapes |
| `run-microvm` | `TODO(verify)` |
| suspend / resume | `TODO(verify)` operation names |
| `RunTask` (Fargate) | `TODO(decision)` supported fields |

`TODO(decision)`: transport, authentication, state store.

## Lifecycle (proposal)

```text
build rootfs -> boot -> snapshot -> restore -> running <-> suspended -> terminated
```

`TODO(decision)`: idle timeout, snapshot storage and size limits, garbage collection, failure states.

## Open decisions

- `TODO(decision)`: VMM. Firecracker first; Cloud Hypervisor if snapshots are painful.
- `TODO(decision)`: Firecracker or Kata for Fargate.
- `TODO(decision)`: networking (tap devices, CNI) and what needs root on the host.
- `TODO(decision)`: guest kernel source and updates.
- `TODO(decision)`: image build tool.
- `TODO(verify)`: Firecracker and Kata release cadence.
- `TODO(verify)`: snapshot restore support on ARM.

## First spike

One Firecracker microVM from a Dockerfile image: snapshot, then restore. Then the Lambda MicroVMs API, then Fargate `RunTask`.

## Not planned

Flintlock. We drive Firecracker directly.
