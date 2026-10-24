#!/usr/bin/env bash
set -Eeuo pipefail

pubkey=/run/lab/control_authorized_key.pub
labkey=/tmp/lab-id_ed25519

[[ -s "$pubkey" ]] || { echo "Missing control login public key" >&2; exit 1; }
[[ -s "$labkey" ]] || { echo "Missing lab SSH private key; run ./lab up first" >&2; exit 1; }

install -d -m 0700 -o learner -g learner /home/learner/.ssh
install -o learner -g learner -m 0600 "$labkey" /home/learner/.ssh/id_ed25519
install -o learner -g learner -m 0600 /dev/null /home/learner/.ssh/authorized_keys
cat "$pubkey" > /home/learner/.ssh/authorized_keys
chown learner:learner /home/learner/.ssh/authorized_keys
chmod 0600 /home/learner/.ssh/authorized_keys

mkdir -p /run/sshd /run/lab
ln -sfn /home/learner/.ssh/id_ed25519 /run/lab/id_ed25519
ssh-keygen -A

exec /usr/sbin/sshd -D -e
