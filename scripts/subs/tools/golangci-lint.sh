#!/usr/bin/env bash
# Sub-stage: ensures pinned golangci-lint (with custom module plugins if .custom-gcl.yml exists) is installed in bin/.
#
# Usage:
#   ./scripts/subs/tools/golangci-lint.sh
#   GOLANGCI_LINT_VERSION=v2.13.1 ./scripts/subs/tools/golangci-lint.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../shared/project-root.sh
source "${SCRIPT_DIR}/../../shared/project-root.sh"
# shellcheck source=../../shared/go-install-tool.sh
source "${SCRIPT_DIR}/../../shared/go-install-tool.sh"

ROOT="$(project_root)"
cd "${ROOT}"

LOCALBIN="${LOCALBIN:-${ROOT}/bin}"
GOLANGCI_LINT_VERSION="${GOLANGCI_LINT_VERSION:-v2.13.1}"
TARGET="${LOCALBIN}/golangci-lint"
CUSTOM_TARGET="${LOCALBIN}/golangci-lint-custom-${GOLANGCI_LINT_VERSION}"

if [[ -f "${ROOT}/.custom-gcl.yml" ]] && [[ -f "${CUSTOM_TARGET}" ]]; then
  ln -sf "$(realpath "${CUSTOM_TARGET}")" "${TARGET}"
  printf '%s\n' "${TARGET}"
  exit 0
fi

go_install_tool "${TARGET}" "github.com/golangci/golangci-lint/v2/cmd/golangci-lint" "${GOLANGCI_LINT_VERSION}"

if [[ -f "${ROOT}/.custom-gcl.yml" ]]; then
  echo "Building custom golangci-lint with plugins..." >&2
  "${TARGET}" custom --destination "${LOCALBIN}" --name "golangci-lint-custom-${GOLANGCI_LINT_VERSION}" >&2
  ln -sf "$(realpath "${CUSTOM_TARGET}")" "${TARGET}"
fi

printf '%s\n' "${TARGET}"
