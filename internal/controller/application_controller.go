/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	platformv1alpha1 "github.com/elforyx/kubeforyx/api/v1alpha1"
	"github.com/elforyx/kubeforyx/internal/reload"
	"github.com/elforyx/kubeforyx/internal/resources"
	"github.com/elforyx/kubeforyx/internal/status"

	"errors"
)

// ApplicationReconciler reconciles an Application object.
type ApplicationReconciler struct {
	client.Client
	Scheme    *runtime.Scheme
	ReloadKey []byte
}

// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups=networking.k8s.io,resources=ingresses,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=platform.elforyx.com,resources=applications,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=platform.elforyx.com,resources=applications/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=platform.elforyx.com,resources=applications/finalizers,verbs=update

// Reconcile moves the current state toward the desired Application state.
// Reconcile moves the current state toward the desired Application state.
func (r *ApplicationReconciler) Reconcile(
	ctx context.Context,
	req ctrl.Request,
) (ctrl.Result, error) {
	logger := logf.FromContext(ctx)

	application := &platformv1alpha1.Application{}

	if err := r.Get(ctx, req.NamespacedName, application); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	logger.Info("Reconciling application",
		"name", application.Name,
		"namespace", application.Namespace,
		"generation", application.Generation,
	)

	previousStatus := application.Status.DeepCopy()

	// Reconcile managed resources.
	deployment, reconcileErr := r.reconcileDeployment(ctx, application)

	if reconcileErr == nil {
		reconcileErr = r.reconcileService(ctx, application)
	}

	if reconcileErr == nil {
		reconcileErr = r.reconcileIngress(ctx, application)
	}

	// Compute the Application status.
	if reconcileErr != nil {
		status.SetReconcileError(application, reconcileErr)
	} else {
		status.UpdateFromDeployment(application, deployment)
	}

	// Persist the status only when it changes.
	if !equality.Semantic.DeepEqual(previousStatus, &application.Status) {
		if err := r.Status().Update(ctx, application); err != nil {
			if apierrors.IsConflict(err) && reconcileErr == nil {
				return ctrl.Result{Requeue: true}, nil
			}

			return ctrl.Result{}, errors.Join(reconcileErr, err)
		}
	}

	return ctrl.Result{}, reconcileErr
}

// reconcileDeployment reconciles the desired Deployment.
func (r *ApplicationReconciler) reconcileDeployment(
	ctx context.Context,
	app *platformv1alpha1.Application,
) (*appsv1.Deployment, error) {

	desired := resources.BuildDeployment(app)

	fingerprint, err := reload.ComputeFingerprint(
		ctx, r.Client, app, r.ReloadKey,
	)
	if err != nil {
		return nil, err
	}

	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      desired.Name,
			Namespace: desired.Namespace,
		},
	}

	operation, err := controllerutil.CreateOrUpdate(
		ctx,
		r.Client,
		deployment,
		func() error {

			// Prevent adoption of unmanaged Deployments.
			if deployment.ResourceVersion != "" &&
				!metav1.IsControlledBy(deployment, app) {
				return fmt.Errorf(
					"deployment %s/%s is not controlled by this application",
					deployment.Namespace,
					deployment.Name,
				)
			}

			// Set the Application as the controller owner.
			if err := controllerutil.SetControllerReference(
				app, deployment, r.Scheme,
			); err != nil {
				return err
			}

			// Reconcile managed Deployment fields.
			deployment.Labels = desired.Labels
			deployment.Spec.Replicas = desired.Spec.Replicas
			deployment.Spec.Selector = desired.Spec.Selector
			deployment.Spec.Template.Labels = desired.Spec.Template.Labels

			annotations := deployment.Spec.Template.Annotations

			if fingerprint != "" {
				if annotations == nil {
					annotations = make(map[string]string)
				}

				annotations[reload.AnnotationKey] = fingerprint
			} else {
				delete(annotations, reload.AnnotationKey)
			}

			deployment.Spec.Template.Annotations = annotations

			// Reconcile the main container while preserving
			// Kubernetes defaults and additional containers.
			desiredContainer := desired.Spec.Template.Spec.Containers[0]

			containers := &deployment.Spec.Template.Spec.Containers

			found := false

			for i := range *containers {
				container := &(*containers)[i]

				if container.Name == desiredContainer.Name {
					container.Image = desiredContainer.Image
					container.Ports = desiredContainer.Ports
					container.Resources = desiredContainer.Resources
					container.Env = desiredContainer.Env
					container.EnvFrom = desiredContainer.EnvFrom

					found = true
					break
				}
			}

			// Create the main container if it does not exist.
			if !found {
				*containers = append(*containers, desiredContainer)
			}

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	logf.FromContext(ctx).Info(
		"Deployment reconciled",
		"operation", operation,
	)

	return deployment, nil
}

// reconcileService reconciles the lifecycle of the Application Service.
func (r *ApplicationReconciler) reconcileService(
	ctx context.Context,
	app *platformv1alpha1.Application,
) error {
	desired := resources.BuildService(app)

	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
		},
	}

	// Delete the owned Service when it is no longer desired.
	if desired == nil {
		if err := r.Get(ctx, client.ObjectKeyFromObject(service), service); err != nil {
			return client.IgnoreNotFound(err)
		}

		if !metav1.IsControlledBy(service, app) {
			return nil
		}

		return client.IgnoreNotFound(r.Delete(ctx, service,
			client.Preconditions{UID: &service.UID},
		))
	}

	operation, err := controllerutil.CreateOrUpdate(
		ctx,
		r.Client,
		service,
		func() error {
			// Prevent adoption of unmanaged Services.
			if service.ResourceVersion != "" &&
				!metav1.IsControlledBy(service, app) {
				return fmt.Errorf(
					"service %s/%s is not controlled by this application",
					service.Namespace,
					service.Name,
				)
			}

			if err := controllerutil.SetControllerReference(
				app, service, r.Scheme,
			); err != nil {
				return err
			}

			// Preserve allocated NodePorts when applicable.
			for i := range desired.Spec.Ports {
				port := &desired.Spec.Ports[i]

				if desired.Spec.Type == corev1.ServiceTypeClusterIP {
					continue
				}

				for _, existing := range service.Spec.Ports {
					if existing.Port == port.Port &&
						existing.Protocol == port.Protocol {
						port.NodePort = existing.NodePort
						break
					}
				}
			}

			// Reconcile managed fields without replacing the entire spec.
			service.Labels = desired.Labels
			service.Spec.Type = desired.Spec.Type
			service.Spec.Selector = desired.Spec.Selector
			service.Spec.Ports = desired.Spec.Ports

			return nil
		},
	)

	if err != nil {
		return err
	}

	logf.FromContext(ctx).Info(
		"Service reconciled",
		"operation", operation,
	)

	return nil
}

