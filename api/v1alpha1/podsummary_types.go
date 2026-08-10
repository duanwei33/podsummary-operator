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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// PodSummarySpec defines the desired behavior of the Pod summary.
type PodSummarySpec struct {
	// TargetNamespaces restricts the summary to the listed namespaces.
	// If empty, all namespaces in the cluster are summarized.
	// +optional
	TargetNamespaces []string `json:"targetNamespaces,omitempty"`

	// LabelSelector restricts the summary to Pods matching the label selector.
	// +optional
	LabelSelector *metav1.LabelSelector `json:"labelSelector,omitempty"`

	// RefreshInterval is the reconcile requeue interval (e.g. "30s", "5m").
	// +optional
	// +kubebuilder:validation:Pattern="^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"
	RefreshInterval string `json:"refreshInterval,omitempty"`
}

// PodSummaryStatus records the summary results.
type PodSummaryStatus struct {
	// TotalPods is the total number of Pods covered by the summary.
	// +optional
	TotalPods int32 `json:"totalPods"`

	// RunningPods is the number of Pods in the Running phase.
	// +optional
	RunningPods int32 `json:"runningPods"`

	// PendingPods is the number of Pods in the Pending phase.
	// +optional
	PendingPods int32 `json:"pendingPods"`

	// FailedPods is the number of Pods in the Failed phase.
	// +optional
	FailedPods int32 `json:"failedPods"`

	// SucceededPods is the number of Pods in the Succeeded phase.
	// +optional
	SucceededPods int32 `json:"succeededPods"`

	// LastUpdated is the time when the summary was last computed.
	// +optional
	LastUpdated metav1.Time `json:"lastUpdated,omitempty"`

	// Conditions is the standard list of status conditions.
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Total",type="integer",JSONPath=".status.totalPods"
// +kubebuilder:printcolumn:name="Running",type="integer",JSONPath=".status.runningPods"
// +kubebuilder:printcolumn:name="Pending",type="integer",JSONPath=".status.pendingPods"
// +kubebuilder:printcolumn:name="LastUpdated",type="date",JSONPath=".status.lastUpdated"

// PodSummary is the Schema for the podsummary API.
type PodSummary struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PodSummarySpec   `json:"spec,omitempty"`
	Status PodSummaryStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// PodSummaryList contains a list of PodSummary.
type PodSummaryList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []PodSummary `json:"items"`
}

func init() {
	SchemeBuilder.Register(&PodSummary{}, &PodSummaryList{})
}
