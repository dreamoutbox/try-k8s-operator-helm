#!/usr/bin/env bash
# Generates manifests/code, formats, vets, and runs the controller manager locally from the host.
#
# Usage:
#   ./scripts/run.sh
#   ./scripts/run.sh --watch-namespace=default

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

"${ROOT}/scripts/generate.sh"
"${ROOT}/scripts/subs/gen/fmt.sh"
"${ROOT}/scripts/subs/gen/vet.sh"

go run ./cmd/main.go "$@"
