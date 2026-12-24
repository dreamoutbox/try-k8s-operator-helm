#!/usr/bin/env bash
# Generates a consolidated kustomize installer manifest at dist/install.yaml.
#
# Usage:
#   ./scripts/build-installer.sh
#   IMG=try-k8s-operator-helm:v0.1.0 ./scripts/build-installer.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

IMAGE="${IMG:-${IMAGE:-controller:latest}}"

"${ROOT}/scripts/generate.sh"
KUSTOMIZE="$("${ROOT}/scripts/subs/tools/kustomize.sh")"

mkdir -p "${ROOT}/dist"
(cd "${ROOT}/config/manager" && "${KUSTOMIZE}" edit set image "controller=${IMAGE}")
"${KUSTOMIZE}" build "${ROOT}/config/default" > "${ROOT}/dist/install.yaml"
