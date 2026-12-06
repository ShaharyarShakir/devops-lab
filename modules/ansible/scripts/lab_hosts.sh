#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
CONFIG_DIR="$ROOT/.lab/config"
HOSTS_CONFIG="$CONFIG_DIR/hosts.yml"
INVENTORY_LAB="$ROOT/inventory/lab/hosts.yml"
INVENTORY_LOCAL="$ROOT/inventory/local/hosts.yml"
INVENTORY_SEMAPHORE="$ROOT/inventory/semaphore/hosts.yml"
COMPOSE_FILE="$ROOT/compose.yml"

fail() { printf 'error: %s\n' "$*" >&2; exit 1; }

ensure_config() {
  mkdir -p "$CONFIG_DIR"
  if [[ ! -f "$HOSTS_CONFIG" ]]; then
    cat > "$HOSTS_CONFIG" << 'YAML'
# Source of truth for lab hosts
hosts:
  atlas:
    port: 2226
    user: learner
    groups:
      - linux
  beacon:
    port: 2227
    user: learner
    groups:
      - linux
      - web
  ledger:
    port: 2228
    user: learner
    groups:
      - linux
      - database
  vaultbox:
    port: 2229
    user: learner
    groups:
      - linux
      - secrets
YAML
  fi
}

get_host_port() {
  local name="$1"
  awk -v h="$name" '
    $0 ~ "^[[:space:]]*" h ":[[:space:]]*$" { inhost=1; next }
    inhost && /^[[:space:]]*[a-z0-9][a-z0-9-]*:[[:space:]]*$/ { inhost=0 }
    inhost && $0 ~ /^[[:space:]]*port:[[:space:]]*/ {
      sub(/^[[:space:]]*port:[[:space:]]*/, "", $0)
      gsub(/#.*/, "", $0)
      gsub(/[[:space:]]+$/, "", $0)
      print $0
      exit
    }
  ' "$HOSTS_CONFIG"
}

get_all_hosts() {
  awk '
    /^hosts:[[:space:]]*$/ { inhosts=1; next }
    inhosts && /^[^ ]/ { inhosts=0 }
    inhosts && /^[[:space:]]{2}[a-z0-9]/ {
      line=$0; sub(/^[[:space:]]+/, "", line); sub(/:.*$/, "", line);
      if (line != "vars" && line != "children") print line
    }
  ' "$HOSTS_CONFIG" | grep -v '^$' | sort -u
}

get_host_groups() {
  local name="$1"
  awk -v h="$name" '
    $0 ~ "^[[:space:]]*" h ":[[:space:]]*$" { inhost=1; next }
    inhost && /^[[:space:]]{2}[a-z0-9][a-z0-9-]*:/ && $0 !~ /^[[:space:]]{4}/ { inhost=0; exit }
    inhost && /groups/ { ing=1; next }
    ing && $0 ~ /^[[:space:]]*-[[:space:]]*/ {
      gsub(/^[[:space:]]*-[[:space:]]*/, "", $0); gsub(/[[:space:]]+$/, "", $0); gsub(/#.*/, "", $0);
      if ($0 != "") print $0
    }
    ing && inhost && $0 ~ /^[[:space:]]{4}[a-zA-Z]/ && $0 !~ /^[[:space:]]*-/ { ing=0 }
  ' "$HOSTS_CONFIG"
}

cmd_hosts() {
  ensure_config
  echo "Lab hosts:"
  local h port groups
  while IFS= read -r h; do
    [[ -z "$h" ]] && continue
    port="$(get_host_port "$h")"
    groups="$(get_host_groups "$h" | tr '\n' ',' | sed 's/,$//')"
    printf '  %s\tport=%s\tuser=%s\tgroups=[%s]\n' "$h" "$port" "learner" "$groups"
  done < <(get_all_hosts | sort)
}

cmd_inventory() {
  local pc="podman-compose"
  command -v podman-compose >/dev/null 2>&1 || pc="/nix/store/6k26m2k98dzjg242kjphq63jzjad1v5n-podman-compose-1.5.0/bin/podman-compose"
  (cd "$ROOT" && "$pc" -f compose.yml run --rm --no-deps --entrypoint ansible-inventory forge -i inventory/lab/hosts.yml --graph)
}

main() {
  local cmd="${1:-}"
  if (($#)); then shift; fi
  case "$cmd" in
    hosts) cmd_hosts "$@" ;;
    inventory) cmd_inventory "$@" ;;
    *) fail "unknown command: $cmd" ;;
  esac
}

main "$@"
