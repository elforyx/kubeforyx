package reload

import (
	"reflect"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

// ConfigMapPredicate filters metadata-only updates.
func ConfigMapPredicate() predicate.Predicate {
	return predicate.Funcs{
		UpdateFunc: func(e event.UpdateEvent) bool {
			oldCM := e.ObjectOld.(*corev1.ConfigMap)
			newCM := e.ObjectNew.(*corev1.ConfigMap)

			return !reflect.DeepEqual(oldCM.Data, newCM.Data) ||
				!reflect.DeepEqual(oldCM.BinaryData, newCM.BinaryData)
		},
	}
}

// SecretPredicate filters metadata-only updates.
func SecretPredicate() predicate.Predicate {
	return predicate.Funcs{
		UpdateFunc: func(e event.UpdateEvent) bool {
			oldSecret := e.ObjectOld.(*corev1.Secret)
			newSecret := e.ObjectNew.(*corev1.Secret)

			return !reflect.DeepEqual(oldSecret.Data, newSecret.Data)
		},
	}
}
