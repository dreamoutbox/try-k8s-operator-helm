#!/usr/bin/env bash
# Installs generated CRDs into the active Kubernetes cluster using kustomize and kubectl.
#
# Usage:
#   ./scripts/install-crds.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

KUBECTL="${KUBECTL:-kubectl}"

"${ROOT}/scripts/subs/gen/manifests.sh"
KUSTOMIZE="$("${ROOT}/scripts/subs/tools/kustomize.sh")"

out="$("${KUSTOMIZE}" build "${ROOT}/config/crd" 2>/dev/null || true)"
if [[ -n "${out}" ]]; then
  printf '%s\n' "${out}" | "${KUBECTL}" apply -f -
else
  echo "No CRDs to install; skipping."
fi
