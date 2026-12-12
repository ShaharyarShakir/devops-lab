# compute

Spike for [lab-compute](../../docs/specs/compute-backend.md): one Firecracker microVM from a Dockerfile image, snapshot, then restore. Not a lab module yet: no `up` or `down`, no exercises.

Needs `/dev/kvm` and rootless Podman. No root, no network.

```sh
nix develop .#compute -c sh -c 'go build -C cli -o bin/compute-spike ./cmd/compute-spike && cli/bin/compute-spike'
```

It builds [Dockerfile](Dockerfile) into an ext4 image, boots it, snapshots it, kills Firecracker and restores in a new process. The guest [init](init) counts in memory, so a count that continues shows the restore worked.

Files are written to `.lab/compute/`: `rootfs.ext4`, `vm.state`, `vm.mem`, `boot.log`, `restore.log`.
