#!/usr/bin/env bash
# Deploys the operator to the active Kubernetes cluster via kustomize (config/default).
#
# Usage:
#   ./scripts/deploy.sh
#   IMG=try-k8s-operator-helm:latest ./scripts/deploy.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

KUBECTL="${KUBECTL:-kubectl}"
IMAGE="${IMG:-${IMAGE:-controller:latest}}"

"${ROOT}/scripts/subs/gen/manifests.sh"
KUSTOMIZE="$("${ROOT}/scripts/subs/tools/kustomize.sh")"

(cd "${ROOT}/config/manager" && "${KUSTOMIZE}" edit set image "controller=${IMAGE}")
"${KUSTOMIZE}" build "${ROOT}/config/default" | "${KUBECTL}" apply -f -
