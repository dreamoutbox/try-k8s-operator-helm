#!/usr/bin/env bash
# Builds the servernode-operator container image and loads it into a local Kind cluster.
#
# Usage:
#   ./scripts/build-image.sh
#   IMAGE=servernode-operator:v0.1.0 KIND_CLUSTER=kind ./scripts/build-image.sh
#   LOAD_KIND=false ./scripts/build-image.sh

set -euo pipefail

IMAGE="${IMAGE:-servernode-operator:latest}"
KIND_CLUSTER="${KIND_CLUSTER:-kind}"
LOAD_KIND="${LOAD_KIND:-true}"

docker build -t "${IMAGE}" .

if [[ "${LOAD_KIND}" == "true" ]]; then
  kind load docker-image "${IMAGE}" --name "${KIND_CLUSTER}"
fi
