#!/usr/bin/env bash
# Pushes the built operator container image to its container registry.
#
# Usage:
#   IMG=registry.example.com/try-k8s-operator-helm:v0.1.0 ./scripts/push-image.sh

set -euo pipefail

CONTAINER_TOOL="${CONTAINER_TOOL:-docker}"
IMAGE="${IMG:-${IMAGE:-controller:latest}}"

"${CONTAINER_TOOL}" push "${IMAGE}"
