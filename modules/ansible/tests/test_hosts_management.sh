#!/usr/bin/env bash
# Host management gate: every ./lab command must exit as expected, including
# the commands that must fail. Needs a built CLI; no containers are touched.
set -uo pipefail
ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

CONFIG="$ROOT/.lab/config/hosts.yml"
BACKUP=$(mktemp)
cp "$CONFIG" "$BACKUP"
failures=0
out=""

restore() {
  cp "$BACKUP" "$CONFIG"
  ./lab regenerate-inventory >/dev/null 2>&1
  rm -f "$BACKUP"
}
trap restore EXIT

fail() {
  printf 'FAIL: %s\n' "$*" >&2
  failures=$((failures + 1))
}

# run WANT_STATUS COMMAND...: run ./lab, keep its output in $out, check the exit status.
run() {
  local want="$1" got
  shift
  out=$(./lab "$@" 2>&1 </dev/null)
  got=$?
  [[ "$got" -eq "$want" ]] || fail "./lab $* exited $got, want $want: $out"
}

# run_stdin INPUT WANT_STATUS COMMAND...: the same, with INPUT on stdin.
run_stdin() {
  local input="$1" want="$2" got
  shift 2
  out=$(printf '%s' "$input" | ./lab "$@" 2>&1)
  got=$?
  [[ "$got" -eq "$want" ]] || fail "./lab $* exited $got, want $want: $out"
}

# Capture the listing first: grep -q closing the pipe early would fail under pipefail.
has_host() {
  local listing
  listing=$(./lab hosts 2>/dev/null) || return 1
  grep -qw -- "$1" <<<"$listing"
}

# The original hosts are listed.
run 0 hosts
for host in atlas beacon ledger vaultbox; do
  has_host "$host" || fail "./lab hosts does not list $host"
done

run 0 regenerate-inventory

# Add, list, regenerate, remove.
run 0 add-host testnode
has_host testnode || fail "testnode missing after add-host"
run 0 regenerate-inventory
for inv in lab local semaphore; do
  grep -q testnode "inventory/$inv/hosts.yml" || fail "testnode missing from inventory/$inv/hosts.yml"
done

# Expected failures: each must exit 1 and change nothing.
run 1 add-host testnode
run 1 add-host atlas
run 1 add-host Bad_Name
run 1 add-host free-name --port 2226
run 1 add-host
run 1 remove-host nonexistent
run 1 remove-host
run 1 no-such-command
has_host free-name && fail "failed add-host free-name still added a host"

# Declining the prompt exits 0 and keeps the host.
run_stdin $'no\n' 0 remove-host testnode
has_host testnode || fail "testnode removed although removal was declined"

run_stdin $'yes\n' 0 remove-host testnode
has_host testnode && fail "testnode still listed after remove-host"

if [[ "$failures" -gt 0 ]]; then
  printf '%d check(s) failed\n' "$failures" >&2
  exit 1
fi
echo "OK"
