#!/usr/bin/env bash
# Sub-stage: creates an isolated Kind cluster for E2E tests if it does not already exist.
#
# Usage:
#   ./scripts/subs/e2e/setup-kind.sh
#   KIND_CLUSTER=my-e2e ./scripts/subs/e2e/setup-kind.sh

set -euo pipefail

KIND="${KIND:-kind}"
KIND_CLUSTER="${KIND_CLUSTER:-try-k8s-operator-helm-test-e2e}"

if ! command -v "${KIND}" >/dev/null 2>&1; then
  echo "Kind is not installed. Please install Kind manually." >&2
  exit 1
fi

if "${KIND}" get clusters | grep -qx "${KIND_CLUSTER}"; then
  echo "Kind cluster '${KIND_CLUSTER}' already exists. Skipping creation."
else
  echo "Creating Kind cluster '${KIND_CLUSTER}'..."
  "${KIND}" create cluster --name "${KIND_CLUSTER}"
fi
