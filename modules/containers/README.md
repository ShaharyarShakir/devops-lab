# Containers

Teaches building images, running containers, ports, volumes and registries with your own rootless Podman.

## Parts

| Service | Image | Address |
| --- | --- | --- |
| Local registry | `registry:3.1.4` | `127.0.0.1:5000` (plain HTTP) |

Needs Podman (tested with 5.8), podman-compose and curl. Tier: lite.

## Start

From the repository root:

    ./lab up containers
    ./lab status containers

`./lab down containers` keeps the pushed images; `./lab reset containers` deletes them.

## Exercises

Ten exercises in `exercises/containers/`: build, foreground process, ports, volumes, registry, multi-stage build, ENTRYPOINT and CMD, build arguments, health checks, compose. Run `./lab list`, then `./lab verify containers/01_containerfile`.

They run your own rootless Podman on this machine. Everything they create is named `lab-...`.

## Break and fix

- Stop the registry and push. Read the error, then start it again.
- Push without `--tls-verify=false` and explain the result.
