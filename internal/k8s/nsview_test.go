package k8s

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestMatchPods(t *testing.T) {
	replicas := int32(2)
	deploys := []appsv1.Deployment{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "api"},
			Spec: appsv1.DeploymentSpec{
				Replicas: &replicas,
				Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "api"}},
				Template: corev1.PodTemplateSpec{
					Spec: corev1.PodSpec{Containers: []corev1.Container{{Image: "img:1"}}},
				},
			},
			Status: appsv1.DeploymentStatus{ReadyReplicas: 1},
		},
	}
	pods := []corev1.Pod{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "api-xxx", Labels: map[string]string{"app": "api"}},
			Spec:       corev1.PodSpec{NodeName: "n1"},
			Status: corev1.PodStatus{
				Phase:             corev1.PodRunning,
				PodIP:             "10.0.0.1",
				ContainerStatuses: []corev1.ContainerStatus{{Ready: true, RestartCount: 2}},
			},
		},
		{ObjectMeta: metav1.ObjectMeta{Name: "otro", Labels: map[string]string{"app": "otro"}}},
		{ObjectMeta: metav1.ObjectMeta{Name: "suelto"}},
	}
	cards := MatchPods(deploys, pods)
	if len(cards) != 1 {
		t.Fatalf("esperaba 1 tarjeta, tengo %d", len(cards))
	}
	c := cards[0]
	if c.Desired != 2 || c.Ready != 1 {
		t.Errorf("réplicas mal: %+v", c)
	}
	if len(c.Pods) != 1 || c.Pods[0].Name != "api-xxx" {
		t.Errorf("pods mal: %+v", c.Pods)
	}
	if c.Pods[0].Restarts != 2 || c.Pods[0].Ready != "1/1" {
		t.Errorf("detalle del pod mal: %+v", c.Pods[0])
	}
	if loose := countLoose(deploys, pods); loose != 2 {
		t.Errorf("sueltos esperados 2, tengo %d", loose)
	}
	if issues := c.Issues(); issues != 0 {
		t.Errorf("incidencias esperadas 0, tengo %d", issues)
	}
}

func TestDemoNamespaceDeploys(t *testing.T) {
	deploys, loose := DemoNamespaceDeploys("default")
	if len(deploys) != 3 || loose != 1 {
		t.Errorf("default: %d deploys, %d sueltos", len(deploys), loose)
	}
	if deploys, _ := DemoNamespaceDeploys("desconocido"); len(deploys) != 0 {
		t.Errorf("ns desconocido debería estar vacío: %d", len(deploys))
	}
}
