#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"

fail() { printf 'error: %s\n' "$*" >&2; exit 1; }

cmd_inventory() {
  local pc="podman-compose"
  command -v podman-compose >/dev/null 2>&1 || pc="/nix/store/6k26m2k98dzjg242kjphq63jzjad1v5n-podman-compose-1.5.0/bin/podman-compose"
  (cd "$ROOT" && "$pc" -f compose.yml run --rm --no-deps --entrypoint ansible-inventory forge -i inventory/lab/hosts.yml --graph)
}

main() {
  local cmd="${1:-}"
  if (($#)); then shift; fi
  case "$cmd" in
    inventory) cmd_inventory "$@" ;;
    *) fail "unknown command: $cmd" ;;
  esac
}

main "$@"
