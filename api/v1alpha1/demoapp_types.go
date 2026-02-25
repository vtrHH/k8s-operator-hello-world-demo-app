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

// DemoAppSpec defines the desired state of DemoApp.
// When you create a DemoApp resource, the operator will deploy a Deployment and Service
// into the cluster based on these fields.
type DemoAppSpec struct {
	// image is the container image to deploy (e.g. "vtrhh/hello-world-app")
	// +kubebuilder:default="vtrhh/hello-world-app"
	// +optional
	Image string `json:"image,omitempty"`

	// replicas is the number of pod replicas to run
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=10
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// port is the container port the app listens on
	// +kubebuilder:default=80
	// +optional
	Port int32 `json:"port,omitempty"`
}

// DemoAppStatus defines the observed state of DemoApp.
type DemoAppStatus struct {
	// availableReplicas is the number of ready replicas
	AvailableReplicas int32 `json:"availableReplicas,omitempty"`

	// conditions represent the current state of the DemoApp resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Image",type=string,JSONPath=`.spec.image`
// +kubebuilder:printcolumn:name="Replicas",type=integer,JSONPath=`.spec.replicas`
// +kubebuilder:printcolumn:name="Available",type=integer,JSONPath=`.status.availableReplicas`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// DemoApp is the Schema for the demoapps API
type DemoApp struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of DemoApp
	// +required
	Spec DemoAppSpec `json:"spec"`

	// status defines the observed state of DemoApp
	// +optional
	Status DemoAppStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// DemoAppList contains a list of DemoApp
type DemoAppList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []DemoApp `json:"items"`
}

func init() {
	SchemeBuilder.Register(&DemoApp{}, &DemoAppList{})
}
