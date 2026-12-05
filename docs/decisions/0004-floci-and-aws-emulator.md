# 4. Floci and AWS Emulator for AWS

Status: accepted

## Context

We need AWS APIs locally without accounts or payment.

## Decision

Floci by default, AWS Emulator selectable. Exclude LocalStack (account and paid gating). Disable AWS Emulator telemetry.

## Consequences

Two backends to test. `TODO(verify)` capabilities of both.
