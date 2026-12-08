package k8s

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestFormatCores(t *testing.T) {
	cases := map[int64]string{8000: "8", 4100: "4.1", 0: "0", 100: "0.1"}
	for in, want := range cases {
		if got := FormatCores(in); got != want {
			t.Errorf("FormatCores(%d) = %q, quiero %q", in, got, want)
		}
	}
}

func TestFormatBytes(t *testing.T) {
	gi := int64(1024 * 1024 * 1024)
	cases := map[int64]string{
		16 * gi:           "16Gi",
		16*gi + gi/2:      "16.5Gi",
		512 * 1024 * 1024: "512Mi",
	}
	for in, want := range cases {
		if got := FormatBytes(in); got != want {
			t.Errorf("FormatBytes(%d) = %q, quiero %q", in, got, want)
		}
	}
}

func TestBuildClusterData(t *testing.T) {
	node := corev1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name:   "n1",
			Labels: map[string]string{"node-role.kubernetes.io/worker": ""},
		},
		Status: corev1.NodeStatus{
			Capacity: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("8"),
				corev1.ResourceMemory: resource.MustParse("16Gi"),
				corev1.ResourcePods:   resource.MustParse("110"),
			},
			Allocatable: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("7800m"),
				corev1.ResourceMemory: resource.MustParse("15Gi"),
				corev1.ResourcePods:   resource.MustParse("110"),
			},
			Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}},
			NodeInfo:   corev1.NodeSystemInfo{KubeletVersion: "v1.31.0"},
		},
	}
	pod := corev1.Pod{
		Spec: corev1.PodSpec{NodeName: "n1"},
		Status: corev1.PodStatus{
			Phase:             corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{{RestartCount: 2}},
		},
	}
	d := BuildClusterData("v1.31.0", []corev1.Node{node}, []corev1.Pod{pod},
		map[string]metricUsage{"n1": {CPU: 1000, Mem: 512 * 1024 * 1024}}, true, 2)

	if !d.MetricsLive || d.PodsTotal != 1 || d.PodsRunning != 1 || d.Namespaces != 2 {
		t.Fatalf("agregados mal: %+v", d)
	}
	if len(d.Nodes) != 1 {
		t.Fatalf("esperaba 1 nodo, tengo %d", len(d.Nodes))
	}
	n := d.Nodes[0]
	if n.CPUCap != 8000 || n.CPUAlloc != 7800 || n.MemCap != 16*1024*1024*1024 {
		t.Errorf("capacidad mal: %+v", n)
	}
	if n.PodsUsed != 1 || n.Restarts != 2 {
		t.Errorf("pods/reinicios mal: %+v", n)
	}
	if n.CPUUsage != 1000 || n.MemUsage != 512*1024*1024 {
		t.Errorf("uso mal: %+v", n)
	}
	if !n.Ready || n.Roles != "worker" {
		t.Errorf("estado/roles mal: %+v", n)
	}

	// Sin métricas: uso desconocido.
	d2 := BuildClusterData("v1.31.0", []corev1.Node{node}, nil, nil, false, 1)
	if d2.MetricsLive || d2.Nodes[0].CPUUsage != -1 {
		t.Error("sin metrics-server el uso debería ser -1")
	}
}
