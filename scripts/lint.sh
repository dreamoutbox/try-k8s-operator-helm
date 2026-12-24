#!/usr/bin/env bash
# Runs golangci-lint (run, fix, or verify config). Uses GOLANGCI_LINT if set, otherwise installs pinned bin/golangci-lint.
#
# Usage:
#   ./scripts/lint.sh
#   ./scripts/lint.sh fix
#   ./scripts/lint.sh verify
#   GOLANGCI_LINT=$(command -v golangci-lint) ./scripts/lint.sh run --no-config ./...

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

if [[ -n "${GOLANGCI_LINT:-}" ]]; then
  LINTER="${GOLANGCI_LINT}"
else
  LINTER="$("${ROOT}/scripts/subs/tools/golangci-lint.sh")"
fi

mode="${1:-run}"
if [[ $# -gt 0 ]]; then
  shift
fi

case "${mode}" in
  run)
    "${LINTER}" run "$@"
    ;;
  fix)
    "${LINTER}" run --fix "$@"
    ;;
  verify)
    "${LINTER}" config verify "$@"
    ;;
  *)
    echo "Unknown mode '${mode}'. Expected: run | fix | verify" >&2
    exit 1
    ;;
esac
