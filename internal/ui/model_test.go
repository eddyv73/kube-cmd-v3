package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"

	"kube-cmd-v3/internal/k8s"
)

func keyMsg(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		return tea.KeyMsg{Type: tea.KeyShiftTab}
	case "left":
		return tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
}

func sizedModel(m Model) Model {
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	return updated.(Model)
}

func update(m Model, msg tea.Msg) Model {
	updated, _ := m.Update(msg)
	return updated.(Model)
}

// panelDemoModel devuelve un modelo demo con datos de panel cargados.
func panelDemoModel(t *testing.T) Model {
	t.Helper()
	m := sizedModel(New(nil, nil, true))
	m = update(m, namespacesMsg{names: k8s.DemoNamespaces()})
	m = update(m, panelMsg{pods: k8s.DemoRows(k8s.KindPods)})
	return m
}

func TestErrorViewWithoutCluster(t *testing.T) {
	m := sizedModel(New(nil, errors.New("sin clúster"), false))
	view := m.View()
	for _, want := range []string{"No connection", "retry", "demo mode"} {
		if !strings.Contains(view, want) {
			t.Errorf("la vista de error debería contener %q", want)
		}
	}
}

func TestDemoShowsPods(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t")) // vista de tablas
	rows := toRows(k8s.DemoRows(k8s.KindPods), k8s.KindPods)
	m = update(m, dataMsg{tab: tabPods, rows: rows})

	view := m.View()
	for _, want := range []string{"KUBE-CMD", "Pods", "Deployments", "api-gateway", "DEMO MODE"} {
		if !strings.Contains(view, want) {
			t.Errorf("la vista debería contener %q", want)
		}
	}
}

func TestTabSwitch(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("2"))
	if m.view != viewTable || m.tab != tabDeployments {
		t.Fatalf("esperaba tabla deployments, tengo vista %v pestaña %v", m.view, m.tab)
	}
	rows := toRows(k8s.DemoRows(k8s.KindDeployments), k8s.KindDeployments)
	m = update(m, dataMsg{tab: tabDeployments, rows: rows})
	if !strings.Contains(m.View(), "coredns") {
		t.Error("la vista de deployments debería mostrar coredns")
	}

	m2 := update(m, keyMsg("tab"))
	if m2.tab != tabServices {
		t.Error("tab debería avanzar a services")
	}
	m3 := update(m, keyMsg("shift+tab"))
	if m3.tab != tabPods {
		t.Error("shift+tab desde deployments debería volver a pods")
	}
}

func TestNamespaceCycle(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	m = update(m, namespacesMsg{names: k8s.DemoNamespaces()})

	m = update(m, keyMsg("n"))
	if m.namespace != "default" {
		t.Fatalf("esperaba namespace default, tengo %q", m.namespace)
	}
	after := update(m, keyMsg("N"))
	if after.namespace != "" {
		t.Error("N debería volver a todos los namespaces")
	}
}

func TestDetailOpenAndClose(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	rows := toRows(k8s.DemoRows(k8s.KindPods), k8s.KindPods)
	m = update(m, dataMsg{tab: tabPods, rows: rows})

	m = update(m, keyMsg("enter"))
	if m.detail == nil {
		title, lines := k8s.DemoDescribe(k8s.KindPods, "api-gateway-7d4f9c8b-2xk4m")
		m = update(m, detailMsg{title: title, lines: lines})
	}
	if m.detail == nil {
		t.Fatal("el detalle debería estar abierto")
	}
	if !strings.Contains(m.View(), "api-gateway") {
		t.Error("la vista de detalle debería mostrar el nombre del pod")
	}

	closed := update(m, keyMsg("esc"))
	if closed.detail != nil {
		t.Error("esc debería cerrar el detalle")
	}
}

func TestToRowsAddsStatusIcons(t *testing.T) {
	rows := toRows(k8s.DemoRows(k8s.KindPods), k8s.KindPods)
	if len(rows) == 0 {
		t.Fatal("sin filas demo")
	}
	var _ []table.Row = rows
	found := false
	for _, r := range rows {
		if strings.HasPrefix(r[3], "●") || strings.HasPrefix(r[3], "✖") || strings.HasPrefix(r[3], "◐") {
			found = true
			break
		}
	}
	if !found {
		t.Error("las filas de pods deberían llevar icono de estado")
	}
}

func TestAllDemoKindsHaveRows(t *testing.T) {
	for _, kind := range []string{k8s.KindPods, k8s.KindDeployments, k8s.KindServices, k8s.KindNamespaces, k8s.KindNodes} {
		if len(k8s.DemoRows(kind)) == 0 {
			t.Errorf("el kind %s no tiene filas demo", kind)
		}
	}
}

