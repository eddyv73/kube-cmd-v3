package k8s

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestNetForNamespace(t *testing.T) {
	replicas := int32(1)
	deployments := []appsv1.Deployment{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "web"},
			Spec: appsv1.DeploymentSpec{
				Replicas: &replicas,
				Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "web"}},
			},
			Status: appsv1.DeploymentStatus{ReadyReplicas: 1},
		},
	}
	services := []corev1.Service{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "web"},
			Spec: corev1.ServiceSpec{
				Type:  corev1.ServiceTypeLoadBalancer,
				Ports: []corev1.ServicePort{{Port: 80, NodePort: 30080}},
			},
		},
		{ObjectMeta: metav1.ObjectMeta{Name: "sola"},
			Spec: corev1.ServiceSpec{Ports: []corev1.ServicePort{{Port: 1}}}},
	}
	endpoints := []corev1.Endpoints{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "web"},
			Subsets: []corev1.EndpointSubset{{
				Addresses: []corev1.EndpointAddress{
					{IP: "10.0.0.1", TargetRef: &corev1.ObjectReference{Kind: "Pod", Name: "web-a"}},
				},
			}},
		},
	}
	pods := []corev1.Pod{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "web-a", Labels: map[string]string{"app": "web"}},
			Status:     corev1.PodStatus{Phase: corev1.PodRunning},
		},
	}
	doc := NetForNamespace(deployments, services, endpoints, pods)

	if len(doc.Deploys) != 1 || doc.Deploys[0].Name != "web" {
		t.Errorf("deploys mal: %+v", doc.Deploys)
	}
	if doc.Deploys[0].Ready != 1 || doc.Deploys[0].Want != 1 {
		t.Errorf("réplicas mal: %+v", doc.Deploys[0])
	}
	if len(doc.Deploys[0].Pods) != 1 || doc.Deploys[0].Pods[0] != "web-a" {
		t.Errorf("pods del deploy mal: %+v", doc.Deploys[0].Pods)
	}
	if got := NetDeploySvcs(doc, "web"); len(got) != 1 || got[0] != "web" {
		t.Errorf("svcs del deploy mal: %v", got)
	}
	if len(doc.Services) != 2 || doc.Services[1].Kind != "LB" {
		t.Errorf("services mal: %+v", doc.Services)
	}
	if !doc.Services[1].HasPods {
		t.Error("web debería tener pods")
	}
	if doc.Services[0].HasPods {
		t.Error("sola no debería tener pods")
	}
	got := NetSvcPods(doc, "web")
	if len(got) != 1 || got[0].IP != "10.0.0.1" || got[0].Status != "Running" {
		t.Errorf("pods del servicio mal: %+v", got)
	}
	if doc := DemoNetFor("desconocido"); len(doc.Services) != 0 {
		t.Error("demo desconocido debería estar vacío")
	}
	if doc := DemoNetFor("default"); len(doc.Deploys) != 3 || len(doc.Services) != 3 {
		t.Errorf("demo default mal: %+v", doc)
	}
}

func TestSplitLB(t *testing.T) {
	doc := DemoNetFor("default")
	lb, rest := SplitLB(doc)
	if len(lb) != 1 || lb[0].Name != "frontend" {
		t.Errorf("LB mal: %+v", lb)
	}
	if len(rest) != 2 || rest[0].Name != "api-gateway" || rest[1].Name != "cola" {
		t.Errorf("resto mal: %+v", rest)
	}
	if SvcIndex(doc, "cola") != 2 || SvcIndex(doc, "frontend") != 1 {
		t.Error("índices mal")
	}
	if SvcIndex(doc, "otro") != -1 {
		t.Error("inexistente debería dar -1")
	}
}
