#!/usr/bin/env bash
# Prove every exercise of a module: its checks fail as shipped and pass with the
# solution. Usage: bash exercises/test.sh MODULE It writes workspace/ and progress, so it refuses to touch yours.
set -euo pipefail

repo="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"

fail() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

module="${1:-}"
[[ -n "$module" && -d "$repo/exercises/$module" ]] || fail "name a module under exercises/, for example: bash exercises/test.sh ansible"

for path in "$repo/workspace" "$repo/.lab/progress.yaml"; do
  [[ ! -e "$path" ]] || fail "$path exists; run this test in a fresh worktree, so your own work is safe"
done

for dir in "$repo"/exercises/"$module"/*/; do
  name="$(basename "$dir")"
  id="$module/$name"
  echo "== $id"
  "$repo/lab" reset "$id"
  if output="$("$repo/lab" verify "$id" 2>&1)"; then
    fail "$id passes before it is solved"
  fi
  # A check must fail, not the runner.
  [[ "$output" == *'Not yet:'* ]] || fail "$id could not be checked: $output"
  cp -R "$repo/solutions/$module/$name/." "$repo/workspace/$module/$name/"
  "$repo/lab" verify "$id" || fail "$id does not pass with its solution"
  "$repo/lab" reset "$id"
done
echo "All exercises proven."
