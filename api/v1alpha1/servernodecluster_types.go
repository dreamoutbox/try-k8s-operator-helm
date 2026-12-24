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

package v1alpha1

import (
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// ServerNodeClusterSpec defines the desired state of ServerNodeCluster.
type ServerNodeClusterSpec struct {
	// Replicas is the desired number of server-node pods in the cluster.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default=1
	// +optional
	Replicas int32 `json:"replicas"`

	// Image is the container image for each server-node pod.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Required
	Image string `json:"image"`

	// StorageSize is the persistent volume claim size requested per server-node pod.
	// +kubebuilder:default="1Gi"
	// +kubebuilder:validation:XValidation:rule="quantity(self).isGreaterThan(quantity('0'))",message="storageSize must be greater than 0"
	// +optional
	StorageSize resource.Quantity `json:"storageSize,omitempty"`
}

// ServerNodeClusterStatus defines the observed state of ServerNodeCluster.
type ServerNodeClusterStatus struct {
	// ReadyReplicas is the number of server-node pods currently ready.
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// Phase is a high-level summary of the cluster lifecycle state.
	// +optional
	Phase ClusterPhase `json:"phase,omitempty"`

	// Conditions represent the current state of the ServerNodeCluster resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Replicas",type="integer",JSONPath=".spec.replicas"
// +kubebuilder:printcolumn:name="Ready",type="integer",JSONPath=".status.readyReplicas"
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"

// ServerNodeCluster is the Schema for the servernodeclusters API
type ServerNodeCluster struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of ServerNodeCluster
	// +required
	Spec ServerNodeClusterSpec `json:"spec"`

	// status defines the observed state of ServerNodeCluster
	// +optional
	Status ServerNodeClusterStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// ServerNodeClusterList contains a list of ServerNodeCluster
type ServerNodeClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ServerNodeCluster `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ServerNodeCluster{}, &ServerNodeClusterList{})
		return nil
	})
}
