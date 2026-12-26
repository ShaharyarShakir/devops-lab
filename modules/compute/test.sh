#!/usr/bin/env bash
# End-to-end test of lab-compute: a real image, two microVMs, suspend and
# resume. Run it from the repository root, inside 'nix develop .#compute', with
# Floci up (./lab up aws).
set -Eeuo pipefail

repo="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
s3=http://127.0.0.1:4566
api=http://127.0.0.1:14568
bucket=lab-compute-test
work="$(mktemp -d)"
server=

fail() {
  printf 'FAIL: %s\n' "$*" >&2
  sed 's/^/  server: /' "$work/server.log" >&2 || true
  tail -n 15 "$work"/state/*/*/console.log >&2 2>/dev/null || true
  exit 1
}
cleanup() {
  if [[ -n "$server" ]]; then
    kill "$server" 2>/dev/null || true
    wait "$server" || true
  fi
  curl -s -o /dev/null -X DELETE "$s3/$bucket/app.zip" || true
  curl -s -o /dev/null -X DELETE "$s3/$bucket" || true
  rm -rf "$work"
}
trap cleanup EXIT
trap 'fail "line $LINENO: $BASH_COMMAND"' ERR

# call METHOD PATH [JSON]: any signature works.
call() {
  curl -sS --fail-with-body -X "$1" "$api/2025-09-09/$2" -H 'Authorization: AWS4-HMAC-SHA256 test' ${3:+-d "$3"}
}
# wait_for PATH STATE
wait_for() {
  local out state
  for _ in $(seq 300); do
    out="$(call GET "$1")"
    state="$(jq -r .state <<<"$out")"
    [[ "$state" == "$2" ]] && return 0
    case "$state" in CREATE_FAILED | UPDATE_FAILED | TERMINATED) break ;; esac
    sleep 0.5
  done
  call GET "$1/versions" >&2 || true
  fail "$1 is $out, want $2"
}
# visit ID: a request to the application through the endpoint.
visit() {
  local endpoint token out
  endpoint="$(call GET "microvms/$1" | jq -r .endpoint)"
  token="$(call POST "microvms/$1/auth-token" '{"expirationInMinutes":5,"allowedPorts":[{"port":8080}]}' | jq -r '.authToken["X-aws-proxy-auth"]')"
  out="$(curl -sS --max-time 30 --fail-with-body --cacert "$work/state/endpoint.pem" "https://$endpoint/" -H "X-aws-proxy-auth: $token")" ||
    fail "$endpoint answered: $out"
  printf '%s\n' "$out"
}
# expect JSON FILTER WHAT
expect() { jq -e "$2" <<<"$1" >/dev/null || fail "$3: $1"; }

cd "$repo"
go build -C cli -o bin/lab-compute ./cmd/lab-compute
CGO_ENABLED=0 go build -C cli -o bin/lab-guest ./cmd/lab-guest

(cd modules/compute/example && zip -q "$work/app.zip" Dockerfile app.py)
curl -sS --fail-with-body -o /dev/null -X PUT "$s3/$bucket"
curl -sS --fail-with-body -o /dev/null -T "$work/app.zip" "$s3/$bucket/app.zip"

cli/bin/lab-compute -state "$work/state" -listen 127.0.0.1:14568 -endpoints 127.0.0.1:14569 >"$work/server.log" 2>&1 &
server=$!
for _ in $(seq 50); do
  curl -s -o /dev/null "$api/health" && break
  kill -0 "$server" 2>/dev/null || fail 'lab-compute stopped'
  sleep 0.1
done

echo 'build an image'
# config GREETING: what create and update have in common.
config() {
  printf '%s' '
  "baseImageArn": "arn:aws:lambda:us-east-1:aws:microvm-image:al2023-1",
  "buildRoleArn": "arn:aws:iam::000000000000:role/build", "codeArtifact": {"uri": "s3://'"$bucket"'/app.zip"},
  "environmentVariables": {"GREETING": "'"$1"'"},
  "hooks": {"port": 9000,
    "microvmHooks": {"run": "ENABLED", "suspend": "ENABLED", "resume": "ENABLED", "terminate": "ENABLED"},
    "microvmImageHooks": {"ready": "ENABLED", "validate": "ENABLED"}}'
}
call POST microvm-images "{\"name\": \"test\", $(config hello)}" >/dev/null
wait_for microvm-images/test CREATED

