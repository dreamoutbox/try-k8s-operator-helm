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

// ClusterPhase represents the high-level lifecycle state of a ServerNodeCluster.
// +kubebuilder:validation:Enum=Pending;Running;Degraded
type ClusterPhase string

const (
	// ClusterPhasePending indicates the cluster is initializing and has no ready replicas yet.
	ClusterPhasePending ClusterPhase = "Pending"

	// ClusterPhaseRunning indicates all desired replicas are ready.
	ClusterPhaseRunning ClusterPhase = "Running"

	// ClusterPhaseDegraded indicates fewer than the desired replicas are ready after startup.
	ClusterPhaseDegraded ClusterPhase = "Degraded"
)
