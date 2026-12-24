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
	stderrors "errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	appsv1alpha1 "github.com/dreamoutbox/try-k8s-operator-helm/api/v1alpha1"
)

var _ = Describe("ServerNodeCluster Controller", func() {
	Context("When reconciling a ServerNodeCluster", func() {
		const (
			resourceName      = "test-cluster"
			resourceNamespace = "default"
			initialImage      = "nginx:1.27-alpine"
		)

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: resourceNamespace,
		}

		BeforeEach(func() {
			By("creating the custom resource for the Kind ServerNodeCluster")
			existing := &appsv1alpha1.ServerNodeCluster{}
			err := k8sClient.Get(ctx, typeNamespacedName, existing)
			if err != nil && apierrors.IsNotFound(err) {
				resource := &appsv1alpha1.ServerNodeCluster{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: resourceNamespace,
					},
					Spec: appsv1alpha1.ServerNodeClusterSpec{
						Replicas:    3,
						Image:       initialImage,
						StorageSize: resource.MustParse("1Gi"),
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			By("cleaning up the ServerNodeCluster and owned resources")
			sts := &appsv1.StatefulSet{}
			if err := k8sClient.Get(ctx, typeNamespacedName, sts); err == nil {
				Expect(k8sClient.Delete(ctx, sts)).To(Succeed())
			}

			svc := &corev1.Service{}
			if err := k8sClient.Get(ctx, typeNamespacedName, svc); err == nil {
				Expect(k8sClient.Delete(ctx, svc)).To(Succeed())
			}

			resource := &appsv1alpha1.ServerNodeCluster{}
			if err := k8sClient.Get(ctx, typeNamespacedName, resource); err == nil {
				Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
			}
		})

		It("creates owned resources and transitions Pending -> Degraded -> Running -> Degraded", func() {
			reconciler := &ServerNodeClusterReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			By("reconciling initial creation (0/3 ready -> Pending)")
			_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			cluster := &appsv1alpha1.ServerNodeCluster{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, cluster)).To(Succeed())
			Expect(cluster.Status.Phase).To(Equal(appsv1alpha1.ClusterPhasePending))
			Expect(cluster.Status.ReadyReplicas).To(Equal(int32(0)))
			readyCond := apimeta.FindStatusCondition(cluster.Status.Conditions, conditionTypeReady)
			Expect(readyCond).NotTo(BeNil())
			Expect(readyCond.Status).To(Equal(metav1.ConditionFalse))
			Expect(readyCond.Reason).To(Equal(conditionReasonReplicasPending))

			By("verifying the headless Service and StatefulSet")
			svc := &corev1.Service{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, svc)).To(Succeed())
			Expect(svc.Spec.ClusterIP).To(Equal(corev1.ClusterIPNone))
			Expect(svc.Spec.PublishNotReadyAddresses).To(BeTrue())
			Expect(svc.OwnerReferences).To(HaveLen(1))
			Expect(svc.OwnerReferences[0].UID).To(Equal(cluster.UID))

			sts := &appsv1.StatefulSet{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, sts)).To(Succeed())
			Expect(*sts.Spec.Replicas).To(Equal(int32(3)))
			Expect(sts.Spec.ServiceName).To(Equal(resourceName))
			Expect(sts.Spec.Template.Spec.Containers).To(HaveLen(1))
			Expect(sts.Spec.Template.Spec.Containers[0].Image).To(Equal(initialImage))
			Expect(sts.Spec.VolumeClaimTemplates).To(HaveLen(1))
			Expect(sts.Spec.VolumeClaimTemplates[0].Spec.Resources.Requests[corev1.ResourceStorage]).
				To(Equal(resource.MustParse("1Gi")))
			Expect(sts.OwnerReferences).To(HaveLen(1))
			Expect(sts.OwnerReferences[0].UID).To(Equal(cluster.UID))

			By("updating StatefulSet to partial readiness (2/3 ready -> Degraded)")
			sts.Status.Replicas = 3
			sts.Status.ReadyReplicas = 2
			Expect(k8sClient.Status().Update(ctx, sts)).To(Succeed())

			_, err = reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			Expect(k8sClient.Get(ctx, typeNamespacedName, cluster)).To(Succeed())
			Expect(cluster.Status.ReadyReplicas).To(Equal(int32(2)))
			Expect(cluster.Status.Phase).To(Equal(appsv1alpha1.ClusterPhaseDegraded))
			readyCond = apimeta.FindStatusCondition(cluster.Status.Conditions, conditionTypeReady)
			Expect(readyCond).NotTo(BeNil())
			Expect(readyCond.Status).To(Equal(metav1.ConditionFalse))
			Expect(readyCond.Reason).To(Equal(conditionReasonReplicasDegraded))

			By("updating StatefulSet to full readiness (3/3 ready -> Running)")
			Expect(k8sClient.Get(ctx, typeNamespacedName, sts)).To(Succeed())
			sts.Status.ReadyReplicas = 3
			Expect(k8sClient.Status().Update(ctx, sts)).To(Succeed())

			_, err = reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			Expect(k8sClient.Get(ctx, typeNamespacedName, cluster)).To(Succeed())
			Expect(cluster.Status.ReadyReplicas).To(Equal(int32(3)))
			Expect(cluster.Status.Phase).To(Equal(appsv1alpha1.ClusterPhaseRunning))
			readyCond = apimeta.FindStatusCondition(cluster.Status.Conditions, conditionTypeReady)
			Expect(readyCond).NotTo(BeNil())
			Expect(readyCond.Status).To(Equal(metav1.ConditionTrue))
			Expect(readyCond.Reason).To(Equal(conditionReasonAllReplicasReady))

			By("dropping StatefulSet readiness to 0 after Running -> Degraded")
			Expect(k8sClient.Get(ctx, typeNamespacedName, sts)).To(Succeed())
			sts.Status.ReadyReplicas = 0
			Expect(k8sClient.Status().Update(ctx, sts)).To(Succeed())

			_, err = reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			Expect(k8sClient.Get(ctx, typeNamespacedName, cluster)).To(Succeed())
			Expect(cluster.Status.Phase).To(Equal(appsv1alpha1.ClusterPhaseDegraded))
		})

		It("self-corrects manual StatefulSet replica and image drift in one reconcile", func() {
			reconciler := &ServerNodeClusterReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			By("introducing manual drift on the StatefulSet (replicas=5, image=nginx:drifted)")
			sts := &appsv1.StatefulSet{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, sts)).To(Succeed())
			driftedReplicas := int32(5)
			sts.Spec.Replicas = &driftedReplicas
			sts.Spec.Template.Spec.Containers[0].Image = "nginx:drifted"
			Expect(k8sClient.Update(ctx, sts)).To(Succeed())

			By("running a single reconcile and verifying drift is reverted")
			_, err = reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			Expect(k8sClient.Get(ctx, typeNamespacedName, sts)).To(Succeed())
			Expect(*sts.Spec.Replicas).To(Equal(int32(3)))
			Expect(sts.Spec.Template.Spec.Containers[0].Image).To(Equal(initialImage))
		})

		It("returns without error when reconciling a deleted resource", func() {
			reconciler := &ServerNodeClusterReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := reconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      "non-existent-cluster",
					Namespace: resourceNamespace,
				},
			})
			Expect(err).NotTo(HaveOccurred())
		})

		It("requeues transient API errors with a delay and returns hard errors", func() {
			conflictErr := apierrors.NewConflict(
				schema.GroupResource{Group: "apps", Resource: "statefulsets"},
				resourceName,
				stderrors.New("optimistic lock failed"),
			)
			res, err := handleReconcileError(ctx, conflictErr, "reconcile StatefulSet", resourceName)
			Expect(err).NotTo(HaveOccurred())
			Expect(res.RequeueAfter).To(Equal(transientErrorRequeueAfter))

			hardErr := stderrors.New("unexpected failure")
			res, err = handleReconcileError(ctx, hardErr, "reconcile StatefulSet", resourceName)
			Expect(err).To(MatchError(hardErr))
			Expect(res.RequeueAfter).To(BeZero())
		})
	})

	Context("When validating ServerNodeCluster specs", func() {
		const resourceNamespace = "default"
		ctx := context.Background()

		It("rejects negative replicas, zero replicas, empty image, and non-positive storageSize at the API server", func() {
			invalidCases := []struct {
				name string
				spec appsv1alpha1.ServerNodeClusterSpec
			}{
				{
					name: "invalid-negative-replicas",
					spec: appsv1alpha1.ServerNodeClusterSpec{
						Replicas:    -1,
						Image:       "nginx:1.27-alpine",
						StorageSize: resource.MustParse("1Gi"),
					},
				},
				{
					name: "invalid-zero-replicas",
					spec: appsv1alpha1.ServerNodeClusterSpec{
						Replicas:    0,
						Image:       "nginx:1.27-alpine",
						StorageSize: resource.MustParse("1Gi"),
					},
				},
				{
					name: "invalid-empty-image",
					spec: appsv1alpha1.ServerNodeClusterSpec{
						Replicas:    1,
						Image:       "",
						StorageSize: resource.MustParse("1Gi"),
					},
				},
				{
					name: "invalid-zero-storage",
					spec: appsv1alpha1.ServerNodeClusterSpec{
						Replicas:    1,
						Image:       "nginx:1.27-alpine",
						StorageSize: resource.MustParse("0"),
					},
				},
			}

			for _, tc := range invalidCases {
				cr := &appsv1alpha1.ServerNodeCluster{
					ObjectMeta: metav1.ObjectMeta{
						Name:      tc.name,
						Namespace: resourceNamespace,
					},
					Spec: tc.spec,
				}
				err := k8sClient.Create(ctx, cr)
				Expect(apierrors.IsInvalid(err)).To(BeTrue(), "expected API server to reject %s, got %v", tc.name, err)
			}
		})

		It("applies CRD OpenAPI defaults when replicas and storageSize are omitted", func() {
			obj := &unstructured.Unstructured{
				Object: map[string]any{
					"apiVersion": "apps.dreamoutbox.dev/v1alpha1",
					"kind":       "ServerNodeCluster",
					"metadata": map[string]any{
						"name":      "defaulted-cluster",
						"namespace": resourceNamespace,
					},
					"spec": map[string]any{
						"image": "nginx:1.27-alpine",
					},
				},
			}
			Expect(k8sClient.Create(ctx, obj)).To(Succeed())
			DeferCleanup(func() {
				_ = k8sClient.Delete(ctx, obj)
			})

			created := &appsv1alpha1.ServerNodeCluster{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{
				Name:      "defaulted-cluster",
				Namespace: resourceNamespace,
			}, created)).To(Succeed())
			Expect(created.Spec.Replicas).To(Equal(int32(1)))
			Expect(created.Spec.StorageSize).To(Equal(resource.MustParse("1Gi")))
		})

		It("guards against zero or negative replicas in the reconciler as a second layer", func() {
			invalidCluster := &appsv1alpha1.ServerNodeCluster{
				ObjectMeta: metav1.ObjectMeta{
					Name:       "bypassed-cluster",
					Namespace:  resourceNamespace,
					Generation: 1,
				},
				Spec: appsv1alpha1.ServerNodeClusterSpec{
					Replicas:    0,
					Image:       "nginx:1.27-alpine",
					StorageSize: resource.MustParse("1Gi"),
				},
			}

			fakeClient := fake.NewClientBuilder().
				WithScheme(k8sClient.Scheme()).
				WithStatusSubresource(invalidCluster).
				WithObjects(invalidCluster).
				Build()

			reconciler := &ServerNodeClusterReconciler{
				Client: fakeClient,
				Scheme: k8sClient.Scheme(),
			}

			key := types.NamespacedName{Name: invalidCluster.Name, Namespace: resourceNamespace}
			res, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: key})
			Expect(err).NotTo(HaveOccurred())
			Expect(res.RequeueAfter).To(BeZero())

			sts := &appsv1.StatefulSet{}
			Expect(apierrors.IsNotFound(fakeClient.Get(ctx, key, sts))).To(BeTrue())

			updated := &appsv1alpha1.ServerNodeCluster{}
			Expect(fakeClient.Get(ctx, key, updated)).To(Succeed())
			Expect(updated.Status.Phase).To(Equal(appsv1alpha1.ClusterPhaseDegraded))
			readyCond := apimeta.FindStatusCondition(updated.Status.Conditions, conditionTypeReady)
			Expect(readyCond).NotTo(BeNil())
			Expect(readyCond.Status).To(Equal(metav1.ConditionFalse))
			Expect(readyCond.Reason).To(Equal(conditionReasonInvalidSpec))
		})
	})
})
