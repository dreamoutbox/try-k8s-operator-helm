/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"fmt"
	"strings"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	appsv1alpha1 "github.com/dreamoutbox/try-k8s-operator-helm/api/v1alpha1"
)

const (
	labelAppNameKey     = "app.kubernetes.io/name"
	labelAppInstanceKey = "app.kubernetes.io/instance"
	labelManagedByKey   = "app.kubernetes.io/managed-by"

	appNameValue   = "server-node"
	managedByValue = "try-k8s-operator-helm"

	containerName   = "server-node"
	dataVolumeName  = "data"
	dataMountPath   = "/var/lib/servernode"
	servicePortName = "server"
	servicePort     = int32(80)

	conditionTypeReady              = "Ready"
	conditionReasonAllReplicasReady = "AllReplicasReady"
	conditionReasonReplicasPending  = "ReplicasPending"
	conditionReasonReplicasDegraded = "ReplicasDegraded"
	conditionReasonInvalidSpec      = "InvalidSpec"

	minReplicas = int32(1)

	transientErrorRequeueAfter = 5 * time.Second
)

// ServerNodeClusterReconciler reconciles a ServerNodeCluster object.
type ServerNodeClusterReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=apps.dreamoutbox.dev,resources=servernodeclusters,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.dreamoutbox.dev,resources=servernodeclusters/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.dreamoutbox.dev,resources=servernodeclusters/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=pods/status,verbs=get

// Reconcile converges the cluster's headless Service, StatefulSet, and observed status
// toward the desired state declared in ServerNodeCluster.
//
// Parameters:
//   - ctx: request-scoped context carrying cancellation and structured logger.
//   - req: namespaced name of the ServerNodeCluster to reconcile.
//
// Example:
//
//	res, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: key})
func (r *ServerNodeClusterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	cluster := &appsv1alpha1.ServerNodeCluster{}
	if err := r.Get(ctx, req.NamespacedName, cluster); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return handleReconcileError(ctx, err, "fetch ServerNodeCluster", req.Name)
	}

	if err := validateClusterSpec(cluster.Spec); err != nil {
		logf.FromContext(ctx).Info("Rejecting invalid ServerNodeCluster spec; skipping workload reconciliation",
			"name", cluster.Name, "reason", err.Error())
		if statusErr := r.syncInvalidSpecStatus(ctx, cluster, err); statusErr != nil {
			return handleReconcileError(ctx, statusErr, "update invalid spec status", cluster.Name)
		}
		return ctrl.Result{}, nil
	}

	if err := r.reconcileHeadlessService(ctx, cluster); err != nil {
		return handleReconcileError(ctx, err, "reconcile headless Service", cluster.Name)
	}

	sts, err := r.reconcileStatefulSet(ctx, cluster)
	if err != nil {
		return handleReconcileError(ctx, err, "reconcile StatefulSet", cluster.Name)
	}

	if err := r.syncStatus(ctx, cluster, sts); err != nil {
		return handleReconcileError(ctx, err, "update ServerNodeCluster status", cluster.Name)
	}

	return ctrl.Result{}, nil
}

// validateClusterSpec enforces safety rails inside the reconciler as a second layer
// behind CRD OpenAPI validation (for example, guarding against zero or negative replicas).
//
// Parameters:
//   - spec: ServerNodeClusterSpec to validate.
//
// Example:
//
//	if err := validateClusterSpec(cluster.Spec); err != nil { ... }
func validateClusterSpec(spec appsv1alpha1.ServerNodeClusterSpec) error {
	if spec.Replicas < minReplicas {
		return fmt.Errorf("spec.replicas must be at least %d, got %d", minReplicas, spec.Replicas)
	}
	if strings.TrimSpace(spec.Image) == "" {
		return fmt.Errorf("spec.image must not be empty")
	}
	if spec.StorageSize.Sign() <= 0 {
		return fmt.Errorf("spec.storageSize must be greater than 0, got %s", spec.StorageSize.String())
	}
	return nil
}

// syncInvalidSpecStatus records a Degraded phase and InvalidSpec Ready condition
// when the reconciler's safety guard rejects a cluster spec.
//
// Parameters:
//   - ctx: request-scoped context.
//   - cluster: ServerNodeCluster whose status is updated when changed.
//   - validationErr: validation error describing why the spec was rejected.
//
// Example:
//
//	err := r.syncInvalidSpecStatus(ctx, cluster, validationErr)
func (r *ServerNodeClusterReconciler) syncInvalidSpecStatus(
	ctx context.Context,
	cluster *appsv1alpha1.ServerNodeCluster,
	validationErr error,
) error {
	previousStatus := cluster.Status.DeepCopy()

	cluster.Status.Phase = appsv1alpha1.ClusterPhaseDegraded
	apimeta.SetStatusCondition(&cluster.Status.Conditions, metav1.Condition{
		Type:               conditionTypeReady,
		Status:             metav1.ConditionFalse,
		ObservedGeneration: cluster.Generation,
		Reason:             conditionReasonInvalidSpec,
		Message:            validationErr.Error(),
	})

	if equality.Semantic.DeepEqual(*previousStatus, cluster.Status) {
		return nil
	}
	return r.Status().Update(ctx, cluster)
}

