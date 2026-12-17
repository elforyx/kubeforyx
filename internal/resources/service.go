package resources

import (
	platformv1alpha1 "github.com/elforyx/kubeforyx/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

// BuildService constructs the desired Service for an Application.
func BuildService(app *platformv1alpha1.Application) *corev1.Service {
	if app.Spec.Service == nil {
		return nil
	}

	selector := map[string]string{
		"app.kubernetes.io/instance":   app.Name,
		"app.kubernetes.io/managed-by": "kubeforyx",
	}

	ports := make([]corev1.ServicePort, 0, len(app.Spec.Service.Ports))

	for _, port := range app.Spec.Service.Ports {
		targetPort := intstr.FromInt32(port.Port)

		if port.TargetPort != nil {
			targetPort = *port.TargetPort
		}

		ports = append(ports, corev1.ServicePort{
			Name:       port.Name,
			Port:       port.Port,
			Protocol:   corev1.Protocol(port.Protocol),
			TargetPort: targetPort,
		})
	}

	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
			Labels:    selector,
		},
		Spec: corev1.ServiceSpec{
			Type:     app.Spec.Service.Type,
			Selector: selector,
			Ports:    ports,
		},
	}
}
