#!/bin/sh
# Build lab-ex08 so that the container reports version 2.0
set -e
podman build -q --build-arg VERSION=2.0 -t lab-ex08 .
