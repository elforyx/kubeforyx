package v1alpha1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// ApplicationStatus defines the observed state of Application.
type ApplicationStatus struct {
	// ObservedGeneration is the latest generation processed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Replicas is the total number of observed replicas.
	// +optional
	Replicas int32 `json:"replicas"`

	// ReadyReplicas is the number of replicas that are ready.
	// +optional
	ReadyReplicas int32 `json:"readyReplicas"`

	// AvailableReplicas is the number of available replicas.
	// +optional
	AvailableReplicas int32 `json:"availableReplicas"`

	// UpdatedReplicas is the number of replicas using the desired Pod template.
	// +optional
	UpdatedReplicas int32 `json:"updatedReplicas"`

	// Conditions represents the current state of the Application.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}
