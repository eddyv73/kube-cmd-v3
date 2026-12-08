package k8s

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubefake "k8s.io/client-go/kubernetes/fake"
)

func TestNodesSummary(t *testing.T) {
	node := &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "n1"},
		Status: corev1.NodeStatus{
			Capacity: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("4"),
				corev1.ResourceMemory: resource.MustParse("8Gi"),
				corev1.ResourcePods:   resource.MustParse("110"),
			},
			Allocatable: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("4"),
				corev1.ResourceMemory: resource.MustParse("8Gi"),
				corev1.ResourcePods:   resource.MustParse("110"),
			},
			Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}},
		},
	}
	c := &Client{set: kubefake.NewSimpleClientset(node)}
	rows := [][]string{
		{"p1", "default", "1/1", "Running", "2", "5m", "10.0.0.1", "n1"},
		{"p2", "default", "1/1", "Running", "0", "5m", "10.0.0.2", "n1"},
		{"p3", "default", "0/1", "Pending", "0", "1m", "", ""},
	}
	stats, live, err := c.NodesSummary(rows)
	if err != nil {
		t.Fatalf("NodesSummary: %v", err)
	}
	if live {
		t.Error("sin config no debería haber métricas en vivo")
	}
	if len(stats) != 1 {
		t.Fatalf("esperaba 1 nodo, tengo %d", len(stats))
	}
	n := stats[0]
	if n.CPUCap != 4000 || n.PodsCap != 110 {
		t.Errorf("capacidad mal: %+v", n)
	}
	if n.PodsUsed != 2 || n.Restarts != 2 {
		t.Errorf("conteos mal: %+v", n)
	}
	if !n.Ready {
		t.Error("el nodo debería estar Ready")
	}
}
