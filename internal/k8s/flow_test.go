package k8s

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestFlowForNamespace(t *testing.T) {
	one := int32(1)
	deploys := []appsv1.Deployment{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "api"},
			Spec: appsv1.DeploymentSpec{
				Replicas: &one,
				Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "api"}},
			},
		},
	}
	pods := []corev1.Pod{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "api-xxx", Labels: map[string]string{"app": "api"}},
			Status: corev1.PodStatus{
				Phase:             corev1.PodRunning,
				ContainerStatuses: []corev1.ContainerStatus{{Ready: true}},
			},
		},
		{ObjectMeta: metav1.ObjectMeta{Name: "suelto"}},
	}
	port := int32(30080)
	services := []corev1.Service{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "api"},
			Spec: corev1.ServiceSpec{
				Type:  corev1.ServiceTypeLoadBalancer,
				Ports: []corev1.ServicePort{{Port: 80, NodePort: port, Protocol: corev1.ProtocolTCP}},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{Name: "dns"},
			Spec: corev1.ServiceSpec{
				Type:  corev1.ServiceTypeClusterIP,
				Ports: []corev1.ServicePort{{Port: 53, Protocol: corev1.ProtocolTCP}},
			},
		},
	}
	endpoints := []corev1.Endpoints{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "api"},
			Subsets: []corev1.EndpointSubset{{
				Addresses: []corev1.EndpointAddress{
					{IP: "10.0.0.1", TargetRef: &corev1.ObjectReference{Kind: "Pod", Name: "api-xxx"}},
				},
			}},
		},
		{
			ObjectMeta: metav1.ObjectMeta{Name: "dns"},
			Subsets: []corev1.EndpointSubset{{
				Addresses: []corev1.EndpointAddress{{IP: "10.96.0.10"}},
			}},
		},
	}
	doc := FlowForNamespace(services, endpoints, deploys, pods)

	if len(doc.Links) != 1 || doc.Links[0].Deploy != "api" || doc.Links[0].TotalPods != 1 {
		t.Errorf("links mal: %+v", doc.Links)
	}
	if len(doc.Links) == 1 && doc.Links[0].Ports[0] != "80:30080/TCP" {
		t.Errorf("puerto mal: %v", doc.Links[0].Ports)
	}
	if len(doc.ClusterIPs) != 1 || doc.ClusterIPs[0].Endpoints[0] != "10.96.0.10" {
		t.Errorf("clusterips mal: %+v", doc.ClusterIPs)
	}
	if len(doc.Deploys) != 1 || len(doc.Deploys[0].Pods) != 1 {
		t.Errorf("deploys mal: %+v", doc.Deploys)
	}
	if doc := DemoFlowFor("desconocido"); len(doc.Deploys) != 0 {
		t.Error("demo desconocido debería estar vacío")
	}
	if doc := DemoFlowFor("default"); len(doc.Links) != 1 || len(doc.Deploys) != 3 {
		t.Errorf("demo default mal: %+v", doc)
	}
}
