#!/usr/bin/env bash
# Build or run lab-compute for './lab up compute'. Usage: service.sh build|run
set -euo pipefail

repo="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$repo"

# Firecracker and the guest kernel come from the Nix shell.
if [[ -z "${LAB_VMLINUX:-}" ]] || ! command -v firecracker >/dev/null; then
  command -v nix >/dev/null || {
    echo 'error: Nix is required for Firecracker and the guest kernel; install Nix with flakes enabled' >&2
    exit 1
  }
  exec nix develop "$repo#compute" -c "$repo/modules/compute/service.sh" "$@"
fi

case "${1:-}" in
  build)
    go build -C cli -o bin/lab-compute ./cmd/lab-compute
    CGO_ENABLED=0 go build -C cli -o bin/lab-guest ./cmd/lab-guest
    ;;
  run) exec cli/bin/lab-compute ;;
  *)
    echo 'usage: service.sh build|run' >&2
    exit 2
    ;;
esac
