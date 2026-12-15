# 12. Forgejo for CI/CD

Status: accepted

## Context

The CI/CD lab needs one self-hosted forge. Gitea and Forgejo share the Actions YAML syntax.

## Decision

Use Forgejo with Forgejo Runner.

## Consequences

Community governance and an LTS line. Forgejo is GPL-3.0-or-later; we run it and never link or vendor it.
