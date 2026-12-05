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

validate_hostname() {
  local name="$1"
  if [[ ! "$name" =~ ^[a-z0-9]([a-z0-9-]*[a-z0-9])?$ ]]; then
    fail "Invalid host name: $name"
  fi
  if ((${#name} > 63)); then
    fail "Invalid host name (too long): $name"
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

host_exists() {
  local name="$1" h
  while IFS= read -r h; do
    [[ -z "$h" ]] && continue
    [[ "$h" == "$name" ]] && return 0
  done < <(get_all_hosts)
  return 1
}

get_used_ports() {
  awk '
    /^[[:space:]]*port:[[:space:]]*/ {
      line=$0; sub(/^[[:space:]]*port:[[:space:]]*/, "", line); gsub(/#.*/, "", line);
      gsub(/[[:space:]]+$/, "", line); gsub(/[[:space:]]+/, "", line);
      if (line ~ /^[0-9]+$/) print line
    }
  ' "$HOSTS_CONFIG" | sort -u
}

allocate_port() {
  local preferred="${1:-}"
  if [[ -n "$preferred" ]]; then
    local used
    while IFS= read -r used; do
      [[ -z "$used" ]] && continue
      [[ "$used" == "$preferred" ]] && fail "Port $preferred already in use"
    done < <(get_used_ports)
    if (( preferred < 1 || preferred > 65535 )); then fail "Invalid port: $preferred"; fi
    echo "$preferred"; return
  fi
  local p used is_used
  for p in {2230..2299}; do
    is_used=0
    while IFS= read -r used; do
      [[ -z "$used" ]] && continue
      [[ "$used" == "$p" ]] && { is_used=1; break; }
    done < <(get_used_ports)
    (( is_used == 0 )) && { echo "$p"; return; }
  done
  for p in {2226..9999}; do
    is_used=0
    while IFS= read -r used; do
      [[ -z "$used" ]] && continue
      [[ "$used" == "$p" ]] && { is_used=1; break; }
    done < <(get_used_ports)
    (( is_used == 0 )) && { echo "$p"; return; }
  done
  fail "No available ports"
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

get_all_groups() {
  { echo "linux"; awk '/^[[:space:]]*-[[:space:]]*/ { gsub(/^[[:space:]]*-[[:space:]]*/,"",$0); gsub(/[[:space:]]+$/,"",$0); gsub(/#.*/,"",$0); if($0!="") print $0 }' "$HOSTS_CONFIG"; } | grep -v '^$' | sort -u
}


generate_inventories() {
  ensure_config
  local tmp_lab tmp_local tmp_sem
  tmp_lab="$(mktemp)"; tmp_local="$(mktemp)"; tmp_sem="$(mktemp)"
  {
    echo "all:"
    echo "  vars:"
    echo "    ansible_user: learner"
    echo "    ansible_ssh_private_key_file: /run/lab/id_ed25519"
    echo "    ansible_python_interpreter: /usr/bin/python3"
    echo "  children:"
    local group h g has_group
    while IFS= read -r group; do
      [[ -z "$group" ]] && continue
      echo "    ${group}:"
      echo "      hosts:"
      while IFS= read -r h; do
        [[ -z "$h" ]] && continue
        if [[ "$group" == "linux" ]]; then
          echo "        ${h}:"
        else
          has_group=0
          while IFS= read -r g; do
            [[ -z "$g" ]] && continue
            [[ "$g" == "$group" ]] && { has_group=1; break; }
          done < <(get_host_groups "$h")
          (( has_group == 1 )) && echo "        ${h}:"
        fi
      done < <(get_all_hosts | sort)
    done < <(get_all_groups)
  } > "$tmp_lab"

  {
    echo "all:"
    echo "  vars:"
    echo "    ansible_user: learner"
    echo "    ansible_ssh_private_key_file: .lab/ssh/id_ed25519"
    echo "    ansible_python_interpreter: /usr/bin/python3"
    echo "    ansible_ssh_common_args: \"-o StrictHostKeyChecking=no\""
    echo "  children:"
    local group h g has_group port
    while IFS= read -r group; do
      [[ -z "$group" ]] && continue
      echo "    ${group}:"
      echo "      hosts:"
      while IFS= read -r h; do
        [[ -z "$h" ]] && continue
        port="$(get_host_port "$h")"
        if [[ "$group" == "linux" ]]; then
          echo "        ${h}: { ansible_host: 127.0.0.1, ansible_port: ${port} }"
        else
          has_group=0
          while IFS= read -r g; do
            [[ -z "$g" ]] && continue
            [[ "$g" == "$group" ]] && { has_group=1; break; }
          done < <(get_host_groups "$h")
          (( has_group == 1 )) && echo "        ${h}: { ansible_host: 127.0.0.1, ansible_port: ${port} }"
        fi
      done < <(get_all_hosts | sort)
    done < <(get_all_groups)
  } > "$tmp_local"

  {
    echo "all:"
    echo "  vars:"
    echo "    ansible_user: learner"
    echo "    ansible_python_interpreter: /usr/bin/python3"
    echo "  children:"
    local group h g has_group
    while IFS= read -r group; do
      [[ -z "$group" ]] && continue
      echo "    ${group}:"
      echo "      hosts:"
      while IFS= read -r h; do
        [[ -z "$h" ]] && continue
        if [[ "$group" == "linux" ]]; then
          echo "        ${h}:"
        else
          has_group=0
          while IFS= read -r g; do
            [[ -z "$g" ]] && continue
            [[ "$g" == "$group" ]] && { has_group=1; break; }
          done < <(get_host_groups "$h")
          (( has_group == 1 )) && echo "        ${h}:"
        fi
      done < <(get_all_hosts | sort)
    done < <(get_all_groups)
  } > "$tmp_sem"

  mv -f "$tmp_lab" "$INVENTORY_LAB"
  mv -f "$tmp_local" "$INVENTORY_LOCAL"
  mv -f "$tmp_sem" "$INVENTORY_SEMAPHORE"
}


generate_compose() {
  ensure_config
  local tmp
  tmp="$(mktemp)"
  {
    echo "services:"
    local h port
    while IFS= read -r h; do
      [[ -z "$h" ]] && continue
      port="$(get_host_port "$h")"
      cat << COMPOSE_EOF
  ${h}:
    build: ./docker/host
    image: ansible-lab-host:local
    hostname: ${h}
    environment:
      LAB_HOSTNAME: ${h}
    volumes:
      - ./.lab/ssh/id_ed25519.pub:/run/lab/id_ed25519.pub:ro
    ports:
      - "127.0.0.1:${port}:22"
    networks:
      - lab
    restart: unless-stopped

COMPOSE_EOF
    done < <(get_all_hosts | sort)
    cat << 'EOF'
  forge:
    build: ./docker/ansible
    image: ansible-lab-forge:local
    working_dir: /workspace
    volumes:
      - .:/workspace
      - ./.lab/ssh/id_ed25519:/run/lab/id_ed25519:ro
    networks:
      - lab
    entrypoint: ["ansible"]

  control:
    build: ./docker/control
    image: localhost/ansible-lab-control:local
    hostname: control
    working_dir: /workspace
    volumes:
      - .:/workspace
      - ./.lab/ssh/id_ed25519:/tmp/lab-id_ed25519:ro
      - ./.lab/ssh/control_ed25519.pub:/run/lab/control_authorized_key.pub:ro
    ports:
      - "127.0.0.1:2225:22"
    networks:
      - lab
    restart: unless-stopped
    entrypoint: ["/usr/local/bin/control-entrypoint"]

  semaphore:
    image: docker.io/semaphoreui/semaphore:v2.19.12
    restart: unless-stopped
    ports:
      - "127.0.0.1:3000:3000"
    volumes:
      - semaphore-data:/var/lib/semaphore
      - .:/workspace:ro
    environment:
      SEMAPHORE_DB_DIALECT: sqlite
      SEMAPHORE_DB_PATH: /var/lib/semaphore
      SEMAPHORE_ADMIN: admin
      SEMAPHORE_ADMIN_NAME: Admin
      SEMAPHORE_ADMIN_EMAIL: admin@localhost
      SEMAPHORE_ADMIN_PASSWORD: ${SEMAPHORE_ADMIN_PASSWORD:?Set it in .env}
      SEMAPHORE_ACCESS_KEY_ENCRYPTION: ${SEMAPHORE_ACCESS_KEY_ENCRYPTION:?Set it in .env}
    networks:
      - lab
  
  studio:
    build: ./docker/studio
    image: localhost/ansible-lab-studio:local
    restart: unless-stopped
    user: "0:0"
    ports:
      - "127.0.0.1:8443:8443"
    environment:
      PASSWORD: ${STUDIO_PASSWORD:?Set it in .env}
    volumes:
      - .:/workspace
      - ./.lab/ssh/id_ed25519:/run/lab-source/id_ed25519:ro
      - studio-ssh:/run/lab
    working_dir: /workspace
    networks:
      - lab

networks:
  lab:
    name: ansible-lab

volumes:
  semaphore-data:
  studio-ssh:
EOF
  } > "$tmp"
  mv -f "$tmp" "$COMPOSE_FILE"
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

cmd_add_host() {
  ensure_config
  local name="$1"; shift || true
  local port=""
  while (($#)); do
    case "$1" in
      --port) shift; port="${1:-}"; shift || true ;;
      *) shift || true ;;
    esac
  done
  validate_hostname "$name"
  host_exists "$name" && fail "host $name already exists"
  port="$(allocate_port "$port")"
  mkdir -p "$CONFIG_DIR"
  cat >> "$HOSTS_CONFIG" << EOF

  ${name}:
    port: ${port}
    user: learner
    groups:
      - linux
EOF
  generate_inventories
  generate_compose || true
  echo "Added host ${name} (port ${port}, user learner, groups [linux])"
  echo "Inventories regenerated."
}

cmd_remove_host() {
  ensure_config
  local name="$1"
  host_exists "$name" || fail "host $name does not exist"
  local originals=" atlas beacon ledger vaultbox "
  if [[ "$originals" == *" $name "* ]]; then
    echo "Warning: $name is one of the original lab hosts (atlas/beacon/ledger/vaultbox)." >&2
    echo "Removing it will break existing working commands and expected behavior." >&2
  fi
  echo "You are about to remove host: $name"
  echo "Effects:"
  echo "  - Remove $name from host configuration (source of truth)"
  echo "  - Regenerate lab/local/Semaphore inventories"
  echo "  - The Compose service definition for this host remains in compose.yml if present"
  echo "  - No persistent volumes/SSH keys/unrelated containers will be removed by this command"
  echo ""
  if command -v podman >/dev/null 2>&1; then
    if podman ps --filter "name=ansible-lab_${name}_1" --format '{{.Names}}' 2>/dev/null | grep -q .; then
      echo "Host container appears to be running: ansible-lab_${name}_1" >&2
      echo "Removal could destroy a running host or its data." >&2
    fi
  fi
  local resp=""
  read -r -p 'Type "yes" to confirm removal: ' resp || true
  [[ "$resp" == "yes" ]] || { echo "Removal cancelled."; return; }
  local tmp
  tmp="$(mktemp)"
  awk -v h="$name" '
    BEGIN { skip=0 }
    $0 ~ "^[[:space:]]*" h ":[[:space:]]*$" { skip=1; next }
    skip && /^[[:space:]]*[a-z0-9][a-z0-9-]*:[[:space:]]*$/ { skip=0 }
    skip { next }
    { print }
  ' "$HOSTS_CONFIG" > "$tmp"
  mv -f "$tmp" "$HOSTS_CONFIG"
  generate_inventories
  generate_compose || true
  echo "Removed host $name"
  echo "Inventories regenerated."
}

cmd_regenerate_inventory() {
  ensure_config
  generate_inventories
  generate_compose || true
  echo "Inventories regenerated from host configuration."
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
    add-host) (($#>=1)) || fail "usage: add-host NAME [--port PORT]"; cmd_add_host "$@" ;;
    remove-host) (($#>=1)) || fail "usage: remove-host NAME"; cmd_remove_host "$@" ;;
    regenerate-inventory) cmd_regenerate_inventory "$@" ;;
    inventory) cmd_inventory "$@" ;;
    *) fail "unknown command: $cmd" ;;
  esac
}

main "$@"
