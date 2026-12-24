#!/usr/bin/env bash
# Sub-stage: formats all Go source files with go fmt.
#
# Usage:
#   ./scripts/subs/gen/fmt.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../shared/project-root.sh
source "${SCRIPT_DIR}/../../shared/project-root.sh"

cd "$(project_root)"
go fmt ./...
