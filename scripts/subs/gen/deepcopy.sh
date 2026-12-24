#!/usr/bin/env bash
# Sub-stage: generates DeepCopy, DeepCopyInto, and DeepCopyObject implementations using controller-gen.
#
# Usage:
#   ./scripts/subs/gen/deepcopy.sh
#   YEAR=2026 ./scripts/subs/gen/deepcopy.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../shared/project-root.sh
source "${SCRIPT_DIR}/../../shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

YEAR="${YEAR:-$(date +%Y)}"
CONTROLLER_GEN="$("${ROOT}/scripts/subs/tools/controller-gen.sh")"
"${CONTROLLER_GEN}" object:headerFile="hack/boilerplate.go.txt",year="${YEAR}" paths="./..."
