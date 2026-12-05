#!/usr/bin/env bash
set +e
ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

CONFIG="$ROOT/.lab/config/hosts.yml"
BACKUP=$(mktemp)
cp "$CONFIG" "$BACKUP"

./lab hosts | grep -q atlas || exit 1
./lab hosts | grep -q beacon || exit 1
./lab hosts | grep -q ledger || exit 1
./lab hosts | grep -q vaultbox || exit 1

./lab regenerate-inventory >/dev/null 2>&1

bash "$ROOT/scripts/lab_hosts.sh" add-host testnode >/dev/null 2>&1
./lab hosts | grep -q testnode || exit 1

bash "$ROOT/scripts/lab_hosts.sh" regenerate-inventory >/dev/null 2>&1
grep -q testnode inventory/lab/hosts.yml || exit 1
grep -q testnode inventory/local/hosts.yml || exit 1
grep -q testnode inventory/semaphore/hosts.yml || exit 1

printf "yes\n" | bash "$ROOT/scripts/lab_hosts.sh" remove-host testnode >/dev/null 2>&1
if ./lab hosts | grep -q testnode; then exit 1; fi

cp "$BACKUP" "$CONFIG"
bash "$ROOT/scripts/lab_hosts.sh" regenerate-inventory >/dev/null 2>&1
echo "OK"
exit 0
