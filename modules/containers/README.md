# Containers

Teaches building images, running containers, ports, volumes and registries with your own rootless Podman.

## Parts

| Service | Image | Address |
| --- | --- | --- |
| Local registry | `registry:3.1.4` | `127.0.0.1:5000` (plain HTTP) |

Needs Podman 5.8 or newer and podman-compose. Tier: lite.

## Start

From this folder:

    podman-compose up -d
    curl http://127.0.0.1:5000/v2/

Publish an image:

    podman push --tls-verify=false 127.0.0.1:5000/<name>:<tag>

Stop with `podman-compose down`; add `-v` to delete the pushed images.

## Break and fix

- Stop the registry and push. Read the error, then start it again.
- Push without `--tls-verify=false` and explain the result.