func TestComputeStats(t *testing.T) {
	stats := computeStats(k8s.DemoRows(k8s.KindPods))
	def, ok := stats["default"]
	if !ok {
		t.Fatal("falta el namespace default")
	}
	if def.total != 5 || def.running != 4 {
		t.Errorf("default: esperado 5 total / 4 running, tengo %d / %d", def.total, def.running)
	}
	if def.issues() != 1 {
		t.Errorf("default: esperada 1 incidencia, tengo %d", def.issues())
	}
	if def.restarts != 4 {
		t.Errorf("default: esperados 4 reinicios, tengo %d", def.restarts)
	}
	if stats["infra"].restarts != 14 {
		t.Errorf("infra: esperados 14 reinicios, tengo %d", stats["infra"].restarts)
	}
}

func TestSparkline(t *testing.T) {
	if got := sparkline(nil, 4); got != "▁▁▁▁" {
		t.Errorf("sparkline vacío: %q", got)
	}
	got := sparkline([]int{0, 5, 10}, 3)
	if len([]rune(got)) != 3 {
		t.Errorf("sparkline debería tener 3 runas, tengo %q", got)
	}
	if !strings.HasSuffix(got, "█") {
		t.Errorf("el máximo debería ser █, tengo %q", got)
	}
	if got := sparkline([]int{1, 2, 3, 4, 5}, 3); len([]rune(got)) != 3 {
		t.Errorf("sparkline debería recortar a 3, tengo %q", got)
	}
}

func TestPanelShowsLive(t *testing.T) {
	m := panelDemoModel(t)
	view := m.View()
	for _, want := range []string{"DASH", "LIVE", "pods: 9", "ok: 7", "default", "api-gateway", "all ok", "migracion"} {
		if !strings.Contains(view, want) {
			t.Errorf("el panel debería contener %q", want)
		}
	}
	if strings.Contains(view, "pods más") {
		t.Error("las tarjetas deberían ser compactas (sin línea +N)")
	}
}

func TestSidebarExpandCollapse(t *testing.T) {
	m := panelDemoModel(t)
	if !m.expanded["default"] {
		t.Fatal("default debería empezar expandido")
	}
	if m.expanded["kube-system"] {
		t.Fatal("kube-system debería empezar colapsado")
	}
	// El cursor empieza en la cabecera de default: izquierda colapsa.
	m = update(m, keyMsg("left"))
	if m.expanded["default"] {
		t.Error("izquierda debería colapsar default")
	}
	m = update(m, keyMsg("right"))
	if !m.expanded["default"] {
		t.Error("derecha debería expandir default de nuevo")
	}
	// Moverse al primer pod y abrir su detalle.
	m = update(m, keyMsg("down"))
	items := m.sideItems()
	if items[m.sideCursor].pod == "" {
		t.Fatalf("el cursor debería estar en un pod, está en %+v", items[m.sideCursor])
	}
	m = update(m, keyMsg("enter"))
	if m.detail == nil {
		title, lines := k8s.DemoDescribe(k8s.KindPods, items[m.sideCursor].pod)
		m = update(m, detailMsg{title: title, lines: lines})
	}
	if m.detail == nil {
		t.Fatal("enter en un pod debería abrir el detalle")
	}
}

func TestToggleView(t *testing.T) {
	m := panelDemoModel(t)
	if m.view != viewPanel {
		t.Fatal("la vista inicial debería ser el panel")
	}
	m = update(m, keyMsg("t"))
	if m.view != viewTable {
		t.Fatal("t debería cambiar a tablas")
	}
	m = update(m, keyMsg("t"))
	if m.view != viewPanel {
		t.Fatal("t debería volver al panel")
	}
}

func TestCardOpensNsDash(t *testing.T) {
	m := panelDemoModel(t)
	m = update(m, keyMsg("tab"))
	m = update(m, keyMsg("tab"))
	m = update(m, keyMsg("right"))
	// Enter solo selecciona: se queda en el DASH.
	m = update(m, keyMsg("enter"))
	if m.nsDash != nil {
		t.Fatal("enter en tarjeta no debería salir del DASH")
	}
	updated, cmd := m.Update(keyMsg("o"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("o en tarjeta debería cargar el namespace")
	}
	nm, ok := cmd().(nsDeploysMsg)
	if !ok {
		t.Fatalf("debería devolver nsDeploysMsg, devolvió %T", nm)
	}
	m = update(m, nm)
	if m.nsDash == nil || m.nsDash.ns != m.statsOrder[1] {
		t.Fatal("debería abrirse el dashboard del namespace")
	}
	// t salta a la tabla filtrada y cierra el dashboard.
	m = update(m, keyMsg("t"))
	if m.view != viewTable || m.namespace != m.statsOrder[1] {
		t.Errorf("t debería saltar a la tabla filtrada por %q", m.statsOrder[1])
	}
	if m.nsDash != nil {
		t.Error("t debería cerrar el dashboard")
	}
}

func TestPanelHistoryGrows(t *testing.T) {
	m := panelDemoModel(t)
	if len(m.history["default"]) != 1 {
		t.Fatalf("el historial debería tener 1 muestra, tiene %d", len(m.history["default"]))
	}
	m = update(m, panelMsg{pods: k8s.DemoRows(k8s.KindPods)})
	if len(m.history["default"]) != 2 {
		t.Errorf("el historial debería tener 2 muestras, tiene %d", len(m.history["default"]))
	}
}
