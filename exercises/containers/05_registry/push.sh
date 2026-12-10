#!/bin/sh
# Publish the image to the lab registry as lab-ex05:1.0.
set -e
podman build -q -t lab-ex05 .
podman push lab-ex05 127.0.0.1:5001/lab-ex05:1.0