// handleReconcileError returns a timed requeue for transient API errors (e.g. optimistic
// lock conflicts or rate limiting) and delegates non-transient errors to controller-runtime's
// exponential backoff workqueue.
//
// Parameters:
//   - ctx: request-scoped context carrying structured logger.
//   - err: error returned by a reconcile step.
//   - step: human-readable name of the failed step.
//   - clusterName: name of the ServerNodeCluster being reconciled.
//
// Example:
//
//	return handleReconcileError(ctx, err, "reconcile StatefulSet", cluster.Name)
func handleReconcileError(
	ctx context.Context,
	err error,
	step string,
	clusterName string,
) (ctrl.Result, error) {
	logger := logf.FromContext(ctx)
	if isTransientError(err) {
		logger.Info("Transient error during reconciliation; requeuing",
			"step", step, "name", clusterName, "requeueAfter", transientErrorRequeueAfter, "error", err.Error())
		return ctrl.Result{RequeueAfter: transientErrorRequeueAfter}, nil
	}
	logger.Error(err, "Failed reconciliation step", "step", step, "name", clusterName)
	return ctrl.Result{}, err
}

// isTransientError reports whether err is a retryable Kubernetes API error that should
// trigger a short requeue rather than surfacing as a hard reconcile failure.
//
// Parameters:
//   - err: error to classify.
//
// Example:
//
//	if isTransientError(err) { ... }
func isTransientError(err error) bool {
	return apierrors.IsConflict(err) ||
		apierrors.IsServerTimeout(err) ||
		apierrors.IsTimeout(err) ||
		apierrors.IsTooManyRequests(err) ||
		apierrors.IsServiceUnavailable(err)
}

// reconcileHeadlessService creates or updates the headless Service providing stable
// per-pod DNS records for the StatefulSet.
//
// Parameters:
//   - ctx: request-scoped context.
//   - cluster: owning ServerNodeCluster custom resource.
//
// Example:
//
//	err := r.reconcileHeadlessService(ctx, cluster)
func (r *ServerNodeClusterReconciler) reconcileHeadlessService(
	ctx context.Context,
	cluster *appsv1alpha1.ServerNodeCluster,
) error {
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      cluster.Name,
			Namespace: cluster.Namespace,
		},
	}

	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, svc, func() error {
		svc.Labels = commonLabels(cluster.Name)
		svc.Spec.Selector = selectorLabels(cluster.Name)
		svc.Spec.PublishNotReadyAddresses = true
		svc.Spec.Ports = []corev1.ServicePort{
			{
				Name:       servicePortName,
				Port:       servicePort,
				TargetPort: intstr.FromInt32(servicePort),
				Protocol:   corev1.ProtocolTCP,
			},
		}
		if svc.CreationTimestamp.IsZero() {
			svc.Spec.ClusterIP = corev1.ClusterIPNone
		}
		return ctrl.SetControllerReference(cluster, svc, r.Scheme)
	})
	if err != nil {
		return err
	}

	logf.FromContext(ctx).Info("Reconciled headless Service", "name", svc.Name, "operation", op)
	return nil
}

// reconcileStatefulSet creates or patches the StatefulSet backing the ServerNodeCluster.
// Drift in replicas or container image is logged and corrected via strategic/merge patch.
// Immutable fields (Selector, ServiceName, VolumeClaimTemplates) are populated only on creation.
//
// Parameters:
//   - ctx: request-scoped context.
//   - cluster: owning ServerNodeCluster custom resource.
//
// Example:
//
//	sts, err := r.reconcileStatefulSet(ctx, cluster)
func (r *ServerNodeClusterReconciler) reconcileStatefulSet(
	ctx context.Context,
	cluster *appsv1alpha1.ServerNodeCluster,
) (*appsv1.StatefulSet, error) {
	logger := logf.FromContext(ctx)
	sts := &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      cluster.Name,
			Namespace: cluster.Namespace,
		},
	}

	op, err := controllerutil.CreateOrPatch(ctx, r.Client, sts, func() error {
		if !sts.CreationTimestamp.IsZero() {
			if drifted, actualReplicas, actualImage := detectStatefulSetDrift(sts, cluster); drifted {
				logger.Info("Detected StatefulSet drift; patching back to desired spec",
					"name", sts.Name,
					"actualReplicas", actualReplicas,
					"desiredReplicas", cluster.Spec.Replicas,
					"actualImage", actualImage,
					"desiredImage", cluster.Spec.Image,
				)
			}
		}

		labels := commonLabels(cluster.Name)
		replicas := cluster.Spec.Replicas

		sts.Labels = labels
		sts.Spec.Replicas = &replicas
		applyPodTemplateSpec(sts, cluster, labels)

		// Selector, ServiceName, and VolumeClaimTemplates are immutable after creation.
		if sts.CreationTimestamp.IsZero() {
			sts.Spec.Selector = &metav1.LabelSelector{
				MatchLabels: selectorLabels(cluster.Name),
			}
			sts.Spec.ServiceName = cluster.Name
			sts.Spec.VolumeClaimTemplates = []corev1.PersistentVolumeClaim{
				buildDataPVC(cluster.Spec.StorageSize),
			}
		}

		return ctrl.SetControllerReference(cluster, sts, r.Scheme)
	})
	if err != nil {
		return nil, err
	}

	logger.Info("Reconciled StatefulSet", "name", sts.Name, "operation", op)
	return sts, nil
}

