package ui

import (
	"strings"
	"testing"
)

// openFlowDemo abre el flujo demo desde el namespace default.
func openFlowDemo(t *testing.T) Model {
	t.Helper()
	m := openNsDashDemo(t)
	updated, cmd := m.Update(keyMsg("f"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("f debería trazar el flujo")
	}
	fm, ok := cmd().(flowMsg)
	if !ok {
		t.Fatalf("debería devolver flowMsg, devolvió %T", fm)
	}
	return update(m, fm)
}

func TestFlowShowsTopology(t *testing.T) {
	m := openFlowDemo(t)
	view := m.View()
	for _, want := range []string{"FLOW", "SERVICES", "DEPLOYS", "PODS", "frontend", "api-gateway", "▓", "ClusterIP"} {
		if !strings.Contains(view, want) {
			t.Errorf("el flujo debería contener %q", want)
		}
	}
}

func TestFlowAnimates(t *testing.T) {
	m := openFlowDemo(t)
	m.flow.tick = 0
	a := m.flow.animateArrow(8)
	m.flow.tick = 2
	b := m.flow.animateArrow(8)
	if a == b {
		t.Error("la flecha debería animarse entre ticks")
	}
	if !strings.HasPrefix(a, "●") {
		t.Errorf("tick 0 debería empezar con ●, tengo %q", a)
	}
	if !strings.HasPrefix(b, "─▸●") {
		t.Errorf("tick 2 debería mostrar el despliegue, tengo %q", b)
	}
}

func TestFlowSelectAndOpen(t *testing.T) {
	m := openFlowDemo(t)
	if m.flow.cursor != 0 {
		t.Fatalf("cursor inicial 0, tengo %d", m.flow.cursor)
	}
	m = update(m, keyMsg("enter"))
	if m.deployView == nil || m.deployView.deploy != "frontend" {
		t.Fatal("enter debería abrir el deploy frontend")
	}
}

func TestFlowEscAndMouse(t *testing.T) {
	m := openFlowDemo(t)
	// Clic fuera del rango no debería hacer nada.
	m = update(m, click(5, 1))
	// Rueda no debería mover el cursor de services.
	cur := m.flow.cursor
	m = update(m, wheel(5, 10, false))
	if m.flow.cursor != cur {
		t.Errorf("la rueda no debería cambiar el service, cursor=%d", m.flow.cursor)
	}
	// Clic derecho vuelve al namespace.
	m = update(m, rightClick(60, 20))
	if m.flow != nil || m.nsDash == nil {
		t.Fatal("clic derecho debería volver al namespace")
	}
	// Esc también.
	m = openFlowDemo(t)
	m = update(m, keyMsg("esc"))
	if m.flow != nil || m.nsDash == nil {
		t.Fatal("esc debería volver al namespace")
	}
}
