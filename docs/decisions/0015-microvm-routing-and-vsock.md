# 15. Route Lambda MicroVMs to lab-compute, reach guests over vsock

Status: accepted

## Context

Floci cannot delegate to another backend. MicroVMs need a way in, and tap devices need root on the host.

## Decision

`lab-compute` serves the Lambda MicroVMs API itself; clients point `AWS_ENDPOINT_URL_LAMBDA_MICROVMS` at it. Requests to a microVM go through a proxy in `lab-compute`, then vsock, to `lab-guest`, the first process in the guest.

## Consequences

No change to Floci, no root, no address management. Guests have no outbound network until we choose a rootless way to give them one.
