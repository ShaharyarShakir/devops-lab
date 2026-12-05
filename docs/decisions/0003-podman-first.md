# 3. Podman first

Status: accepted

## Context

Learners should not need a root daemon.

## Decision

Rootless Podman by default, Docker as fallback. Socket-based tools use the Podman socket via `DOCKER_HOST`.

## Consequences

Some tools may need extra work or root setup rootless. `TODO(verify)` which.
