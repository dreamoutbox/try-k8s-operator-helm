#!/usr/bin/env bash
# Builds the try-k8s-operator-helm container image and optionally loads it into a local Kind cluster.
#
# Usage:
#   ./scripts/build-image.sh
#   IMG=controller:latest LOAD_KIND=false ./scripts/build-image.sh
#   IMAGE=try-k8s-operator-helm:v0.1.0 KIND_CLUSTER=kind ./scripts/build-image.sh
#   BASE_IMAGE=docker.io/library/golang:1.26 ./scripts/build-image.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

CONTAINER_TOOL="${CONTAINER_TOOL:-docker}"
IMAGE="${IMG:-${IMAGE:-try-k8s-operator-helm:latest}}"
KIND="${KIND:-kind}"
KIND_CLUSTER="${KIND_CLUSTER:-kind}"
LOAD_KIND="${LOAD_KIND:-true}"

build_args=()
if [[ -n "${BASE_IMAGE:-}" ]]; then
  build_args+=(--build-arg "BASE_IMAGE=${BASE_IMAGE}")
fi

"${CONTAINER_TOOL}" build "${build_args[@]}" -t "${IMAGE}" .

if [[ "${LOAD_KIND}" == "true" ]]; then
  "${KIND}" load docker-image "${IMAGE}" --name "${KIND_CLUSTER}"
fi
