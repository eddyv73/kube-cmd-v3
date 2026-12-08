package ui

import (
	"strings"
	"testing"
)

// openNsDashDemo abre el dashboard demo del namespace default.
func openNsDashDemo(t *testing.T) Model {
	t.Helper()
	m := panelWithNodes(t)
	updated, cmd := m.Update(keyMsg("o")) // cabecera default: abrir explícito
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("o en cabecera debería cargar el namespace")
	}
	nm, ok := cmd().(nsDeploysMsg)
	if !ok {
		t.Fatalf("debería devolver nsDeploysMsg, devolvió %T", nm)
	}
	return update(m, nm)
}

func TestNsDashShowsDeploys(t *testing.T) {
	m := openNsDashDemo(t)
	if m.nsDash == nil || m.nsDash.ns != "default" {
		t.Fatal("debería abrirse el dashboard de default")
	}
	view := m.View()
	for _, want := range []string{"NAMESPACE", "default", "api-gateway", "worker-cola", "all ok", "loose pods"} {
		if !strings.Contains(view, want) {
			t.Errorf("el dashboard debería contener %q", want)
		}
	}
}

func TestNsDashOpenDeploy(t *testing.T) {
	m := openNsDashDemo(t)
	m = update(m, keyMsg("enter"))
	if m.deployView == nil || m.deployView.deploy != "api-gateway" {
		t.Fatal("enter debería abrir el deployment api-gateway")
	}
	if len(m.deployView.pods) != 2 {
		t.Fatalf("api-gateway debería tener 2 pods, tiene %d", len(m.deployView.pods))
	}
	view := m.View()
	for _, want := range []string{"DEPLOY", "api-gateway-7d4f9c8b-2xk4m", "10.244.1.12"} {
		if !strings.Contains(view, want) {
			t.Errorf("la vista deploy debería contener %q", want)
		}
	}
}

func TestDeployBeautyD(t *testing.T) {
	m := openNsDashDemo(t)
	m = update(m, keyMsg("enter"))
	updated, cmd := m.Update(keyMsg("D"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("D debería buscar el pod")
	}
	pm, ok := cmd().(podMsg)
	if !ok || !pm.beauty {
		t.Fatalf("debería devolver podMsg beauty, devolvió %T", pm)
	}
	m = update(m, pm)
	if m.beauty == nil {
		t.Fatal("D debería abrir el describe elegante")
	}
	view := m.View()
	for _, want := range []string{"api-gateway", "Running", "CONTAINERS", "ENVIRONMENT", "VOLUMES", "EVENTS"} {
		if !strings.Contains(view, want) {
			t.Errorf("el describe elegante debería contener %q", want)
		}
	}
}

func TestEscUnwindsDrillDown(t *testing.T) {
	m := openNsDashDemo(t)
	m = update(m, keyMsg("enter"))
	updated, cmd := m.Update(keyMsg("D"))
	m = updated.(Model)
	m = update(m, cmd().(podMsg))

	m = update(m, keyMsg("esc"))
	if m.beauty != nil || m.deployView == nil {
		t.Fatal("esc debería volver a la lista del deploy")
	}
	m = update(m, keyMsg("esc"))
	if m.deployView != nil || m.nsDash == nil {
		t.Fatal("esc debería volver al dashboard del namespace")
	}
	m = update(m, keyMsg("esc"))
	if m.nsDash != nil {
		t.Fatal("esc debería volver al DASH principal")
	}
}

func TestNsDashMouse(t *testing.T) {
	m := openNsDashDemo(t)
	g := m.nsGeometry()
	// Clic selecciona, segundo clic abre el deploy.
	m = update(m, click(5, g.cardsY0+1))
	if m.nsDash.cursor != 0 {
		t.Fatalf("clic debería seleccionar tarjeta 0, cursor=%d", m.nsDash.cursor)
	}
	m = update(m, click(5, g.cardsY0+1))
	if m.deployView == nil {
		t.Fatal("segundo clic debería abrir el deployment")
	}
	// Clic en fila de pod: selecciona y abre explorador.
	m = update(m, click(5, 7))
	if m.deployView.cursor != 1 {
		t.Fatalf("clic debería seleccionar pod 1, cursor=%d", m.deployView.cursor)
	}
	updated, cmd := m.Update(click(5, 7))
	m = updated.(Model)
	pm, ok := cmd().(podMsg)
	if !ok {
		t.Fatalf("debería devolver podMsg, devolvió %T", pm)
	}
	m = update(m, pm)
	if m.podExp == nil {
		t.Fatal("segundo clic debería abrir el explorador del pod")
	}
}

func TestDeployLogsL(t *testing.T) {
	m := openNsDashDemo(t)
	m = update(m, keyMsg("enter"))
	updated, cmd := m.Update(keyMsg("l"))
	m = updated.(Model)
	pm, ok := cmd().(podMsg)
	if !ok || !pm.openLogs {
		t.Fatalf("l debería abrir logs, devolvió %T", pm)
	}
	m = update(m, pm)
	if m.log == nil || m.log.deploy != "api-gateway" {
		t.Fatal("deberían abrirse los logs con contexto del deploy")
	}
	if len(m.log.pods) != 2 {
		t.Errorf("debería poder ciclar 2 pods, hay %d", len(m.log.pods))
	}
}
