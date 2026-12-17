package v1alpha1

// ApplicationSpec defines the desired state of Application
// +kubebuilder:validation:XValidation:rule="!has(self.ingress) || has(self.service)",message="Ingress requires a Service"
// +kubebuilder:validation:XValidation:rule="!has(self.ingress) || (has(self.service) && self.ingress.rules.all(r, r.paths.all(p, self.service.ports.exists(s, s.protocol == 'TCP' && (type(p.servicePort) == int ? s.port == p.servicePort : has(s.name) && s.name == p.servicePort)))))",message="Ingress paths must reference an existing TCP service port"
// +kubebuilder:validation:XValidation:rule="!has(self.service) || self.service.ports.all(p, !has(p.targetPort) || type(p.targetPort) == int || (has(self.container.ports) && self.container.ports.exists(c, has(c.name) && c.name == p.targetPort && c.protocol == p.protocol)))",message="Named target ports must match a declared container port name and protocol"
type ApplicationSpec struct {

	// Replicas specifies the desired number of replicas.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Optional
	Replicas *int32 `json:"replicas,omitempty"`

	// Service specifies the application network exposure.
	// +optional
	Service *ServiceSpec `json:"service,omitempty"`

	// Container specifies the main application container.
	// +kubebuilder:validation:Required
	Container ContainerSpec `json:"container"`

	// PodLabels specifies additional labels for application Pods.
	// +optional
	// +mapType=granular
	PodLabels map[string]string `json:"podLabels,omitempty"`

	// +optional
	Ingress *IngressSpec `json:"ingress,omitempty"`

	// +optional
	Reload *ReloadSpec `json:"reload,omitempty"`
}
