package v1alpha1

// ReloadSpec defines automatic configuration reload behavior.
type ReloadSpec struct {
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`
}