func (r *ApplicationReconciler) reconcileIngress(
	ctx context.Context,
	app *platformv1alpha1.Application,
) error {
	desired := resources.BuildIngress(app)

	ingress := &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
		},
	}

	if desired == nil {
		if err := r.Get(ctx, client.ObjectKeyFromObject(ingress), ingress); err != nil {
			return client.IgnoreNotFound(err)
		}

		if !metav1.IsControlledBy(ingress, app) {
			return nil
		}

		return client.IgnoreNotFound(
			r.Delete(ctx, ingress, client.Preconditions{
				UID: &ingress.UID,
			}),
		)
	}

	operation, err := controllerutil.CreateOrUpdate(
		ctx, r.Client, ingress, func() error {
			if ingress.ResourceVersion != "" &&
				!metav1.IsControlledBy(ingress, app) {
				return fmt.Errorf(
					"ingress %s/%s is not controlled by this application",
					ingress.Namespace,
					ingress.Name,
				)
			}

			if err := controllerutil.SetControllerReference(
				app, ingress, r.Scheme,
			); err != nil {
				return err
			}

			ingress.Labels = desired.Labels
			ingress.Annotations = desired.Annotations
			ingress.Spec = desired.Spec

			return nil
		},
	)

	if err != nil {
		return err
	}

	logf.FromContext(ctx).Info(
		"Ingress reconciled",
		"operation", operation,
	)

	return nil
}

func (r *ApplicationReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if err := reload.RegisterIndexes(
		context.Background(),
		mgr.GetFieldIndexer(),
	); err != nil {
		return err
	}

	return ctrl.NewControllerManagedBy(mgr).
		For(
			&platformv1alpha1.Application{},
			builder.WithPredicates(predicate.GenerationChangedPredicate{}),
		).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Owns(&networkingv1.Ingress{}).
		Watches(
			&corev1.ConfigMap{},
			handler.EnqueueRequestsFromMapFunc(
				reload.MapDependencies(r.Client, reload.ConfigMapIndex),
			),
			builder.WithPredicates(reload.ConfigMapPredicate()),
		).
		Watches(
			&corev1.Secret{},
			handler.EnqueueRequestsFromMapFunc(
				reload.MapDependencies(r.Client, reload.SecretIndex),
			),
			builder.WithPredicates(reload.SecretPredicate()),
		).
		Named("application").
		Complete(r)
}
