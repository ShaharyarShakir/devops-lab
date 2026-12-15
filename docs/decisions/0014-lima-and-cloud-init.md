# 14. Lima and cloud-init for VMs

Status: accepted

## Context

Vagrant (Ruby files) and Packer (HCL) are BUSL-1.1. We want YAML and no root daemon.

## Decision

Use Lima for VM lifecycle and cloud-init for provisioning. Add no separate image builder yet: mkosi is not configured in YAML.

## Consequences

A VM is one YAML file and runs rootless. Lima is weaker than Incus at multi-host networks. `TODO(decision)`: an image builder, if a lab needs custom images.
