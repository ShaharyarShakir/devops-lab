# 5. Own microVM compute backend

Status: accepted

## Context

Emulators run Lambda and Fargate workloads in containers; the goal is real tools.

## Decision

Build `lab-compute` in Go on Firecracker, with Cloud Hypervisor as fallback.

## Consequences

Significant work, after v0.1. Needs KVM and the 32 GB tier; otherwise fall back to containers.
