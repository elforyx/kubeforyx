package reload

import (
	platformv1alpha1 "github.com/elforyx/kubeforyx/api/v1alpha1"
	"sort"
)

// References contains the configuration dependencies of an Application.
type References struct {
	ConfigMaps []string
	Secrets    []string
}

// CollectReferences discovers configuration dependencies.
func CollectReferences(app *platformv1alpha1.Application) References {
	if app.Spec.Reload == nil || !app.Spec.Reload.Enabled {
		return References{}
	}

	configMaps := make(map[string]struct{})
	secrets := make(map[string]struct{})

	// Collect references from envFrom.
	for _, source := range app.Spec.Container.EnvFrom {
		if source.ConfigMapRef != nil {
			configMaps[source.ConfigMapRef.Name] = struct{}{}
		}

		if source.SecretRef != nil {
			secrets[source.SecretRef.Name] = struct{}{}
		}
	}

	// Collect references from individual environment variables.
	for _, env := range app.Spec.Container.Env {
		if env.ValueFrom == nil {
			continue
		}

		if env.ValueFrom.ConfigMapKeyRef != nil {
			configMaps[env.ValueFrom.ConfigMapKeyRef.Name] = struct{}{}
		}

		if env.ValueFrom.SecretKeyRef != nil {
			secrets[env.ValueFrom.SecretKeyRef.Name] = struct{}{}
		}
	}

	return References{
		ConfigMaps: sortedKeys(configMaps),
		Secrets:    sortedKeys(secrets),
	}
}

// sortedKeys returns unique names in deterministic order.
func sortedKeys(values map[string]struct{}) []string {
	keys := make([]string, 0, len(values))

	for key := range values {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys
}
