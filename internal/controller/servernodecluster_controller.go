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

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	appsv1alpha1 "github.com/you/servernode-operator/api/v1alpha1"
)

const (
	labelAppNameKey     = "app.kubernetes.io/name"
	labelAppInstanceKey = "app.kubernetes.io/instance"
	labelManagedByKey   = "app.kubernetes.io/managed-by"

	appNameValue   = "server-node"
	managedByValue = "servernode-operator"

	containerName   = "server-node"
	dataVolumeName  = "data"
	dataMountPath   = "/var/lib/servernode"
	servicePortName = "server"
	servicePort     = int32(80)
)

// ServerNodeClusterReconciler reconciles a ServerNodeCluster object.
type ServerNodeClusterReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=apps.yourdomain.dev,resources=servernodeclusters,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.yourdomain.dev,resources=servernodeclusters/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.yourdomain.dev,resources=servernodeclusters/finalizers,verbs=update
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
	logger := logf.FromContext(ctx)

	cluster := &appsv1alpha1.ServerNodeCluster{}
	if err := r.Get(ctx, req.NamespacedName, cluster); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	if err := r.reconcileHeadlessService(ctx, cluster); err != nil {
		logger.Error(err, "Failed to reconcile headless Service", "name", cluster.Name)
		return ctrl.Result{}, err
	}

	sts, err := r.reconcileStatefulSet(ctx, cluster)
	if err != nil {
		logger.Error(err, "Failed to reconcile StatefulSet", "name", cluster.Name)
		return ctrl.Result{}, err
	}

	if err := r.syncStatus(ctx, cluster, sts); err != nil {
		logger.Error(err, "Failed to update ServerNodeCluster status", "name", cluster.Name)
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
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

// reconcileStatefulSet creates or updates the StatefulSet backing the ServerNodeCluster.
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
	sts := &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      cluster.Name,
			Namespace: cluster.Namespace,
		},
	}

	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, sts, func() error {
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

	logf.FromContext(ctx).Info("Reconciled StatefulSet", "name", sts.Name, "operation", op)
	return sts, nil
}

// syncStatus mirrors observed StatefulSet readiness onto the ServerNodeCluster status subresource.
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
	if cluster.Status.ReadyReplicas == sts.Status.ReadyReplicas {
		return nil
	}
	cluster.Status.ReadyReplicas = sts.Status.ReadyReplicas
	return r.Status().Update(ctx, cluster)
}

// applyPodTemplateSpec updates the StatefulSet's pod template labels and primary container
// while preserving API-server-defaulted fields so CreateOrUpdate stays idempotent.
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
