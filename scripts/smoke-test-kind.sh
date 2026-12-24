#!/usr/bin/env bash
# End-to-end smoke test on Kind: installs the operator via Helm, applies a sample
# ServerNodeCluster CR, verifies stable pod DNS, pod kill/PVC persistence, drift
# recovery, invalid CR rejection, and clean uninstall (including manual CRD removal).
#
# Usage:
#   ./scripts/smoke-test-kind.sh
#   KIND_CLUSTER=kind NAMESPACE=default ./scripts/smoke-test-kind.sh
#   SKIP_BUILD=true ./scripts/smoke-test-kind.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=shared/project-root.sh
source "${SCRIPT_DIR}/shared/project-root.sh"
# shellcheck source=shared/log-step.sh
source "${SCRIPT_DIR}/shared/log-step.sh"

ROOT="$(project_root)"
cd "${ROOT}"

KIND_CLUSTER="${KIND_CLUSTER:-kind}"
RELEASE_NAME="${RELEASE_NAME:-try-k8s-operator-helm}"
NAMESPACE="${NAMESPACE:-default}"
SAMPLE_FILE="${SAMPLE_FILE:-config/samples/apps_v1alpha1_servernodecluster.yaml}"
CLUSTER_NAME="${CLUSTER_NAME:-servernodecluster-sample}"
SKIP_BUILD="${SKIP_BUILD:-false}"
CRD_NAME="servernodeclusters.apps.dreamoutbox.dev"

if ! kind get clusters | grep -qx "${KIND_CLUSTER}"; then
  log_step "Creating Kind cluster '${KIND_CLUSTER}'"
  kind create cluster --name "${KIND_CLUSTER}"
else
  log_step "Using existing Kind cluster '${KIND_CLUSTER}'"
fi

kubectl config use-context "kind-${KIND_CLUSTER}" >/dev/null

if [[ "${SKIP_BUILD}" != "true" ]]; then
  log_step "Building operator image and loading into Kind"
  KIND_CLUSTER="${KIND_CLUSTER}" "${ROOT}/scripts/build-image.sh"
fi

log_step "Installing operator Helm chart"
helm upgrade --install "${RELEASE_NAME}" ./chart \
  --namespace "${NAMESPACE}" \
  --create-namespace
kubectl rollout status "deployment/${RELEASE_NAME}" \
  --namespace "${NAMESPACE}" \
  --timeout=120s

log_step "Applying sample ServerNodeCluster CR"
kubectl apply --namespace "${NAMESPACE}" -f "${SAMPLE_FILE}"

log_step "Waiting for operator to create StatefulSet/${CLUSTER_NAME}"
for _ in $(seq 1 30); do
  if kubectl get "statefulset/${CLUSTER_NAME}" --namespace "${NAMESPACE}" >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

kubectl rollout status "statefulset/${CLUSTER_NAME}" \
  --namespace "${NAMESPACE}" \
  --timeout=180s

log_step "Waiting for ServerNodeCluster status to report Phase=Running and ReadyReplicas=3"
for _ in $(seq 1 30); do
  phase="$(kubectl get servernodecluster "${CLUSTER_NAME}" --namespace "${NAMESPACE}" -o jsonpath='{.status.phase}')"
  ready="$(kubectl get servernodecluster "${CLUSTER_NAME}" --namespace "${NAMESPACE}" -o jsonpath='{.status.readyReplicas}')"
  if [[ "${phase}" == "Running" && "${ready}" == "3" ]]; then
    break
  fi
  sleep 2
done
kubectl get servernodecluster "${CLUSTER_NAME}" --namespace "${NAMESPACE}"
if [[ "${phase}" != "Running" || "${ready}" != "3" ]]; then
  echo "Expected Phase=Running and ReadyReplicas=3, got Phase=${phase} ReadyReplicas=${ready}" >&2
  exit 1
fi

log_step "Verifying stable per-pod DNS records via headless Service"
for ordinal in 0 1 2; do
  fqdn="${CLUSTER_NAME}-${ordinal}.${CLUSTER_NAME}.${NAMESPACE}.svc.cluster.local"
  kubectl exec --namespace "${NAMESPACE}" "${CLUSTER_NAME}-0" -- nslookup "${fqdn}"
done

log_step "Testing pod kill recovery and PVC persistence on ${CLUSTER_NAME}-1"
sentinel="persisted-$(date +%s)"
kubectl exec --namespace "${NAMESPACE}" "${CLUSTER_NAME}-1" -- \
  sh -c "printf '%s' '${sentinel}' > /var/lib/servernode/identity-check"
