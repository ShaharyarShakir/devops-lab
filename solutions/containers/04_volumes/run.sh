#!/bin/sh
# The note written by the first container must reach the second one.
# Keep it in a volume named lab-ex04.
set -e
podman run --rm -v lab-ex04:/data docker.io/library/busybox:1.37 sh -c 'mkdir -p /data && echo "remember me" > /data/note'
podman run --rm -v lab-ex04:/data docker.io/library/busybox:1.37 cat /data/note
