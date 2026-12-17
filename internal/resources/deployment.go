package resources

import (
	platformv1alpha1 "github.com/elforyx/kubeforyx/api/v1alpha1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BuildDeployment constructs the desired Deployment for an Application.
func BuildDeployment(app *platformv1alpha1.Application) *appsv1.Deployment {
	selector := map[string]string{
		"app.kubernetes.io/instance":   app.Name,
		"app.kubernetes.io/managed-by": "kubeforyx",
	}

	labels := make(map[string]string)

	for key, value := range app.Spec.PodLabels {
		labels[key] = value
	}

	for key, value := range selector {
		labels[key] = value
	}

	var ports []corev1.ContainerPort

	for _, port := range app.Spec.Container.Ports {
		ports = append(ports, corev1.ContainerPort{
			Name:          port.Name,
			ContainerPort: port.ContainerPort,
			Protocol:      corev1.Protocol(port.Protocol),
		})
	}

	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: app.Spec.Replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: selector,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:      "application",
							Image:     app.Spec.Container.Image,
							Ports:     ports,
							Resources: *app.Spec.Container.Resources.DeepCopy(),
							Env:       app.Spec.Container.Env,
							EnvFrom:   app.Spec.Container.EnvFrom,
						},
					},
				},
			},
		},
	}
}
