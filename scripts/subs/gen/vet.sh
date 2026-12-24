#!/usr/bin/env bash
# Sub-stage: runs go vet static analysis across all packages.
#
# Usage:
#   ./scripts/subs/gen/vet.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../shared/project-root.sh
source "${SCRIPT_DIR}/../../shared/project-root.sh"

cd "$(project_root)"
go vet ./...