old_uid="$(kubectl get pod "${CLUSTER_NAME}-1" --namespace "${NAMESPACE}" -o jsonpath='{.metadata.uid}')"
old_pvc="$(kubectl get pod "${CLUSTER_NAME}-1" --namespace "${NAMESPACE}" -o jsonpath='{.spec.volumes[?(@.name=="data")].persistentVolumeClaim.claimName}')"

kubectl delete pod "${CLUSTER_NAME}-1" --namespace "${NAMESPACE}"
kubectl rollout status "statefulset/${CLUSTER_NAME}" \
  --namespace "${NAMESPACE}" \
  --timeout=120s

new_uid="$(kubectl get pod "${CLUSTER_NAME}-1" --namespace "${NAMESPACE}" -o jsonpath='{.metadata.uid}')"
new_pvc="$(kubectl get pod "${CLUSTER_NAME}-1" --namespace "${NAMESPACE}" -o jsonpath='{.spec.volumes[?(@.name=="data")].persistentVolumeClaim.claimName}')"
observed_sentinel="$(kubectl exec --namespace "${NAMESPACE}" "${CLUSTER_NAME}-1" -- cat /var/lib/servernode/identity-check)"

if [[ "${old_uid}" == "${new_uid}" ]]; then
  echo "Expected pod UID to change after deletion" >&2
  exit 1
fi
if [[ "${old_pvc}" != "${new_pvc}" || "${observed_sentinel}" != "${sentinel}" ]]; then
  echo "Expected PVC (${old_pvc}) and sentinel (${sentinel}) to persist across pod recreation" >&2
  exit 1
fi
echo "Pod recreated with new UID (${new_uid}), same PVC (${new_pvc}), and intact data (${observed_sentinel})"

log_step "Verifying drift self-correction (manual kubectl scale -> reverted to 3)"
kubectl scale "statefulset/${CLUSTER_NAME}" --namespace "${NAMESPACE}" --replicas=5
reverted=""
for _ in $(seq 1 15); do
  current="$(kubectl get "statefulset/${CLUSTER_NAME}" --namespace "${NAMESPACE}" -o jsonpath='{.spec.replicas}')"
  if [[ "${current}" == "3" ]]; then
    reverted="true"
    break
  fi
  sleep 1
done
if [[ "${reverted}" != "true" ]]; then
  echo "Expected operator to revert StatefulSet replicas to 3, got ${current}" >&2
  exit 1
fi
echo "StatefulSet replicas reverted to 3"

log_step "Verifying API server rejects invalid CR (replicas: -1)"
if kubectl apply --namespace "${NAMESPACE}" -f - >/dev/null 2>&1 <<'EOF'
apiVersion: apps.dreamoutbox.dev/v1alpha1
kind: ServerNodeCluster
metadata:
  name: invalid-smoke-test
spec:
  replicas: -1
  image: nginx:1.27-alpine
  storageSize: 1Gi
EOF
then
  echo "Expected invalid CR with replicas=-1 to be rejected" >&2
  exit 1
fi
echo "Invalid CR rejected as expected"

log_step "Deleting ServerNodeCluster CR and verifying StatefulSet + Service cascade delete"
kubectl delete --namespace "${NAMESPACE}" -f "${SAMPLE_FILE}"
kubectl wait --namespace "${NAMESPACE}" --for=delete "statefulset/${CLUSTER_NAME}" --timeout=60s
kubectl wait --namespace "${NAMESPACE}" --for=delete "service/${CLUSTER_NAME}" --timeout=60s
kubectl delete pvc --namespace "${NAMESPACE}" -l "app.kubernetes.io/instance=${CLUSTER_NAME}"

log_step "Uninstalling Helm release and verifying operator removal + CRD retention behavior"
helm uninstall "${RELEASE_NAME}" --namespace "${NAMESPACE}"
kubectl wait --namespace "${NAMESPACE}" --for=delete "deployment/${RELEASE_NAME}" --timeout=60s

# Helm intentionally preserves CRDs from crds/ on uninstall so existing CRs are not wiped.
kubectl get crd "${CRD_NAME}" >/dev/null
echo "Confirmed: Helm preserved CRD ${CRD_NAME} on uninstall; deleting CRD explicitly for cleanup"
kubectl delete crd "${CRD_NAME}"

log_step "Smoke test completed successfully"
