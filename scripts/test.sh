#!/usr/bin/env bash
# Generates manifests/code, formats, vets, prepares envtest binaries, and runs unit/integration tests with coverage.
#
# Usage:
#   ./scripts/test.sh
#   ./scripts/test.sh -v

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

"${ROOT}/scripts/generate.sh"
"${ROOT}/scripts/subs/gen/fmt.sh"
"${ROOT}/scripts/subs/gen/vet.sh"

KUBEBUILDER_ASSETS="$("${ROOT}/scripts/subs/tools/setup-envtest.sh")"
export KUBEBUILDER_ASSETS

mapfile -t packages < <(go list ./... | grep -v '/e2e')
go test "${packages[@]}" -coverprofile cover.out "$@"
