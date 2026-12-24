#!/usr/bin/env bash
# Undeploys the kustomize-managed operator from the active Kubernetes cluster.
#
# Usage:
#   ./scripts/undeploy.sh
#   IGNORE_NOT_FOUND=true ./scripts/undeploy.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

KUBECTL="${KUBECTL:-kubectl}"
IGNORE_NOT_FOUND="${IGNORE_NOT_FOUND:-false}"

KUSTOMIZE="$("${ROOT}/scripts/subs/tools/kustomize.sh")"
"${KUSTOMIZE}" build "${ROOT}/config/default" | "${KUBECTL}" delete --ignore-not-found="${IGNORE_NOT_FOUND}" -f -
