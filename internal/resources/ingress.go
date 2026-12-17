package resources

import (
	platformv1alpha1 "github.com/elforyx/kubeforyx/api/v1alpha1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

// BuildIngress constructs the desired Ingress for an Application.
func BuildIngress(app *platformv1alpha1.Application) *networkingv1.Ingress {
	spec := app.Spec.Ingress

	if spec == nil {
		return nil
	}

	rules := make([]networkingv1.IngressRule, 0, len(spec.Rules))

	for _, rule := range spec.Rules {
		paths := make([]networkingv1.HTTPIngressPath, 0, len(rule.Paths))

		for _, path := range rule.Paths {
			pathType := path.PathType
			if pathType == "" {
				pathType = networkingv1.PathTypePrefix
			}

			backendPort := networkingv1.ServiceBackendPort{}

			if path.ServicePort.Type == intstr.Int {
				backendPort.Number = path.ServicePort.IntVal
			} else {
				backendPort.Name = path.ServicePort.StrVal
			}

			paths = append(paths, networkingv1.HTTPIngressPath{
				Path:     path.Path,
				PathType: &pathType,
				Backend: networkingv1.IngressBackend{
					Service: &networkingv1.IngressServiceBackend{
						Name: app.Name,
						Port: backendPort,
					},
				},
			})
		}

		rules = append(rules, networkingv1.IngressRule{
			Host: rule.Host,
			IngressRuleValue: networkingv1.IngressRuleValue{
				HTTP: &networkingv1.HTTPIngressRuleValue{
					Paths: paths,
				},
			},
		})
	}

	var tls []networkingv1.IngressTLS

	for _, entry := range spec.TLS {
		tls = append(tls, networkingv1.IngressTLS{
			Hosts:      append([]string(nil), entry.Hosts...),
			SecretName: entry.SecretName,
		})
	}

	return &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:        app.Name,
			Namespace:   app.Namespace,
			Annotations: spec.Annotations,
			Labels: map[string]string{
				"app.kubernetes.io/instance":   app.Name,
				"app.kubernetes.io/managed-by": "kubeforyx",
			},
		},
		Spec: networkingv1.IngressSpec{
			IngressClassName: spec.ClassName,
			Rules:            rules,
			TLS:              tls,
		},
	}
}
