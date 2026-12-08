package k8s

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubefake "k8s.io/client-go/kubernetes/fake"
)

func ctxTodo() context.Context { return context.Background() }

func fakeControllerClient() *Client {
	yes := true
	deploy := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "default"}}
	rs := &appsv1.ReplicaSet{
		ObjectMeta: metav1.ObjectMeta{
			Name: "api-abc", Namespace: "default",
			OwnerReferences: []metav1.OwnerReference{{Kind: "Deployment", Name: "api", Controller: &yes}},
		},
	}
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "api-abc-123", Namespace: "default",
			OwnerReferences: []metav1.OwnerReference{{Kind: "ReplicaSet", Name: "api-abc", Controller: &yes}},
		},
	}
	orphan := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "suelto", Namespace: "default"}}
	dsPod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "ds-xyz", Namespace: "default",
			OwnerReferences: []metav1.OwnerReference{{Kind: "DaemonSet", Name: "ds", Controller: &yes}},
		},
	}
	return &Client{set: kubefake.NewSimpleClientset(deploy, rs, pod, orphan, dsPod)}
}

func TestPodOwnerChain(t *testing.T) {
	c := fakeControllerClient()
	kind, name, err := c.PodOwnerChain("default", "api-abc-123")
	if err != nil || kind != "Deployment" || name != "api" {
		t.Errorf("cadena mal: %q %q %v", kind, name, err)
	}
	kind, name, err = c.PodOwnerChain("default", "suelto")
	if err != nil || kind != "" || name != "" {
		t.Errorf("huérfano debería dar vacío: %q %q %v", kind, name, err)
	}
	kind, name, err = c.PodOwnerChain("default", "ds-xyz")
	if err != nil || kind != "DaemonSet" || name != "ds" {
		t.Errorf("daemonset mal: %q %q %v", kind, name, err)
	}
	if _, _, err := c.PodOwnerChain("default", "noexiste"); err == nil {
		t.Error("pod inexistente debería fallar")
	}
}

func TestRestartPod(t *testing.T) {
	c := fakeControllerClient()
	if err := c.RestartPod("default", "suelto"); err != nil {
		t.Fatalf("restart: %v", err)
	}
	if _, err := c.set.CoreV1().Pods("default").Get(ctxTodo(), "suelto", metav1.GetOptions{}); err == nil {
		t.Error("el pod debería haber desaparecido")
	}
}

func TestRolloutRestart(t *testing.T) {
	c := fakeControllerClient()
	if err := c.RolloutRestart("default", "api"); err != nil {
		t.Fatalf("rollout: %v", err)
	}
	d, err := c.set.AppsV1().Deployments("default").Get(ctxTodo(), "api", metav1.GetOptions{})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if d.Spec.Template.Annotations["kubectl.kubernetes.io/restartedAt"] == "" {
		t.Error("debería tener anotación restartedAt")
	}
}

func TestDeleteDeployment(t *testing.T) {
	c := fakeControllerClient()
	if err := c.DeleteDeployment("default", "api"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := c.set.AppsV1().Deployments("default").Get(ctxTodo(), "api", metav1.GetOptions{}); err == nil {
		t.Error("el deployment debería haber desaparecido")
	}
}

func fakeScaleClient() *Client {
	replicas := int32(2)
	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "default"},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{Containers: []corev1.Container{
					{Name: "api", Image: "mi-app/api:v1"},
					{Name: "sidecar", Image: "log:2.0"},
				}},
			},
		},
	}
	return &Client{set: kubefake.NewSimpleClientset(deploy)}
}

func TestScaleDeployment(t *testing.T) {
	c := fakeScaleClient()
	if err := c.ScaleDeployment("default", "api", 5); err != nil {
		t.Fatalf("scale: %v", err)
	}
	d, _ := c.set.AppsV1().Deployments("default").Get(ctxTodo(), "api", metav1.GetOptions{})
	if d.Spec.Replicas == nil || *d.Spec.Replicas != 5 {
		t.Errorf("debería tener 5 réplicas, tiene %v", d.Spec.Replicas)
	}
	if err := c.ScaleDeployment("default", "api", -3); err != nil {
		t.Fatalf("scale negativo: %v", err)
	}
	d, _ = c.set.AppsV1().Deployments("default").Get(ctxTodo(), "api", metav1.GetOptions{})
	if *d.Spec.Replicas != 0 {
		t.Errorf("réplicas negativas deberían fijarse en 0, tiene %d", *d.Spec.Replicas)
	}
	if err := c.ScaleDeployment("default", "noexiste", 1); err == nil {
		t.Error("escalar deploy inexistente debería fallar")
	}
}

func TestDeploySpec(t *testing.T) {
	c := fakeScaleClient()
	desired, names, images, err := c.DeploySpec("default", "api")
	if err != nil {
		t.Fatalf("spec: %v", err)
	}
	if desired != 2 {
		t.Errorf("deseadas deberían ser 2, son %d", desired)
	}
	if len(names) != 2 || names[0] != "api" || names[1] != "sidecar" {
		t.Errorf("contenedores mal: %v", names)
	}
	if len(images) != 2 || images[0] != "mi-app/api:v1" {
		t.Errorf("imágenes mal: %v", images)
	}
	if _, _, _, err := c.DeploySpec("default", "noexiste"); err == nil {
		t.Error("spec inexistente debería fallar")
	}
}

func TestSetImage(t *testing.T) {
	c := fakeScaleClient()
	if err := c.SetImage("default", "api", "api", "mi-app/api:v2"); err != nil {
		t.Fatalf("set image: %v", err)
	}
	d, _ := c.set.AppsV1().Deployments("default").Get(ctxTodo(), "api", metav1.GetOptions{})
	got := ""
	for _, ctr := range d.Spec.Template.Spec.Containers {
		if ctr.Name == "api" {
			got = ctr.Image
		}
		if ctr.Name == "sidecar" && ctr.Image != "log:2.0" {
			t.Errorf("el sidecar no debería cambiar, tiene %q", ctr.Image)
		}
	}
	if got != "mi-app/api:v2" {
		t.Errorf("imagen debería ser v2, es %q", got)
	}
	if err := c.SetImage("default", "api", "otro", "x:1"); err == nil {
		t.Error("contenedor inexistente debería fallar")
	}
}
