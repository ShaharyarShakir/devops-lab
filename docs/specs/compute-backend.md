# lab-compute (microVM backend)

Status: the first spike works ([modules/compute](../../modules/compute/README.md)). The service is not started; most of it is undecided.

Our own Go service that runs real Firecracker microVMs behind AWS-style APIs.

## Goals

1. **Lambda MicroVMs:** `create-microvm-image` builds a rootfs from a Dockerfile plus code zip, boots it and snapshots it; `run-microvm` restores the snapshot; idle suspend and resume.
2. **Fargate:** `RunTask` with the Fargate launch type runs the task's OCI image in a microVM (Firecracker or Kata) with awsvpc-style networking.
3. Optional: classic Lambda functions on microVMs.

## Routing and gating

Floci cannot delegate ECS or Lambda calls to an external backend.

- Needs KVM and the `full` tier or higher ([tiers.md](tiers.md)). Otherwise fall back to Docker or Podman.

Proposed routing, per goal. `TODO(decision)`: accept it.

| Goal | Route |
| --- | --- |
| Lambda MicroVMs | `lab-compute` serves the API itself; the client's endpoint for this one service points at it. No Floci change. |
| Fargate `RunTask` | A proxy in front of Floci's ECS API, or a new executor contributed to Floci. |
| Classic Lambda | Optional. Floci's `kubernetes` executor with Kata, or an upstream change. |

For the first row, use `--endpoint-url` or `AWS_ENDPOINT_URL_LAMBDA_MICROVMS`. The variable name follows the SDK ID `Lambda Microvms`; the signing name is `lambda`; paths start with `/2025-09-09`. `TODO(verify)`: the variable with the AWS CLI (2.35.10 or newer; the flake's 2.34.24 predates the service).

## Delegation findings

Read from source on 2026-12-15, not run.

[Floci 2.6.0](https://github.com/floci-io/floci/tree/2.6.0):

- Lambda has a fixed set of executors, `docker`, `kubernetes` and `process` (`FLOCI_SERVICES_LAMBDA_EXECUTOR`); any other value stops startup. There is no plugin or remote executor.
- The `kubernetes` executor sets no `runtimeClassName`. An admission policy that adds Kata's is untested. `TODO(verify)`.
- ECS runs tasks through the Docker API, or as stubs with `mock`. There is no other executor.
- Lambda MicroVMs is state only: `RunMicrovm` records `RUNNING` and starts nothing.
- The Docker host can be changed. Implementing the Docker API in `lab-compute` would catch every Floci container, not just Fargate tasks. Not proposed.

[AWS Emulator](https://github.com/aws/aws-emulator):

- Its Lambda MicroVMs service covers run, suspend, resume and auth tokens, but runs guests in an in-process interpreter, not in a VM. It is a useful API reference.
- `TODO(verify)`: whether its ECS or Lambda can use an external backend.

## API surface

| Operation | Notes |
| --- | --- |
| `create-microvm-image` | `TODO(verify)` shapes against the AWS CLI reference |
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

Done: one Firecracker microVM from a Dockerfile image, snapshot, then restore. Next the Lambda MicroVMs API, then Fargate `RunTask`.

Findings (Firecracker 1.15.1, guest kernel 6.1.155, x86_64, 1 vCPU, 128 MiB):

- No root needed with access to `/dev/kvm` and no network.
- The rootfs comes from `podman export` and `mkfs.ext4 -d` inside `podman unshare`.
- A full snapshot writes all guest memory to disk.
- The rootfs is not in the snapshot: restore needs it at the same path, unchanged.
- Spike choices, not decisions: Podman builds the image; the kernel is the Firecracker CI build pinned in `flake.nix`.

`TODO(verify)`: the spike on aarch64.

## Not planned

Flintlock. We drive Firecracker directly.
