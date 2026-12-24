#!/usr/bin/env bash
# Builds and pushes a multi-architecture operator container image using docker buildx.
#
# Usage:
#   IMG=registry.example.com/try-k8s-operator-helm:v0.1.0 ./scripts/build-image-multiarch.sh
#   PLATFORMS=linux/amd64,linux/arm64 IMG=registry.example.com/try-k8s-operator-helm:v0.1.0 ./scripts/build-image-multiarch.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

CONTAINER_TOOL="${CONTAINER_TOOL:-docker}"
IMAGE="${IMG:-${IMAGE:-controller:latest}}"
PLATFORMS="${PLATFORMS:-linux/arm64,linux/amd64,linux/s390x,linux/ppc64le}"
BUILDER_NAME="try-k8s-operator-helm-builder"

cleanup() {
  "${CONTAINER_TOOL}" buildx rm "${BUILDER_NAME}" >/dev/null 2>&1 || true
  rm -f "${ROOT}/Dockerfile.cross"
}
trap cleanup EXIT

sed -e '1 s/\(^FROM\)/FROM --platform=\${BUILDPLATFORM}/; t' \
    -e '1,// s//FROM --platform=\${BUILDPLATFORM}/' \
    "${ROOT}/Dockerfile" > "${ROOT}/Dockerfile.cross"

"${CONTAINER_TOOL}" buildx create --name "${BUILDER_NAME}" || true
"${CONTAINER_TOOL}" buildx use "${BUILDER_NAME}"

build_args=()
if [[ -n "${BASE_IMAGE:-}" ]]; then
  build_args+=(--build-arg "BASE_IMAGE=${BASE_IMAGE}")
fi

"${CONTAINER_TOOL}" buildx build \
  --push \
  --platform="${PLATFORMS}" \
  "${build_args[@]}" \
  --tag "${IMAGE}" \
  -f "${ROOT}/Dockerfile.cross" \
  .
