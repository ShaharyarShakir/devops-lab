# 1. Go for the CLI

Status: accepted

## Context

The Bash CLI is hard to test and parses YAML with text matching, which causes bugs.

## Decision

Write the CLI in Go with Cobra and Bubble Tea. Port one command at a time.

## Consequences

Bash `./lab` becomes a thin shim during the port. Known Bash bugs are fixed in Go, not patched.
