# 2. Linux only

Status: accepted

## Context

The lab depends on Linux kernel features: containers, KVM, systemd.

## Decision

Support Linux only, with cgroups v2 and systemd. NixOS is primary; also test Ubuntu and Fedora.

## Consequences

No macOS or Windows code paths. Toolchain is pinned with a Nix flake.