// detectStatefulSetDrift reports whether the live StatefulSet diverges from the desired
// replica count or container image declared on the ServerNodeCluster.
//
// Parameters:
//   - sts: observed StatefulSet fetched from the cluster.
//   - cluster: desired ServerNodeCluster spec.
//
// Example:
//
//	drifted, actualReplicas, actualImage := detectStatefulSetDrift(sts, cluster)
func detectStatefulSetDrift(
	sts *appsv1.StatefulSet,
	cluster *appsv1alpha1.ServerNodeCluster,
) (bool, int32, string) {
	var actualReplicas int32
	if sts.Spec.Replicas != nil {
		actualReplicas = *sts.Spec.Replicas
	}

	var actualImage string
	if len(sts.Spec.Template.Spec.Containers) > 0 {
		actualImage = sts.Spec.Template.Spec.Containers[0].Image
	}

	drifted := actualReplicas != cluster.Spec.Replicas || actualImage != cluster.Spec.Image
	return drifted, actualReplicas, actualImage
}

// syncStatus computes and persists ReadyReplicas, Phase, and the Ready condition onto
// the ServerNodeCluster status subresource when any field changes.
//
// Parameters:
//   - ctx: request-scoped context.
//   - cluster: ServerNodeCluster whose status is updated when changed.
//   - sts: observed StatefulSet after reconciliation.
//
// Example:
//
//	err := r.syncStatus(ctx, cluster, sts)
func (r *ServerNodeClusterReconciler) syncStatus(
	ctx context.Context,
	cluster *appsv1alpha1.ServerNodeCluster,
	sts *appsv1.StatefulSet,
) error {
	previousStatus := cluster.Status.DeepCopy()

	readyReplicas := sts.Status.ReadyReplicas
	desiredReplicas := cluster.Spec.Replicas
	phase := deriveClusterPhase(cluster.Status.Phase, readyReplicas, desiredReplicas)

	cluster.Status.ReadyReplicas = readyReplicas
	cluster.Status.Phase = phase
	apimeta.SetStatusCondition(
		&cluster.Status.Conditions,
		buildReadyCondition(cluster.Generation, phase, readyReplicas, desiredReplicas),
	)

	if equality.Semantic.DeepEqual(*previousStatus, cluster.Status) {
		return nil
	}
	return r.Status().Update(ctx, cluster)
}

// deriveClusterPhase determines the ClusterPhase from observed ready vs desired replicas
// and the previously recorded phase so initial startup is Pending while subsequent drops
// in readiness report Degraded.
//
// Parameters:
//   - previousPhase: last persisted phase on the CR (empty on first reconcile).
//   - readyReplicas: StatefulSet.Status.ReadyReplicas.
//   - desiredReplicas: ServerNodeCluster.Spec.Replicas.
//
// Example:
//
//	phase := deriveClusterPhase(cluster.Status.Phase, 2, 3)
func deriveClusterPhase(
	previousPhase appsv1alpha1.ClusterPhase,
	readyReplicas int32,
	desiredReplicas int32,
) appsv1alpha1.ClusterPhase {
	if desiredReplicas > 0 && readyReplicas >= desiredReplicas {
		return appsv1alpha1.ClusterPhaseRunning
	}
	if readyReplicas == 0 && (previousPhase == "" || previousPhase == appsv1alpha1.ClusterPhasePending) {
		return appsv1alpha1.ClusterPhasePending
	}
	return appsv1alpha1.ClusterPhaseDegraded
}

