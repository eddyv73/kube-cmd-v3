package ui

import (
	"strings"
	"testing"

	"kube-cmd-v3/internal/k8s"
)

// typeText escribe runa por runa en el diálogo activo.
func typeImgText(m Model, s string) Model {
	for _, r := range s {
		m = update(m, keyMsg(string(r)))
	}
	return m
}

func TestDeployScaleNsDash(t *testing.T) {
	m := openNsDashDemo(t)
	if m.nsDash.deploys[0].Name != "api-gateway" || m.nsDash.deploys[0].Desired != 2 {
		t.Fatalf("demo inesperado: %+v", m.nsDash.deploys[0])
	}
	updated, cmd := m.Update(keyMsg("+"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("+ debería escalar")
	}
	m = update(m, cmd())
	if !strings.Contains(m.statusOK, "scaled to 3 replicas") {
		t.Fatalf("debería escalar a 3, statusOK=%q", m.statusOK)
	}
	if m.nsDash == nil {
		t.Fatal("debería seguir en el dashboard del namespace")
	}
	updated, cmd = m.Update(keyMsg("-"))
	m = updated.(Model)
	m = update(m, cmd())
	if !strings.Contains(m.statusOK, "scaled to 1 replica") {
		t.Fatalf("debería escalar a 1, statusOK=%q", m.statusOK)
	}
}

func TestDeployScaleClampZero(t *testing.T) {
	msg := scaleDeployCmd("default", "worker-cola", -99, true, nil)()
	res, ok := msg.(resultMsg)
	if !ok {
		t.Fatalf("debería devolver resultMsg, devolvió %T", msg)
	}
	if !strings.Contains(res.label, "0 replicas") {
		t.Fatalf("debería fijarse en 0, label=%q", res.label)
	}
}

func TestDeployRolloutConfirm(t *testing.T) {
	m := openNsDashDemo(t)
	m = update(m, keyMsg("R"))
	if m.confirm == nil || m.confirm.action != actRollout {
		t.Fatal("R debería pedir confirmación de rollout")
	}
	updated, cmd := m.Update(keyMsg("s"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("s debería ejecutar el rollout")
	}
	m = update(m, cmd())
	if !strings.Contains(m.statusOK, "rollout restart") {
		t.Fatalf("debería confirmar rollout, statusOK=%q", m.statusOK)
	}
}

func TestDeployImageFlow(t *testing.T) {
	m := openNsDashDemo(t)
	m = update(m, keyMsg("i"))
	if m.imgInput == nil {
		t.Fatal("i debería abrir el diálogo de imagen")
	}
	view := m.View()
	if !strings.Contains(view, "api-gateway") || !strings.Contains(view, "mi-app/api:v2.4.1") {
		t.Error("el diálogo debería mostrar el deploy y su imagen actual")
	}
	// Enter vacío: error dentro del diálogo, sin cerrar.
	m = update(m, keyMsg("enter"))
	if m.imgInput == nil || m.imgInput.err == "" {
		t.Fatal("enter vacío debería mostrar error sin cerrar")
	}
	if !strings.Contains(m.View(), "✖") {
		t.Error("el error debería verse en el diálogo")
	}
	m = typeImgText(m, "mi-app/api:v3")
	m = update(m, keyMsg("enter"))
	if m.confirm == nil || m.confirm.action != actSetImage {
		t.Fatal("enter válido debería pedir confirmación")
	}
	if m.confirm.container != "api" || m.confirm.image != "mi-app/api:v3" {
		t.Fatalf("confirmación mal: %+v", m.confirm)
	}
	updated, cmd := m.Update(keyMsg("s"))
	m = updated.(Model)
	m = update(m, cmd())
	if !strings.Contains(m.statusOK, "(demo) image of api") {
		t.Fatalf("debería confirmar imagen, statusOK=%q", m.statusOK)
	}
}

func TestDeployImageEscCancels(t *testing.T) {
	m := openNsDashDemo(t)
	m = update(m, keyMsg("i"))
	m = typeImgText(m, "xxx")
	m = update(m, keyMsg("esc"))
	if m.imgInput != nil {
		t.Fatal("esc debería cerrar el diálogo")
	}
	if m.confirm != nil {
		t.Fatal("esc no debería confirmar nada")
	}
}

func TestParseImgInput(t *testing.T) {
	c, img, err := parseImgInput("repo/app:v2", []string{"api"})
	if err != nil || c != "api" || img != "repo/app:v2" {
		t.Errorf("simple mal: %q %q %v", c, img, err)
	}
	if _, _, err := parseImgInput("repo/app:v2", []string{"a", "b"}); err == nil {
		t.Error("varios contenedores deberían exigir contenedor=imagen")
	}
	c, img, err = parseImgInput("b=repo/x:1", []string{"a", "b"})
	if err != nil || c != "b" || img != "repo/x:1" {
		t.Errorf("explícito mal: %q %q %v", c, img, err)
	}
	if _, _, err := parseImgInput("z=repo/x:1", []string{"a", "b"}); err == nil {
		t.Error("contenedor inexistente debería fallar")
	}
	if _, _, err := parseImgInput("  ", []string{"a"}); err == nil {
		t.Error("vacío debería fallar")
	}
	if _, _, err := parseImgInput("a=", []string{"a"}); err == nil {
		t.Error("sin imagen debería fallar")
	}
}

func TestDeployTableActions(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	m = update(m, keyMsg("2"))
	rows := toRows(k8s.DemoRows(k8s.KindDeployments), k8s.KindDeployments)
	m = update(m, dataMsg{tab: tabDeployments, rows: rows})
	if m.tab != tabDeployments {
		t.Fatal("debería estar en la pestaña deployments")
	}
	// Escalar.
	updated, cmd := m.Update(keyMsg("+"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("+ en tabla debería escalar")
	}
	m = update(m, cmd())
	if !strings.Contains(m.statusOK, "scaled to 3 replicas") {
		t.Fatalf("debería escalar, statusOK=%q", m.statusOK)
	}
	// Rollout pide confirmación.
	m = update(m, keyMsg("R"))
	if m.confirm == nil {
		t.Fatal("R en tabla debería pedir confirmación")
	}
	m = update(m, keyMsg("n"))
	// Imagen abre el diálogo tras resolver el spec.
	updated, cmd = m.Update(keyMsg("i"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("i en tabla debería resolver el spec")
	}
	spec, ok := cmd().(deploySpecMsg)
	if !ok {
		t.Fatalf("debería devolver deploySpecMsg, devolvió %T", spec)
	}
	m = update(m, spec)
	if m.imgInput == nil {
		t.Fatal("el diálogo de imagen debería abrirse")
	}
	// En pods, +/- no hacen nada.
	m = update(m, keyMsg("1"))
	rows = toRows(k8s.DemoRows(k8s.KindPods), k8s.KindPods)
	m = update(m, dataMsg{tab: tabPods, rows: rows})
	updated, cmd = m.Update(keyMsg("+"))
	m = updated.(Model)
	if cmd != nil {
		t.Fatal("+ en pods no debería escalar")
	}
}
