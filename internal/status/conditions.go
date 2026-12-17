package status

import (
	platformv1alpha1 "github.com/elforyx/kubeforyx/api/v1alpha1"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	ConditionAvailable   = "Available"
	ConditionProgressing = "Progressing"
	ConditionDegraded    = "Degraded"
)

// SetCondition creates or updates an Application condition.
func SetCondition(
	app *platformv1alpha1.Application,
	conditionType string,
	conditionStatus metav1.ConditionStatus,
	reason string,
	message string,
) {
	meta.SetStatusCondition(
		&app.Status.Conditions,
		metav1.Condition{
			Type:               conditionType,
			Status:             conditionStatus,
			Reason:             reason,
			Message:            message,
			ObservedGeneration: app.Generation,
		},
	)
}

// UpdateFromDeployment updates the observed Application state.
func UpdateFromDeployment(
	app *platformv1alpha1.Application,
	deployment *appsv1.Deployment,
) {
	app.Status.ObservedGeneration = app.Generation
	app.Status.Replicas = deployment.Status.Replicas
	app.Status.ReadyReplicas = deployment.Status.ReadyReplicas
	app.Status.AvailableReplicas = deployment.Status.AvailableReplicas
	app.Status.UpdatedReplicas = deployment.Status.UpdatedReplicas

	desired := int32(1)

	if app.Spec.Replicas != nil {
		desired = *app.Spec.Replicas
	}

	// Ensure the Deployment controller has observed the latest generation.
	current := deployment.Status.ObservedGeneration ==
		deployment.Generation

	available := current &&
		deployment.Status.Replicas == desired &&
		deployment.Status.UpdatedReplicas == desired &&
		deployment.Status.AvailableReplicas == desired

	degraded := false

	if current {
		for _, condition := range deployment.Status.Conditions {
			if condition.Type == appsv1.DeploymentProgressing &&
				condition.Reason == "ProgressDeadlineExceeded" &&
				condition.Status == "False" {
				degraded = true
				break
			}
		}
	}

	switch {
	case degraded:
		SetCondition(app, ConditionAvailable, metav1.ConditionFalse,
			"DeploymentFailed", "Deployment is not available")

		SetCondition(app, ConditionProgressing, metav1.ConditionFalse,
			"ProgressDeadlineExceeded", "Deployment progress deadline exceeded")

		SetCondition(app, ConditionDegraded, metav1.ConditionTrue,
			"DeploymentFailed", "Deployment failed to converge")

	case available:
		SetCondition(app, ConditionAvailable, metav1.ConditionTrue,
			"DesiredStateReached", "Deployment has reached its desired state")

		SetCondition(app, ConditionProgressing, metav1.ConditionFalse,
			"DeploymentComplete", "Deployment is up to date")

		SetCondition(app, ConditionDegraded, metav1.ConditionFalse,
			"NoFailureDetected", "No deployment failure detected")

	default:
		SetCondition(app, ConditionAvailable, metav1.ConditionFalse,
			"DeploymentNotReady", "Deployment has not reached its desired state")

		SetCondition(app, ConditionProgressing, metav1.ConditionTrue,
			"DeploymentProgressing", "Waiting for deployment convergence")

		SetCondition(app, ConditionDegraded, metav1.ConditionFalse,
			"NoFailureDetected", "No deployment failure detected")
	}
}

// SetReconcileError reports a reconciliation failure.
func SetReconcileError(
	app *platformv1alpha1.Application,
	err error,
) {
	app.Status.ObservedGeneration = app.Generation

	SetCondition(app, ConditionAvailable, metav1.ConditionUnknown,
		"ReconcileFailed", "Unable to confirm deployment availability")

	SetCondition(app, ConditionProgressing, metav1.ConditionUnknown,
		"ReconcileFailed", "Unable to confirm deployment progress")

	SetCondition(app, ConditionDegraded, metav1.ConditionTrue,
		"ReconcileFailed", err.Error())
}
