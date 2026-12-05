# 11. Agents never merge or run destructive git operations

Status: accepted

## Context

Coding agents work on this repo; the maintainer reviews everything.

## Decision

Agents may branch, commit, push their branch and open PRs. They never merge, push to `main`, force-push, rewrite history or delete branches.

## Consequences

Every change waits for human review.
