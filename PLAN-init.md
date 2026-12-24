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
  - [x] `kubebuilder init --domain=yourdomain.dev --repo=github.com/you/servernode-operator`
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

## Phase 2: Status reporting + basic requeue/retry [STATUS: TODO]
- Goal: Reconciler is idempotent and self-corrects on drift (e.g. manual `kubectl scale`).
- Tasks:
  - [ ] Detect spec/actual drift (replica count, image) and patch StatefulSet
  - [ ] Set `.status.phase` (`Pending` / `Running` / `Degraded`) based on ready vs desired replicas
  - [ ] Requeue with backoff on transient errors (`ctrl.Result{RequeueAfter: ...}`)
  - [ ] Add a `Ready` condition (metav1.Condition) to status for `kubectl get` / `kubectl describe` visibility
- Done when: manually editing the StatefulSet (e.g. `kubectl scale`) is reverted by the controller within one reconcile; `kubectl get serverodecluster` shows phase.

## Phase 3: Validation + safety rails [STATUS: TODO]
- Goal: Bad specs are rejected early instead of producing broken StatefulSets.
- Tasks:
  - [ ] CRD OpenAPI validation markers (`+kubebuilder:validation:Minimum=1` on Replicas, etc.)
  - [ ] Optional: webhook for defaulting (`+kubebuilder:default`) — skip validating webhook unless you want the extra complexity
  - [ ] Guard against scale-to-zero / negative replicas in reconciler as a second layer
- Done when: `kubectl apply` of an invalid CR (e.g. replicas: -1) is rejected by the API server.

## Phase 4: Helm chart for the operator itself [STATUS: TODO]
- Goal: `helm install` deploys the operator (Deployment, RBAC, CRDs) — Helm never touches ServerNodeCluster-owned resources.
- Tasks:
  - [ ] `helm create servernode-operator`, strip default templates
  - [ ] Template: operator Deployment (image, resources, replicas=1, leader-election flag)
  - [ ] Template: ClusterRole/ClusterRoleBinding/ServiceAccount from `make manifests` RBAC output
  - [ ] Copy generated CRD YAML into `crds/` (Helm installs these pre-templating, no `{{ }}` allowed there)
  - [ ] `values.yaml`: image repo/tag, resources, watch namespace
  - [ ] `helm lint` and `helm template` to sanity-check rendered output
- Done when: `helm install servernode-operator ./chart` on Kind brings up the operator pod and CRDs; operator logs show it started its manager.

## Phase 5: End-to-end smoke test on Kind [STATUS: TODO]
- Goal: Full loop — Helm installs operator, CR creates a working stateful cluster.
- Tasks:
  - [ ] `kind create cluster`, `helm install` the chart
  - [ ] Apply a sample `ServerNodeCluster` CR, verify pods come up with stable DNS (`<pod>.<svc>.<ns>.svc.cluster.local`)
  - [ ] Kill a pod, verify StatefulSet + operator bring it back with same identity/PVC
  - [ ] `helm uninstall`, verify CRDs/operator gone (note: Helm does NOT delete CRDs on uninstall by default — document this)
  - [ ] Write up a short README: install steps, sample CR, cleanup steps
- Done when: fresh Kind cluster → helm install → apply CR → 3 ready replicas with stable identity, all from a documented script/README.

## Unknowns, risks, assumptions
- Assumes you already have (or will stub) a "server-node" container image; not covered here.
- Not covering: multi-cluster/multi-namespace watch, admission webhooks beyond optional defaulting, operator HA (leader election is scaffolded by kubebuilder by default but not exercised), backup/restore, metrics/OTEL.
- Helm chart intentionally does NOT manage StatefulSets/Services the operator owns — don't template those in Helm (split-brain anti-pattern noted in the earlier discussion).
- If your server-node program needs leader election or quorum logic *inside the cluster itself* (not just operator HA), that's app-level and out of scope for this operator skeleton.
