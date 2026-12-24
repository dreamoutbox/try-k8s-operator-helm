#!/usr/bin/env bash
# Sub-stage: ensures pinned controller-gen is installed in bin/ and prints its path.
#
# Usage:
#   ./scripts/subs/tools/controller-gen.sh
#   CONTROLLER_TOOLS_VERSION=v0.22.0 ./scripts/subs/tools/controller-gen.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../shared/project-root.sh
source "${SCRIPT_DIR}/../../shared/project-root.sh"
# shellcheck source=../../shared/go-install-tool.sh
source "${SCRIPT_DIR}/../../shared/go-install-tool.sh"

ROOT="$(project_root)"
LOCALBIN="${LOCALBIN:-${ROOT}/bin}"
CONTROLLER_TOOLS_VERSION="${CONTROLLER_TOOLS_VERSION:-v0.22.0}"
TARGET="${LOCALBIN}/controller-gen"

go_install_tool "${TARGET}" "sigs.k8s.io/controller-tools/cmd/controller-gen" "${CONTROLLER_TOOLS_VERSION}"
printf '%s\n' "${TARGET}"
