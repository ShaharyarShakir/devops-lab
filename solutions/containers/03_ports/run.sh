#!/bin/sh
# The page must answer on http://127.0.0.1:18180/
set -e
podman build -q -t lab-ex03 .
podman run -d --name lab-ex03 -p 127.0.0.1:18180:8000 lab-ex03
