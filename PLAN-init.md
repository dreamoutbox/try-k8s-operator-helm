# PLAN: Basic Kubernetes Operator + Helm for a Stateful Server-Node Program

Goal: learning project. Minimal operator (Go, kubebuilder/controller-runtime) managing a
custom resource that represents a cluster of stateful "server-node" pods, packaged for
install via Helm. Favor clarity and small reconcile loops over production hardening.

Scope assumption: "server-node-style program" = your own stateful binary (e.g. forms a
cluster, needs stable identity per pod, persistent storage per pod). Each phase below
treats it as an opaque container image unless you tell me otherwise.

## Phase 0: Scaffolding [STATUS: DONE]
- Goal: Repo builds, kubebuilder project initialized, CRD type defined (no reconcile logic yet).
- Tasks:
  - [x] `kubebuilder init --domain=dreamoutbox.dev --repo=github.com/dreamoutbox/try-k8s-operator-helm`
  - [x] `kubebuilder create api --group apps --version v1alpha1 --kind ServerNodeCluster --resource --controller`
  - [x] Define `ServerNodeClusterSpec`: `Replicas int32`, `Image string`, `StorageSize resource.Quantity`
  - [x] Define `ServerNodeClusterStatus`: `ReadyReplicas int32`, `Phase string`
  - [x] `make manifests generate` — confirm CRD YAML + deepcopy generated
  - [x] `make build` — confirm binary compiles
- Done when: `make build` succeeds, `config/crd/bases/*.yaml` generated, no controller logic yet.

## Phase 1: Minimal reconcile loop — StatefulSet + headless Service [STATUS: DONE]
- Goal: Creating a `ServerNodeCluster` CR produces a running StatefulSet with stable network identity.
- Tasks:
  - [x] Reconciler: fetch CR, build desired StatefulSet (replicas, image, volumeClaimTemplates from StorageSize)
  - [x] Reconciler: build desired headless Service (clusterIP: None) for stable DNS per pod
  - [x] Use `controllerutil.CreateOrUpdate` for both objects
  - [x] Set owner reference on StatefulSet/Service so GC deletes them when CR is deleted
  - [x] Update CR `.status.readyReplicas` from `StatefulSet.Status.ReadyReplicas`
  - [x] Add RBAC markers (`+kubebuilder:rbac`) for statefulsets, services, pods/status
- Done when: `kubectl apply` of a sample CR on Kind produces a running StatefulSet; `kubectl delete` of the CR cascades to StatefulSet + Service.

## Phase 2: Status reporting + basic requeue/retry [STATUS: DONE]
- Goal: Reconciler is idempotent and self-corrects on drift (e.g. manual `kubectl scale`).
- Tasks:
  - [x] Detect spec/actual drift (replica count, image) and patch StatefulSet
  - [x] Set `.status.phase` (`Pending` / `Running` / `Degraded`) based on ready vs desired replicas
  - [x] Requeue with backoff on transient errors (`ctrl.Result{RequeueAfter: ...}`)
  - [x] Add a `Ready` condition (metav1.Condition) to status for `kubectl get` / `kubectl describe` visibility
- Done when: manually editing the StatefulSet (e.g. `kubectl scale`) is reverted by the controller within one reconcile; `kubectl get serverodecluster` shows phase.

## Phase 3: Validation + safety rails [STATUS: DONE]
- Goal: Bad specs are rejected early instead of producing broken StatefulSets.
- Tasks:
  - [x] CRD OpenAPI validation markers (`+kubebuilder:validation:Minimum=1` on Replicas, etc.)
  - [x] Optional: webhook for defaulting (`+kubebuilder:default`) — skip validating webhook unless you want the extra complexity
  - [x] Guard against scale-to-zero / negative replicas in reconciler as a second layer
- Done when: `kubectl apply` of an invalid CR (e.g. replicas: -1) is rejected by the API server.

## Phase 4: Helm chart for the operator itself [STATUS: DONE]
- Goal: `helm install` deploys the operator (Deployment, RBAC, CRDs) — Helm never touches ServerNodeCluster-owned resources.
- Tasks:
  - [x] `helm create try-k8s-operator-helm`, strip default templates
  - [x] Template: operator Deployment (image, resources, replicas=1, leader-election flag)
  - [x] Template: ClusterRole/ClusterRoleBinding/ServiceAccount from `make manifests` RBAC output
  - [x] Copy generated CRD YAML into `crds/` (Helm installs these pre-templating, no `{{ }}` allowed there)
  - [x] `values.yaml`: image repo/tag, resources, watch namespace
  - [x] `helm lint` and `helm template` to sanity-check rendered output
- Done when: `helm install try-k8s-operator-helm ./chart` on Kind brings up the operator pod and CRDs; operator logs show it started its manager.

## Phase 5: End-to-end smoke test on Kind [STATUS: DONE]
- Goal: Full loop — Helm installs operator, CR creates a working stateful cluster.
- Tasks:
  - [x] `kind create cluster`, `helm install` the chart
  - [x] Apply a sample `ServerNodeCluster` CR, verify pods come up with stable DNS (`<pod>.<svc>.<ns>.svc.cluster.local`)
  - [x] Kill a pod, verify StatefulSet + operator bring it back with same identity/PVC
  - [x] `helm uninstall`, verify CRDs/operator gone (note: Helm does NOT delete CRDs on uninstall by default — document this)
  - [x] Write up a short README: install steps, sample CR, cleanup steps
- Done when: fresh Kind cluster → helm install → apply CR → 3 ready replicas with stable identity, all from a documented script/README.

## Unknowns, risks, assumptions
- Assumes you already have (or will stub) a "server-node" container image; not covered here.
- Not covering: multi-cluster/multi-namespace watch, admission webhooks beyond optional defaulting, operator HA (leader election is scaffolded by kubebuilder by default but not exercised), backup/restore, metrics/OTEL.
- Helm chart intentionally does NOT manage StatefulSets/Services the operator owns — don't template those in Helm (split-brain anti-pattern noted in the earlier discussion).
- If your server-node program needs leader election or quorum logic *inside the cluster itself* (not just operator HA), that's app-level and out of scope for this operator skeleton.
