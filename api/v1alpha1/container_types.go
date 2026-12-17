package v1alpha1

import corev1 "k8s.io/api/core/v1"

// ContainerSpec defines the main application container.
// ContainerSpec defines the main application container.
// +structType=granular
type ContainerSpec struct {
	// Image specifies the container image.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Image string `json:"image"`

	// Ports specifies the container ports.
	// +optional
	// +kubebuilder:validation:MaxItems=64
	// +kubebuilder:validation:XValidation:rule="self.all(p, !has(p.name) || self.filter(c, has(c.name) && c.name == p.name).size() == 1)",message="Container port names must be unique"
	Ports []ContainerPortSpec `json:"ports,omitempty"`

	// Resources specifies the container resource requirements.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// +optional
	// +listType=map
	// +listMapKey=name
	Env []corev1.EnvVar `json:"env,omitempty"`

	// +optional
	// +listType=atomic
	EnvFrom []corev1.EnvFromSource `json:"envFrom,omitempty"`
}
