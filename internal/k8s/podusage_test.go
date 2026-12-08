package k8s

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestPodUseFor(t *testing.T) {
	mkpod := func(res corev1.ResourceRequirements) *corev1.Pod {
		return &corev1.Pod{Spec: corev1.PodSpec{Containers: []corev1.Container{{Resources: res}}}}
	}
	lim := corev1.ResourceRequirements{Limits: corev1.ResourceList{
		corev1.ResourceCPU:    resource.MustParse("200m"),
		corev1.ResourceMemory: resource.MustParse("256Mi"),
	}}
	u := podUseFor(mkpod(lim), podSample{100, 128 * 1024 * 1024}, nil)
	if u.CPUPct != 0.5 || u.MemPct != 0.5 || u.Basis != "lim" {
		t.Errorf("vs limits mal: %+v", u)
	}
	if u.LimCPU != 200 || u.LimMem != 256*1024*1024 || u.ReqCPU != 0 {
		t.Errorf("req/lim mal: %+v", u)
	}
	req := corev1.ResourceRequirements{Requests: corev1.ResourceList{
		corev1.ResourceCPU: resource.MustParse("100m"),
	}}
	u = podUseFor(mkpod(req), podSample{50, 0}, nil)
	if u.CPUPct != 0.5 || u.MemPct != -1 || u.Basis != "req" {
		t.Errorf("vs requests mal: %+v", u)
	}
	u = podUseFor(mkpod(corev1.ResourceRequirements{}), podSample{10, 10}, nil)
	if u.CPUPct != -1 || u.MemPct != -1 || u.Basis != "" {
		t.Errorf("sin base debería ser -1: %+v", u)
	}
	// Por contenedor.
	pod := &corev1.Pod{Spec: corev1.PodSpec{Containers: []corev1.Container{
		{Name: "api", Resources: lim},
		{Name: "sidecar"},
	}}}
	u = podUseFor(pod, podSample{100, 0}, map[string]podSample{"api": {100, 0}})
	if len(u.Containers) != 2 {
		t.Fatalf("esperaba 2 contenedores, tengo %d", len(u.Containers))
	}
	if u.Containers[0].CPUPct != 0.5 {
		t.Errorf("contenedor api mal: %+v", u.Containers[0])
	}
	if u.Containers[1].CPUPct != -1 {
		t.Errorf("contenedor sin muestra debería ser -1: %+v", u.Containers[1])
	}
}

func TestBuildPodUse(t *testing.T) {
	pods := []corev1.Pod{
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "api-xxx", Namespace: "default",
				Labels: map[string]string{"app": "api"},
			},
			Spec: corev1.PodSpec{Containers: []corev1.Container{{
				Ports: []corev1.ContainerPort{{ContainerPort: 8080}, {ContainerPort: 9090}},
			}}},
		},
		{ObjectMeta: metav1.ObjectMeta{Name: "suelto", Namespace: "default"}},
	}
	samples := map[string]podSample{"default/api-xxx": {cpu: 50, mem: 64 * 1024 * 1024}}
	services := []corev1.Service{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "default"},
			Spec:       corev1.ServiceSpec{Selector: map[string]string{"app": "api"}},
		},
		{
			ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "otro"},
			Spec:       corev1.ServiceSpec{Selector: map[string]string{"app": "api"}},
		},
		{
			ObjectMeta: metav1.ObjectMeta{Name: "vacio", Namespace: "default"},
		},
	}
	out := buildPodUse(pods, samples, nil, services)
	u := out["default/api-xxx"]
	if len(u.Ports) != 2 || u.Ports[0] != "8080" {
		t.Errorf("puertos mal: %v", u.Ports)
	}
	if len(u.Services) != 1 || u.Services[0] != "api" {
		t.Errorf("services mal (otro ns y selector vacío no cuentan): %v", u.Services)
	}
	if out["default/suelto"].CPUPct != -1 {
		t.Error("sin muestra el % debería ser -1")
	}
}
