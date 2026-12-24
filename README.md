# try-k8s-operator-helm

Minimal Kubernetes operator (Go, Kubebuilder / controller-runtime) that reconciles a `ServerNodeCluster` custom resource into a StatefulSet and headless Service, packaged for installation via Helm.

## Architecture

- **Helm (`./chart`)** installs only the operator itself: `Deployment`, `ServiceAccount`, `ClusterRole`/`ClusterRoleBinding`, leader-election `Role`/`RoleBinding`, and the `ServerNodeCluster` CRD (`chart/crds/`).
- **The Operator** watches `ServerNodeCluster` CRs and owns each cluster's `StatefulSet` (with per-pod `volumeClaimTemplates`) and headless `Service` (`clusterIP: None`) via owner references. Helm never templates workload resources owned by the operator.
- **Reconciliation & safety**:
  - Self-corrects manual drift on `StatefulSet` replica count or container image.
  - Reports `.status.readyReplicas`, `.status.phase` (`Pending` / `Running` / `Degraded`), and a `Ready` condition visible via `kubectl get servernodecluster` and `kubectl describe`.
  - Validates specs at the API server via CRD OpenAPI / CEL rules (`replicas >= 1`, non-empty `image`, `storageSize > 0`, defaults `replicas: 1` and `storageSize: 1Gi`) and enforces a second-layer guard in the reconciler.

## Prerequisites

- Go 1.26+
- Docker
- Kind
- kubectl
- Helm

## Quickstart on Kind

1. Create a local Kind cluster (skip if you already have one named `kind`):

```bash
kind create cluster
```

2. Build the operator image and load it into Kind:

```bash
./scripts/build-image.sh
```

3. Install the operator via Helm and wait for it to become ready. To restrict the operator to a single namespace, pass `--set watchNamespace=<namespace>`.

Install the Helm chart:

```bash
helm install try-k8s-operator-helm ./chart
```

Wait until the operator `Deployment` rollout completes:

```bash
kubectl rollout status deployment/try-k8s-operator-helm --timeout=120s
```

4. Apply the sample `ServerNodeCluster` CR (`config/samples/apps_v1alpha1_servernodecluster.yaml`):

```yaml
apiVersion: apps.dreamoutbox.dev/v1alpha1
kind: ServerNodeCluster
metadata:
  name: servernodecluster-sample
spec:
  replicas: 3
  image: nginx:1.27-alpine
  storageSize: 1Gi
```

Create the `ServerNodeCluster` custom resource:

```bash
kubectl apply -f config/samples/apps_v1alpha1_servernodecluster.yaml
```

Wait until all StatefulSet pods are ready:

```bash
kubectl rollout status statefulset/servernodecluster-sample --timeout=180s
```

Inspect the custom resource and all operator-managed resources:

```bash
kubectl get servernodecluster,statefulset,service,pods,pvc
```

5. Verify stable per-pod DNS (`<pod>.<svc>.<ns>.svc.cluster.local`):

```bash
kubectl exec servernodecluster-sample-0 -- nslookup servernodecluster-sample-1.servernodecluster-sample.default.svc.cluster.local
```

6. Verify pod identity and PVC persistence across pod deletion:

Write a sentinel file to pod `1`'s mounted PVC:

```bash
kubectl exec servernodecluster-sample-1 -- sh -c 'echo hello > /var/lib/servernode/test.txt'
```

Delete pod `1` to trigger StatefulSet recreation:

```bash
kubectl delete pod servernodecluster-sample-1
```

Wait until the replacement pod `1` is ready:

```bash
kubectl rollout status statefulset/servernodecluster-sample --timeout=120s
```

Confirm the sentinel file persisted on the reattached PVC:

```bash
kubectl exec servernodecluster-sample-1 -- cat /var/lib/servernode/test.txt
```

## Automated End-to-End Smoke Test

Run the full lifecycle check (build/load image, Helm install, CR rollout, DNS check, pod kill + PVC persistence, drift recovery, invalid CR rejection, and cleanup):

```bash
./scripts/smoke-test-kind.sh
```

If the image is already loaded into Kind, skip rebuilding:

```bash
SKIP_BUILD=true ./scripts/smoke-test-kind.sh
```

## Cleanup

1. Delete the custom resource (garbage collection automatically deletes the owned `StatefulSet` and headless `Service`):

```bash
kubectl delete -f config/samples/apps_v1alpha1_servernodecluster.yaml
```

2. Remove StatefulSet-created PVCs (Kubernetes retains StatefulSet PVCs by default):

```bash
kubectl delete pvc -l app.kubernetes.io/instance=servernodecluster-sample
```

3. Uninstall the operator Helm release:

```bash
helm uninstall try-k8s-operator-helm
```

4. Delete the CRD explicitly. **Note:** Helm intentionally does **not** delete CRDs installed from `crds/` during `helm uninstall` to prevent accidental deletion of all custom resource data across the cluster.

```bash
kubectl delete crd servernodeclusters.apps.dreamoutbox.dev
```

5. Optionally delete the Kind cluster:

```bash
kind delete cluster
```

## Development Scripts

All common tasks live under `scripts/` (with shared helpers in `scripts/shared/` and sub-stages in `scripts/subs/<topic>/`):

Regenerate CRDs, RBAC, DeepCopy code, and sync `chart/crds/`:

```bash
./scripts/generate.sh
```

Generate, format, vet, and build `bin/manager`:

```bash
./scripts/build.sh
```

Run the operator locally against the current kubeconfig:

```bash
./scripts/run.sh
```

Run the unit and envtest suite with coverage:

```bash
./scripts/test.sh
```

Run `golangci-lint` (also supports `fix` and `verify` args):

```bash
./scripts/lint.sh
```

Build the operator container image and load it into Kind:

```bash
./scripts/build-image.sh
```

Run the full Helm + CR smoke test on Kind:

```bash
./scripts/smoke-test-kind.sh
```

Validate Helm chart structure and templates:

```bash
helm lint ./chart
```

Render Helm chart manifests locally without installing:

```bash
helm template try-k8s-operator-helm ./chart
```

Additional kustomize and release helpers:
- `./scripts/install-crds.sh` / `./scripts/uninstall-crds.sh`
- `./scripts/deploy.sh` / `./scripts/undeploy.sh`
- `./scripts/build-installer.sh`
- `./scripts/push-image.sh` / `./scripts/build-image-multiarch.sh`
- `./scripts/test-e2e.sh`
