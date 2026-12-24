#!/usr/bin/env bash
# Generates CRD/RBAC/webhook manifests and DeepCopy Go code, and syncs the CRD into chart/crds/.
#
# Usage:
#   ./scripts/generate.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

"${ROOT}/scripts/subs/gen/manifests.sh"
"${ROOT}/scripts/subs/gen/deepcopy.sh"

if [[ -d "${ROOT}/chart/crds" ]]; then
  cp "${ROOT}/config/crd/bases/"*.yaml "${ROOT}/chart/crds/"
fi
