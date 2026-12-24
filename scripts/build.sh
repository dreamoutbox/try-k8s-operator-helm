#!/usr/bin/env bash
# Generates manifests/code, formats, vets, and compiles the operator manager binary into bin/manager.
#
# Usage:
#   ./scripts/build.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

"${ROOT}/scripts/generate.sh"
"${ROOT}/scripts/subs/gen/fmt.sh"
"${ROOT}/scripts/subs/gen/vet.sh"

mkdir -p "${ROOT}/bin"
go build -o "${ROOT}/bin/manager" ./cmd/main.go
