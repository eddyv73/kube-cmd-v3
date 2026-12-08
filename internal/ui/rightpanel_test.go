package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"kube-cmd-v3/internal/k8s"
)

var errTestProm = errors.New("prom caído")

func resizeModel(t *testing.T, m Model, w, h int) Model {
	t.Helper()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return updated.(Model)
}

func panelWithUsage(t *testing.T) Model {
	t.Helper()
	m := panelDemoModel(t)
	return update(m, panelMsg{
		pods:  k8s.DemoRows(k8s.KindPods),
		nodes: k8s.DemoClusterData().Nodes,
		live:  true,
		usage: k8s.DemoPanelUsage(),
	})
}

func TestRightPodsMetrics(t *testing.T) {
	m := panelWithUsage(t)
	m = resizeModel(t, m, 195, 50)
	m = update(m, keyMsg("enter")) // cabecera default → pods a la derecha
	view := m.View()
	for _, want := range []string{"CPU", "%", "api-gateway", "256Mi", "120m"} {
		if !strings.Contains(view, want) {
			t.Errorf("el panel derecho debería contener %q", want)
		}
	}
	key := "default/api-gateway-7d4f9c8b-2xk4m"
	if len(m.podHist[key]) != 1 {
		t.Fatalf("el historial debería tener 1 muestra, tiene %d", len(m.podHist[key]))
	}
	// Segundo refresco: el historial crece y el sparkline se anima.
	m = update(m, panelMsg{
		pods:  k8s.DemoRows(k8s.KindPods),
		nodes: k8s.DemoClusterData().Nodes,
		live:  true,
		usage: k8s.DemoPanelUsage(),
	})
	if len(m.podHist[key]) != 2 {
		t.Errorf("el historial debería tener 2 muestras, tiene %d", len(m.podHist[key]))
	}
}

func TestRightPodsNoWrap(t *testing.T) {
	// A ningún ancho las filas deben exceder la terminal (sin wraps).
	for _, w := range []int{100, 140, 195} {
		m := panelWithUsage(t)
		m = resizeModel(t, m, w, 40)
		m = update(m, keyMsg("enter"))
		for i, ln := range strings.Split(m.View(), "\n") {
			if lw := lipgloss.Width(ln); lw > w {
				t.Fatalf("ancho %d línea %d excede (%d): %q", w, i, lw, ln)
			}
		}
	}
}

func TestRightPodsNoMetrics(t *testing.T) {
	m := panelDemoModel(t)
	m = update(m, panelMsg{pods: k8s.DemoRows(k8s.KindPods)})
	m = update(m, keyMsg("enter"))
	if !strings.Contains(m.View(), "n/a") {
		t.Error("sin métricas debería mostrar n/a")
	}
}

func TestRightPodsMouseOneLine(t *testing.T) {
	m := panelWithUsage(t)
	m = update(m, keyMsg("enter"))
	g := m.panelGeometry()
	// Fila del segundo pod (una línea por pod) → selecciona índice 1.
	m = update(m, click(g.nodesX0+5, g.nodeY0+1))
	if m.rightCursor != 1 {
		t.Fatalf("clic debería seleccionar pod 1, cursor=%d", m.rightCursor)
	}
	// Segundo clic en la misma fila → abre contenedores.
	m = update(m, click(g.nodesX0+5, g.nodeY0+1))
	if m.rightMode != rightContainers {
		t.Fatalf("segundo clic debería abrir contenedores, modo=%v", m.rightMode)
	}
	g = m.panelGeometry() // sin encabezado en este blade
	// Tercer clic en el contenedor → abre el explorador del pod.
	updated, cmd := m.Update(click(g.nodesX0+5, g.nodeY0))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("tercer clic debería abrir el explorador")
	}
	pm, ok := cmd().(podMsg)
	if !ok {
		t.Fatalf("debería devolver podMsg, devolvió %T", pm)
	}
	m = update(m, pm)
	if m.podExp == nil {
		t.Fatal("debería abrirse el explorador del pod")
	}
}

func TestPromRatesFlow(t *testing.T) {
	m := panelWithUsage(t)
	m = update(m, promMsg{rates: k8s.DemoNetRates()})
	if len(m.promNet) == 0 {
		t.Fatal("promMsg debería guardar tasas")
	}
	m = update(m, keyMsg("enter"))
	view := m.View()
	if !strings.Contains(view, "NET") {
		t.Error("el blade debería mostrar la columna NET")
	}
	if !strings.Contains(view, "↓13K ↑4.2K") {
		t.Error("la fila api-gateway debería mostrar ↓13K ↑4.2K")
	}
	// Error: conserva tasas y marca PROM ✖.
	m = update(m, promMsg{err: errTestProm})
	if m.promErr == nil {
		t.Fatal("debería guardarse promErr")
	}
	if len(m.promNet) == 0 {
		t.Error("el error no debería borrar las tasas previas")
	}
	if !strings.Contains(m.View(), "PROM ✖") {
		t.Error("el título debería marcar PROM ✖")
	}
}
