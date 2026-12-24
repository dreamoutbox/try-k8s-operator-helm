#!/usr/bin/env bash
# Sub-stage: installs setup-envtest and downloads envtest Kubernetes binaries, printing KUBEBUILDER_ASSETS path.
#
# Usage:
#   ./scripts/subs/tools/setup-envtest.sh
#   ENVTEST_K8S_VERSION=1.37 ./scripts/subs/tools/setup-envtest.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../shared/project-root.sh
source "${SCRIPT_DIR}/../../shared/project-root.sh"
# shellcheck source=../../shared/go-install-tool.sh
source "${SCRIPT_DIR}/../../shared/go-install-tool.sh"
# shellcheck source=../../shared/gomod-version.sh
source "${SCRIPT_DIR}/../../shared/gomod-version.sh"

ROOT="$(project_root)"
cd "${ROOT}"

LOCALBIN="${LOCALBIN:-${ROOT}/bin}"
ENVTEST_BIN="${LOCALBIN}/setup-envtest"

if [[ -z "${ENVTEST_VERSION:-}" ]]; then
  ENVTEST_VERSION="$(gomod_version sigs.k8s.io/controller-runtime)"
  if [[ -z "${ENVTEST_VERSION}" ]]; then
    echo "Set ENVTEST_VERSION manually (controller-runtime replace has no tag)" >&2
    exit 1
  fi
fi

if [[ -z "${ENVTEST_K8S_VERSION:-}" ]]; then
  api_ver="$(gomod_version k8s.io/api)"
  if [[ -z "${api_ver}" ]]; then
    echo "Set ENVTEST_K8S_VERSION manually (k8s.io/api replace has no tag)" >&2
    exit 1
  fi
  ENVTEST_K8S_VERSION="$(printf '%s\n' "${api_ver}" | sed -E 's/^v?[0-9]+\.([0-9]+).*/1.\1/')"
fi

go_install_tool "${ENVTEST_BIN}" "sigs.k8s.io/controller-runtime/tools/setup-envtest" "${ENVTEST_VERSION}"

echo "Setting up envtest binaries for Kubernetes version ${ENVTEST_K8S_VERSION}..." >&2
"${ENVTEST_BIN}" use "${ENVTEST_K8S_VERSION}" --bin-dir "${LOCALBIN}" -p path
