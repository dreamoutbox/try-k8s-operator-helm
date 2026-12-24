#!/usr/bin/env bash
# Lints, packages, and pushes the Helm chart to an OCI registry (e.g., GHCR).
# Optionally logs in first when REGISTRY_USERNAME and REGISTRY_PASSWORD are set.
#
# Usage:
#   ./scripts/push-helm-oci.sh
#   OCI_REGISTRY=ghcr.io OCI_NAMESPACE=dreamoutbox/charts ./scripts/push-helm-oci.sh
#   REGISTRY_USERNAME=dreamoutbox REGISTRY_PASSWORD=<token> ./scripts/push-helm-oci.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"
# shellcheck source=shared/log-step.sh
source "${SCRIPT_DIR}/shared/log-step.sh"

ROOT="$(project_root)"
cd "${ROOT}"

CHART_DIR="${CHART_DIR:-chart}"
OCI_REGISTRY="${OCI_REGISTRY:-ghcr.io}"
OCI_NAMESPACE="${OCI_NAMESPACE:-dreamoutbox/charts}"

TMP_DIR="$(mktemp -d)"
cleanup() {
  rm -rf "${TMP_DIR}"
}
trap cleanup EXIT

if [[ -n "${REGISTRY_USERNAME:-}" && -n "${REGISTRY_PASSWORD:-}" ]]; then
  log_step "Logging in to ${OCI_REGISTRY}"
  printf '%s' "${REGISTRY_PASSWORD}" | helm registry login "${OCI_REGISTRY}" \
    --username "${REGISTRY_USERNAME}" \
    --password-stdin
fi

log_step "Linting Helm chart in ${CHART_DIR}"
helm lint "${CHART_DIR}"

log_step "Packaging Helm chart"
helm package "${CHART_DIR}" --destination "${TMP_DIR}"

CHART_ARCHIVE="$(find "${TMP_DIR}" -maxdepth 1 -name '*.tgz' -print -quit)"
if [[ -z "${CHART_ARCHIVE}" ]]; then
  echo "error: no packaged .tgz chart found in ${TMP_DIR}" >&2
  exit 1
fi

log_step "Pushing ${CHART_ARCHIVE} to oci://${OCI_REGISTRY}/${OCI_NAMESPACE}"
helm push "${CHART_ARCHIVE}" "oci://${OCI_REGISTRY}/${OCI_NAMESPACE}"
