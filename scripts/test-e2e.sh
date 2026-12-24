#!/usr/bin/env bash
# Runs the kubebuilder Ginkgo E2E test suite against an isolated Kind cluster and tears it down afterward.
#
# Usage:
#   ./scripts/test-e2e.sh
#   KIND_CLUSTER=my-e2e CERT_MANAGER_INSTALL_SKIP=true ./scripts/test-e2e.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"

ROOT="$(project_root)"
cd "${ROOT}"

export KIND="${KIND:-kind}"
export KIND_CLUSTER="${KIND_CLUSTER:-try-k8s-operator-helm-test-e2e}"

cleanup() {
  "${ROOT}/scripts/subs/e2e/cleanup-kind.sh"
}
trap cleanup EXIT

"${ROOT}/scripts/subs/e2e/setup-kind.sh"
"${ROOT}/scripts/generate.sh"
"${ROOT}/scripts/subs/gen/fmt.sh"
"${ROOT}/scripts/subs/gen/vet.sh"

go test -tags=e2e ./test/e2e/ -v -ginkgo.v "$@"
