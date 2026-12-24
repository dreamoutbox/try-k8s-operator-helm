#!/usr/bin/env bash
# Shared helper: resolves and prints the absolute path to the repository root.
#
# Usage (sourced from any script in scripts/ or scripts/subs/<topic>/):
#   source "$(dirname "${BASH_SOURCE[0]}")/shared/project-root.sh"
#   ROOT="$(project_root)"

project_root() {
  local shared_dir
  shared_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  cd "${shared_dir}/../.." && pwd
}
