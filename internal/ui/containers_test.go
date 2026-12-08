package ui

import (
	"strings"
	"testing"
)

// openContainersBlade abre el blade de contenedores del primer pod de default.
func openContainersBlade(t *testing.T) Model {
	t.Helper()
	m := panelWithUsage(t)
	m = update(m, keyMsg("enter")) // pods de default a la derecha
	m = update(m, keyMsg("enter")) // contenedores del primer pod
	if m.rightMode != rightContainers {
		t.Fatalf("enter debería abrir contenedores, modo=%v", m.rightMode)
	}
	return m
}

func TestContainersBlade(t *testing.T) {
	m := openContainersBlade(t)
	view := m.View()
	for _, want := range []string{"CONTAINERS", "api", "sidecar", "CPU", "%", "110m/1", "req 100m", "244Mi/1Gi"} {
		if !strings.Contains(view, want) {
			t.Errorf("el blade debería contener %q", want)
		}
	}
	m = update(m, keyMsg("esc"))
	if m.rightMode != rightPods {
		t.Fatal("esc debería volver a pods")
	}
	m = update(m, keyMsg("esc"))
	if m.rightMode != rightNodes {
		t.Fatal("esc debería volver a nodos")
	}
}

func TestContainersEnterExplorer(t *testing.T) {
	m := openContainersBlade(t)
	updated, cmd := m.Update(keyMsg("enter"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("enter debería abrir el explorador")
	}
	m = update(m, cmd().(podMsg))
	if m.podExp == nil {
		t.Fatal("debería abrirse el explorador del pod")
	}
}

func TestContainersLogsTarget(t *testing.T) {
	m := openContainersBlade(t)
	m = update(m, keyMsg("down")) // sidecar
	updated, cmd := m.Update(keyMsg("l"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("l debería abrir logs")
	}
	m = update(m, cmd().(podMsg))
	if m.log == nil {
		t.Fatal("deberían abrirse los logs")
	}
	if m.log.containers[m.log.contIdx] != "sidecar" {
		t.Errorf("los logs deberían abrir en sidecar, están en %q", m.log.containers[m.log.contIdx])
	}
}

func TestContainersMouse(t *testing.T) {
	m := panelWithUsage(t)
	m = update(m, keyMsg("enter"))
	g := m.panelGeometry()
	// Clic en el pod ya seleccionado → blade de contenedores.
	m = update(m, click(g.nodesX0+5, g.nodeY0))
	if m.rightMode != rightContainers {
		t.Fatal("clic debería abrir contenedores")
	}
	g = m.panelGeometry() // sin encabezado en este blade
	// Clic en el segundo contenedor → selecciona; otro clic → explorador.
	m = update(m, click(g.nodesX0+5, g.nodeY0+1))
	if m.contCursor != 1 {
		t.Fatalf("clic debería seleccionar contenedor 1, cursor=%d", m.contCursor)
	}
	updated, cmd := m.Update(click(g.nodesX0+5, g.nodeY0+1))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("segundo clic debería abrir el explorador")
	}
	m = update(m, cmd().(podMsg))
	if m.podExp == nil {
		t.Fatal("debería abrirse el explorador del pod")
	}
}