echo 'run two microVMs'
run() {
  call POST microvms '{"imageIdentifier": "test", "runHookPayload": "'"$1"'",
    "idlePolicy": {"maxIdleDurationSeconds": 900, "suspendedDurationSeconds": 900, "autoResumeEnabled": true}}' | jq -r .microvmId
}
one="$(run one)"
two="$(run two)"
wait_for "microvms/$one" RUNNING
wait_for "microvms/$two" RUNNING
out="$(visit "$one")"
expect "$out" '.count == 1 and .payload == "one" and .greeting == "hello" and .user == 65534 and .hooks == ["ready", "run"]' 'first request'
expect "$out" "(.time - $(date +%s)) | fabs < 5" 'guest clock'
visit "$one" >/dev/null
expect "$(visit "$two")" '.count == 1 and .payload == "two"' 'the microVMs share state'

# Several times: what a restore can break depends on the moment of the snapshot.
echo 'suspend, then resume by a request, eight times'
for n in $(seq 3 10); do
  call POST "microvms/$one/suspend" >/dev/null
  wait_for "microvms/$one" SUSPENDED
  expect "$(visit "$one")" ".count == $n and (.hooks | last) == \"resume\"" 'memory was lost'
done

echo 'the console still works'
requests="$(visit "$one" | jq .count)"
logged=0
for _ in $(seq 50); do
  logged="$(grep -c '"GET / ' "$work/state/vms/$one/console.log" || true)"
  [[ "$logged" == "$requests" ]] && break
  sleep 0.1
done
[[ "$logged" == "$requests" ]] || fail "the console log has $logged of $requests requests"

echo 'no token, no access'
code="$(curl -s -o /dev/null -w '%{http_code}' --cacert "$work/state/endpoint.pem" "https://$two.lambda-microvm.localhost:14569/")"
[[ "$code" == 403 ]] || fail "a request without a token got $code, want 403"

echo 'update the image'
call PUT microvm-images/test "{$(config updated)}" >/dev/null
wait_for microvm-images/test UPDATED
# greeting JSON: what a microVM started with these extra settings says.
greeting() {
  local id
  id="$(call POST microvms '{"imageIdentifier": "test"'"$1"'}' | jq -r .microvmId)"
  wait_for "microvms/$id" RUNNING
  visit "$id" | jq -r .greeting
  call DELETE "microvms/$id" >/dev/null
}
[[ "$(greeting '')" == updated ]] || fail 'a new microVM does not use the new version'
[[ "$(greeting ', "imageVersion": "1.0"')" == hello ]] || fail 'version 1.0 changed'
expect "$(visit "$two")" '.greeting == "hello"' 'the update changed a running microVM'
call PATCH microvm-images/test/versions/2.0 '{"status": "INACTIVE"}' >/dev/null
[[ "$(greeting '')" == hello ]] || fail 'an inactive version was used'
call DELETE microvm-images/test/versions/2.0 >/dev/null
[[ "$(ls "$work/state/images" | wc -l)" == 1 ]] || fail 'deleting a version left its files'

echo 'terminate'
call DELETE "microvms/$one" >/dev/null
for _ in $(seq 100); do
  [[ "$(call GET "microvms/$one" | jq -r .state)" == TERMINATED ]] && break
  sleep 0.1
done
[[ "$(call GET "microvms/$one" | jq -r .state)" == TERMINATED ]] || fail 'terminate did not finish'
kill "$server" && wait "$server"
server=
[[ -z "$(ls -A "$work/state/vms")" ]] || fail 'stopping lab-compute left microVMs behind'
echo 'PASS'
