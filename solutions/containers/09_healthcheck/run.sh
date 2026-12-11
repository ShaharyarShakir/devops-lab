#!/bin/sh
# Start lab-ex09 so that its health check passes.
set -e
podman run -d --name lab-ex09 \
  --health-cmd 'wget -q -O /dev/null http://127.0.0.1:8000/' \
  docker.io/library/busybox:1.37 sh -c 'mkdir -p /www && echo ok > /www/index.html && exec httpd -f -p 8000 -h /www'
