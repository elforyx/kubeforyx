package reload

import (
	"context"

	platformv1alpha1 "github.com/elforyx/kubeforyx/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const AnnotationKey = "platform.elforyx.com/configuration-hash"

type resourceState struct {
	Kind       string
	Name       string
	Missing    bool
	Data       map[string]string
	BinaryData map[string][]byte
}

// ComputeFingerprint computes a keyed fingerprint of configuration dependencies.
func ComputeFingerprint(
	ctx context.Context,
	c client.Client,
	app *platformv1alpha1.Application,
	key []byte,
) (string, error) {
	if app.Spec.Reload == nil || !app.Spec.Reload.Enabled {
		return "", nil
	}

	refs := CollectReferences(app)
	states := make([]resourceState, 0)

	collect := func(kind, name string, obj client.Object) error {
		state := resourceState{
			Kind: kind,
			Name: name,
		}

		err := c.Get(ctx, client.ObjectKey{
			Namespace: app.Namespace,
			Name:      name,
		}, obj)

		if apierrors.IsNotFound(err) {
			state.Missing = true
		} else if err != nil {
			return err
		} else {
			switch resource := obj.(type) {
			case *corev1.ConfigMap:
				state.Data = resource.Data
				state.BinaryData = resource.BinaryData
			case *corev1.Secret:
				state.BinaryData = resource.Data
			}
		}

		states = append(states, state)

		return nil
	}

	for _, name := range refs.ConfigMaps {
		if err := collect("ConfigMap", name, &corev1.ConfigMap{}); err != nil {
			return "", err
		}
	}

	for _, name := range refs.Secrets {
		if err := collect("Secret", name, &corev1.Secret{}); err != nil {
			return "", err
		}
	}

	if len(states) == 0 {
		return "", nil
	}

	return HashContent(key, struct {
		ApplicationUID string
		Resources      []resourceState
	}{
		ApplicationUID: string(app.UID),
		Resources:      states,
	})
}
