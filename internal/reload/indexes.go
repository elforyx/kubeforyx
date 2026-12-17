package reload

import (
	"context"

	platformv1alpha1 "github.com/elforyx/kubeforyx/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	ConfigMapIndex = "reload.configMaps"
	SecretIndex    = "reload.secrets"
)

// RegisterIndexes registers configuration dependency indexes.
func RegisterIndexes(ctx context.Context, indexer client.FieldIndexer) error {
	if err := indexer.IndexField(
		ctx,
		&platformv1alpha1.Application{},
		ConfigMapIndex,
		func(obj client.Object) []string {
			app := obj.(*platformv1alpha1.Application)
			return CollectReferences(app).ConfigMaps
		},
	); err != nil {
		return err
	}

	return indexer.IndexField(
		ctx,
		&platformv1alpha1.Application{},
		SecretIndex,
		func(obj client.Object) []string {
			app := obj.(*platformv1alpha1.Application)
			return CollectReferences(app).Secrets
		},
	)
}
