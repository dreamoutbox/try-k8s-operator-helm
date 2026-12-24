#!/usr/bin/env bash
# Sub-stage: ensures pinned kustomize is installed in bin/ and prints its path.
#
# Usage:
#   ./scripts/subs/tools/kustomize.sh
#   KUSTOMIZE_VERSION=v5.8.1 ./scripts/subs/tools/kustomize.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../shared/project-root.sh
source "${SCRIPT_DIR}/../../shared/project-root.sh"
# shellcheck source=../../shared/go-install-tool.sh
source "${SCRIPT_DIR}/../../shared/go-install-tool.sh"

ROOT="$(project_root)"
LOCALBIN="${LOCALBIN:-${ROOT}/bin}"
KUSTOMIZE_VERSION="${KUSTOMIZE_VERSION:-v5.8.1}"
TARGET="${LOCALBIN}/kustomize"

go_install_tool "${TARGET}" "sigs.k8s.io/kustomize/kustomize/v5" "${KUSTOMIZE_VERSION}"
printf '%s\n' "${TARGET}"
