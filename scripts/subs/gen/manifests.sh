#!/usr/bin/env bash
# Sub-stage: generates CRD, RBAC, and webhook manifests using controller-gen.
#
# Usage:
#   ./scripts/subs/gen/manifests.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../shared/project-root.sh
source "${SCRIPT_DIR}/../../shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

CONTROLLER_GEN="$("${ROOT}/scripts/subs/tools/controller-gen.sh")"
"${CONTROLLER_GEN}" rbac:roleName=manager-role crd webhook paths="./..." output:crd:artifacts:config=config/crd/bases
