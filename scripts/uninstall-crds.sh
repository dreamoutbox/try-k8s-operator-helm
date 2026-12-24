#!/usr/bin/env bash
# Uninstalls generated CRDs from the active Kubernetes cluster using kustomize and kubectl.
#
# Usage:
#   ./scripts/uninstall-crds.sh
#   IGNORE_NOT_FOUND=true ./scripts/uninstall-crds.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

KUBECTL="${KUBECTL:-kubectl}"
IGNORE_NOT_FOUND="${IGNORE_NOT_FOUND:-false}"

"${ROOT}/scripts/subs/gen/manifests.sh"
KUSTOMIZE="$("${ROOT}/scripts/subs/tools/kustomize.sh")"

out="$("${KUSTOMIZE}" build "${ROOT}/config/crd" 2>/dev/null || true)"
if [[ -n "${out}" ]]; then
  printf '%s\n' "${out}" | "${KUBECTL}" delete --ignore-not-found="${IGNORE_NOT_FOUND}" -f -
else
  echo "No CRDs to delete; skipping."
fi
