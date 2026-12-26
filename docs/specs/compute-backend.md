# lab-compute (microVM backend)

Status: the Lambda MicroVMs API works for the main operations ([modules/compute](../../modules/compute/README.md)). Fargate is not started.

Our own Go service that runs real Firecracker microVMs behind AWS-style APIs.

## Goals

1. **Lambda MicroVMs:** `create-microvm-image` builds a rootfs from a Dockerfile plus code zip, boots it and snapshots it; `run-microvm` restores the snapshot; idle suspend and resume.
2. **Fargate:** `RunTask` with the Fargate launch type runs the task's OCI image in a microVM (Firecracker or Kata) with awsvpc-style networking.
3. Optional: classic Lambda functions on microVMs.

## Routing and gating

Floci cannot delegate ECS or Lambda calls to an external backend.

- Needs KVM and the `standard` tier or higher ([tiers.md](tiers.md)). Otherwise fall back to Docker or Podman.

Routing, per goal. The first row is [accepted](../decisions/0015-microvm-routing-and-vsock.md); `TODO(decision)`: the others.

| Goal | Route |
| --- | --- |
| Lambda MicroVMs | `lab-compute` serves the API itself; the client's endpoint for this one service points at it. No Floci change. |
| Fargate `RunTask` | A proxy in front of Floci's ECS API, or a new executor contributed to Floci. |
| Classic Lambda | Optional. Floci's `kubernetes` executor with Kata, or an upstream change. |

For the first row, use `--endpoint-url` or `AWS_ENDPOINT_URL_LAMBDA_MICROVMS`. The variable name follows the SDK ID `Lambda Microvms`; the signing name is `lambda`; paths start with `/2025-09-09`. It works with boto3 1.45.8. `TODO(verify)`: the AWS CLI (2.35.10 or newer; the flake's 2.34.24 predates the service).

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

Shapes come from the AWS service model (`lambda-microvms`, 2025-09-09, in botocore); behaviour from the developer guide.

| Operation | State |
| --- | --- |
| `CreateMicrovmImage`, `UpdateMicrovmImage`, `GetMicrovmImage`, `ListMicrovmImages`, `DeleteMicrovmImage` | works; each update builds a new version |
| `GetMicrovmImageVersion`, `ListMicrovmImageVersions`, `UpdateMicrovmImageVersion`, `DeleteMicrovmImageVersion` | works; `TODO(verify)`: how AWS numbers versions |
| `RunMicrovm`, `GetMicrovm`, `ListMicrovms`, `SuspendMicrovm`, `ResumeMicrovm`, `TerminateMicrovm` | works, with idle policy and lifecycle hooks |
| `CreateMicrovmAuthToken`, `ListManagedMicrovmImages` | works |
| `ListMicrovmImageBuilds`, `GetMicrovmImageBuild`, `ListManagedMicrovmImageVersions`, tags, `CreateMicrovmShellAuthToken` | not yet: 501 |
| `RunTask` (Fargate) | `TODO(decision)` supported fields |

## Design

- **Build:** download the zip from S3, `podman build`, export to ext4 with `lab-guest` as first process, boot, wait for the `ready` hook, snapshot.
- **Run:** copy the disk (a reflink where possible), map the image's memory file, set the guest clock, call the `run` hook.
- **Paths:** the disk and the vsock socket are relative in the snapshot, and each Firecracker runs in its microVM's directory. So one snapshot serves many microVMs.
- **Suspend:** a new full snapshot in the microVM's directory; Firecracker exits.
- **Network:** proxy, vsock, `lab-guest`, then the application's port. Tokens are JWE.
- **Lifecycle:** `./lab up compute` runs it in the background; see the [module contract](module-contract.md).
- **State:** `images.json`. MicroVMs do not survive a restart of `lab-compute`.

`TODO(decision)`: disk limits and garbage collection. A suspended microVM costs its memory size in disk.

## Open decisions

- `TODO(decision)`: VMM. Firecracker first; Cloud Hypervisor if snapshots are painful.
- `TODO(decision)`: Firecracker or Kata for Fargate.
- `TODO(decision)`: outbound network without root (a user-mode stack over vsock, or pasta).
- `TODO(decision)`: guest kernel source and updates.
- `TODO(decision)`: image build tool.
- `TODO(verify)`: Firecracker and Kata release cadence.
- `TODO(verify)`: snapshot restore support on ARM.

## First spike

Done: one Firecracker microVM from a Dockerfile image, snapshot, then restore. Then the Lambda MicroVMs API. Next Fargate `RunTask`.

Findings (Firecracker 1.15.1, guest kernel 6.1.155, x86_64, 1 vCPU, 128 MiB):

- No root needed with access to `/dev/kvm` and no network.
- The rootfs comes from `podman export` and `mkfs.ext4 -d` inside `podman unshare`.
- A full snapshot writes all guest memory to disk.
- The rootfs is not in the snapshot: restore needs it at the same path, unchanged.
- Spike choices, not decisions: Podman builds the image; the kernel is the Firecracker CI build pinned in `flake.nix`.

`TODO(verify)`: the spike on aarch64.

## Not planned

Flintlock. We drive Firecracker directly.
