#!/usr/bin/env bash
# Sub-stage: deletes the isolated Kind cluster used for E2E tests.
#
# Usage:
#   ./scripts/subs/e2e/cleanup-kind.sh
#   KIND_CLUSTER=my-e2e ./scripts/subs/e2e/cleanup-kind.sh

set -euo pipefail

KIND="${KIND:-kind}"
KIND_CLUSTER="${KIND_CLUSTER:-try-k8s-operator-helm-test-e2e}"

"${KIND}" delete cluster --name "${KIND_CLUSTER}"
