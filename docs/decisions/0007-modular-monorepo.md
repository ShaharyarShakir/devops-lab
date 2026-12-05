# 7. Modular monorepo

Status: accepted

## Context

Many labs share hosts, images and tooling.

## Decision

One repo. Every lab is a module in `modules/`. Anything repeatable is its own shared module.

## Consequences

A module contract is required. Moving files changes Compose project names.
