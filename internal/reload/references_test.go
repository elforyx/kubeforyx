package reload

import (
	"reflect"
	"testing"

	platformv1alpha1 "github.com/elforyx/kubeforyx/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
)

func TestCollectReferences(t *testing.T) {
	app := &platformv1alpha1.Application{}

	app.Spec.Reload = &platformv1alpha1.ReloadSpec{
		Enabled: true,
	}

	app.Spec.Container.EnvFrom = []corev1.EnvFromSource{
		{
			ConfigMapRef: &corev1.ConfigMapEnvSource{
				LocalObjectReference: corev1.LocalObjectReference{
					Name: "app-config",
				},
			},
		},
		{
			SecretRef: &corev1.SecretEnvSource{
				LocalObjectReference: corev1.LocalObjectReference{
					Name: "app-secret",
				},
			},
		},
	}

	app.Spec.Container.Env = []corev1.EnvVar{
		{
			Name: "APP_ENV",
			ValueFrom: &corev1.EnvVarSource{
				ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: "app-config",
					},
					Key: "APP_ENV",
				},
			},
		},
	}

	t.Run("Collect and deduplicate references", func(t *testing.T) {
		expected := References{
			ConfigMaps: []string{"app-config"},
			Secrets:    []string{"app-secret"},
		}

		actual := CollectReferences(app)

		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf("expected %v, got %v", expected, actual)
		}
	})

	t.Run("Reload disabled", func(t *testing.T) {
		app.Spec.Reload.Enabled = false

		actual := CollectReferences(app)

		if len(actual.ConfigMaps) != 0 || len(actual.Secrets) != 0 {
			t.Fatal("expected no configuration references")
		}
	})
}