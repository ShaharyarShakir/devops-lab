#!/usr/bin/env bash
set -euo pipefail
pubkey=/run/lab/id_ed25519.pub
if [[ ! -s "$pubkey" ]]; then echo "Missing $pubkey; run ./lab up first." >&2; exit 1; fi
install -o learner -g learner -m 0600 /dev/null /home/learner/.ssh/authorized_keys
cat "$pubkey" > /home/learner/.ssh/authorized_keys
chown learner:learner /home/learner/.ssh/authorized_keys
chmod 0600 /home/learner/.ssh/authorized_keys
mkdir -p /run/sshd
exec /usr/sbin/sshd -D -e
