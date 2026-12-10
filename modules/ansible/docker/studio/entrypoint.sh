#!/usr/bin/env bash
set -Eeuo pipefail

source_key=/run/lab-source/id_ed25519
studio_key=/run/lab/id_ed25519

if [[ ! -s "$source_key" ]]; then
  echo "Missing lab SSH key. Run ./lab up first." >&2
  exit 1
fi

install -d -o coder -g coder -m 0700 /run/lab
install -o coder -g coder -m 0600 "$source_key" "$studio_key"

# Run the browser IDE without root privileges.
exec setpriv \
  --reuid=coder \
  --regid=coder \
  --init-groups \
  env HOME=/home/coder PASSWORD="$PASSWORD" \
  code-server \
    --bind-addr 0.0.0.0:8443 \
    --auth password \
    /workspace
