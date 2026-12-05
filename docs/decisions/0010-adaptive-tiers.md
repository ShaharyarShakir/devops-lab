# 10. Adaptive tiers

Status: accepted

## Context

Learner hardware ranges from 8 GB to 128 GB and more.

## Decision

`lab doctor` picks a tier; modules scale within it and refuse beyond it.

## Consequences

Every module declares a tier.
