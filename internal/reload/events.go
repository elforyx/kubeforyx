package reload

import (
	"context"

	platformv1alpha1 "github.com/elforyx/kubeforyx/api/v1alpha1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// MapDependencies maps configuration events to dependent Applications.
func MapDependencies(c client.Client, index string) handler.MapFunc {
	return func(ctx context.Context, obj client.Object) []reconcile.Request {
		applications := &platformv1alpha1.ApplicationList{}

		err := c.List(
			ctx,
			applications,
			client.InNamespace(obj.GetNamespace()),
			client.MatchingFields{
				index: obj.GetName(),
			},
		)

		if err != nil {
			logf.FromContext(ctx).Error(
				err, "Unable to find dependent applications",
			)
			return nil
		}

		requests := make([]reconcile.Request, 0, len(applications.Items))

		for _, app := range applications.Items {
			requests = append(requests, reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      app.Name,
					Namespace: app.Namespace,
				},
			})
		}

		return requests
	}
}
