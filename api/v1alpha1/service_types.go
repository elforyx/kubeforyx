package v1alpha1

import corev1 "k8s.io/api/core/v1"

// ServiceSpec defines how the application is exposed.
type ServiceSpec struct {
	// Type specifies the Kubernetes Service type.
	// +kubebuilder:default=ClusterIP
	// +kubebuilder:validation:Enum=ClusterIP;NodePort;LoadBalancer
	// +optional
	Type corev1.ServiceType `json:"type,omitempty"`

	// Ports specifies the service ports.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=16
	// +listType=map
	// +listMapKey=port
	// +listMapKey=protocol
	Ports []ServicePortSpec `json:"ports"`
}
