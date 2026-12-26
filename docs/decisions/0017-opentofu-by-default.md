# 17. OpenTofu by default, Terraform optional

Status: accepted

## Context

Terraform is under BUSL-1.1; OpenTofu is its MPL-2.0 fork with the same syntax. Many learners need Terraform at work.

## Decision

The lab ships and teaches OpenTofu (`tofu`). Learners who install Terraform themselves can use it with `LAB_TF=terraform`.

## Consequences

The Nix shell does not include Terraform. Exercises must work with both tools, so they avoid features only one of them has.