// buildReadyCondition constructs the Ready metav1.Condition matching the computed phase.
//
// Parameters:
//   - generation: metadata.generation of the ServerNodeCluster.
//   - phase: derived ClusterPhase.
//   - readyReplicas: observed ready pod count.
//   - desiredReplicas: desired replica count.
//
// Example:
//
//	cond := buildReadyCondition(cluster.Generation, appsv1alpha1.ClusterPhaseRunning, 3, 3)
func buildReadyCondition(
	generation int64,
	phase appsv1alpha1.ClusterPhase,
	readyReplicas int32,
	desiredReplicas int32,
) metav1.Condition {
	switch phase {
	case appsv1alpha1.ClusterPhaseRunning:
		return metav1.Condition{
			Type:               conditionTypeReady,
			Status:             metav1.ConditionTrue,
			ObservedGeneration: generation,
			Reason:             conditionReasonAllReplicasReady,
			Message:            fmt.Sprintf("All %d/%d replicas are ready", readyReplicas, desiredReplicas),
		}
	case appsv1alpha1.ClusterPhasePending:
		return metav1.Condition{
			Type:               conditionTypeReady,
			Status:             metav1.ConditionFalse,
			ObservedGeneration: generation,
			Reason:             conditionReasonReplicasPending,
			Message:            fmt.Sprintf("Waiting for replicas to become ready (%d/%d)", readyReplicas, desiredReplicas),
		}
	default:
		return metav1.Condition{
			Type:               conditionTypeReady,
			Status:             metav1.ConditionFalse,
			ObservedGeneration: generation,
			Reason:             conditionReasonReplicasDegraded,
			Message:            fmt.Sprintf("Cluster degraded: %d/%d replicas ready", readyReplicas, desiredReplicas),
		}
	}
}

// applyPodTemplateSpec updates the StatefulSet's pod template labels and primary container
// while preserving API-server-defaulted fields so CreateOrPatch stays idempotent.
//
// Parameters:
//   - sts: target StatefulSet to mutate.
//   - cluster: source ServerNodeCluster spec.
//   - labels: pod template labels matching the StatefulSet selector.
//
// Example:
//
//	applyPodTemplateSpec(sts, cluster, commonLabels(cluster.Name))
func applyPodTemplateSpec(
	sts *appsv1.StatefulSet,
	cluster *appsv1alpha1.ServerNodeCluster,
	labels map[string]string,
) {
	sts.Spec.Template.Labels = labels
	desiredContainer := corev1.Container{
		Name:  containerName,
		Image: cluster.Spec.Image,
		Ports: []corev1.ContainerPort{
			{
				Name:          servicePortName,
				ContainerPort: servicePort,
				Protocol:      corev1.ProtocolTCP,
			},
		},
		VolumeMounts: []corev1.VolumeMount{
			{
				Name:      dataVolumeName,
				MountPath: dataMountPath,
			},
		},
	}

	if len(sts.Spec.Template.Spec.Containers) == 0 {
		sts.Spec.Template.Spec.Containers = []corev1.Container{desiredContainer}
		return
	}

	existing := &sts.Spec.Template.Spec.Containers[0]
	existing.Name = desiredContainer.Name
	existing.Image = desiredContainer.Image
	existing.Ports = desiredContainer.Ports
	existing.VolumeMounts = desiredContainer.VolumeMounts
}

// buildDataPVC builds the per-pod PersistentVolumeClaim template for the StatefulSet.
//
// Parameters:
//   - storageSize: requested storage capacity per pod.
//
// Example:
//
//	pvc := buildDataPVC(resource.MustParse("1Gi"))
func buildDataPVC(storageSize resource.Quantity) corev1.PersistentVolumeClaim {
	return corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name: dataVolumeName,
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{
				corev1.ReadWriteOnce,
			},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: storageSize,
				},
			},
		},
	}
}

// selectorLabels returns the stable pod selector labels for a cluster instance.
//
// Parameters:
//   - clusterName: metadata.name of the owning ServerNodeCluster.
//
// Example:
//
//	sel := selectorLabels("my-cluster")
func selectorLabels(clusterName string) map[string]string {
	return map[string]string{
		labelAppNameKey:     appNameValue,
		labelAppInstanceKey: clusterName,
	}
}

// commonLabels returns standard Kubernetes labels applied to resources owned by a cluster.
//
// Parameters:
//   - clusterName: metadata.name of the owning ServerNodeCluster.
//
// Example:
//
//	labels := commonLabels("my-cluster")
func commonLabels(clusterName string) map[string]string {
	labels := selectorLabels(clusterName)
	labels[labelManagedByKey] = managedByValue
	return labels
}

// SetupWithManager sets up the controller with the Manager, watching owned StatefulSets
// and headless Services so drift and status changes trigger reconciliation.
//
// Parameters:
//   - mgr: controller-runtime Manager to register against.
//
// Example:
//
//	err := reconciler.SetupWithManager(mgr)
func (r *ServerNodeClusterReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1alpha1.ServerNodeCluster{}).
		Owns(&appsv1.StatefulSet{}).
		Owns(&corev1.Service{}).
		Named("servernodecluster").
		Complete(r)
}
