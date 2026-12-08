package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"kube-cmd-v3/internal/k8s"
)

func click(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
}

func wheel(x, y int, up bool) tea.MouseMsg {
	b := tea.MouseButtonWheelDown
	if up {
		b = tea.MouseButtonWheelUp
	}
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: b}
}

func rightClick(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonRight}
}

func ctrlClick(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, Ctrl: true}
}

func shiftClick(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, Shift: true}
}

func TestClickTab(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	// X dentro de la segunda pestaña (deployments).
	w0 := lipgloss.Width(tabLabel(0)) + 4
	m = update(m, click(2+w0+1+2, tabsScreenY))
	if m.tab != tabDeployments {
		t.Fatalf("clic debería abrir deployments, tengo pestaña %v", m.tab)
	}
}

func TestClickSidebarSelectAndOpen(t *testing.T) {
	m := panelWithNodes(t)
	g := m.panelGeometry()
	// Primera fila de pod (cursor 1): selecciona.
	m = update(m, click(5, g.sideItemsY0+1))
	if m.sideCursor != 1 || m.focus != focusSidebar {
		t.Fatalf("clic debería seleccionar fila 1, cursor=%d foco=%v", m.sideCursor, m.focus)
	}
	// Segundo clic: abre el explorador.
	updated, cmd := m.Update(click(5, g.sideItemsY0+1))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("segundo clic debería abrir el pod")
	}
	pm, ok := cmd().(podMsg)
	if !ok {
		t.Fatalf("debería devolver podMsg, devolvió %T", pm)
	}
	m = update(m, pm)
	if m.podExp == nil {
		t.Fatal("el explorador debería abrirse con el mouse")
	}
}

func TestClickNodeSelectAndDescribe(t *testing.T) {
	m := panelWithNodes(t)
	g := m.panelGeometry()
	m = update(m, click(g.nodesX0+5, g.nodeY0))
	if m.nodeCursor != 0 || m.focus != focusNodes {
		t.Fatalf("clic debería seleccionar nodo 0, cursor=%d foco=%v", m.nodeCursor, m.focus)
	}
	updated, cmd := m.Update(click(g.nodesX0+5, g.nodeY0))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("segundo clic debería abrir el describe")
	}
	dm, ok := cmd().(detailMsg)
	if !ok {
		t.Fatalf("debería devolver detailMsg, devolvió %T", dm)
	}
	m = update(m, dm)
	if m.detail == nil {
		t.Fatal("el describe debería abrirse con el mouse")
	}
}

func TestClickCardSelectAndOpen(t *testing.T) {
	m := panelWithNodes(t)
	g := m.panelGeometry()
	// Primer clic: solo selecciona, se queda en el DASH.
	m = update(m, click(5, g.cardsY0+1))
	if m.cardCursor != 0 || m.focus != focusCards {
		t.Fatalf("clic debería seleccionar tarjeta 0, cursor=%d foco=%v", m.cardCursor, m.focus)
	}
	if m.nsDash != nil || m.rightMode != rightNodes {
		t.Fatal("el primer clic no debería cambiar el panel derecho")
	}
	// Segundo clic: carga los pods a la derecha, sin salir del DASH.
	m = update(m, click(5, g.cardsY0+1))
	if m.nsDash != nil {
		t.Fatal("el segundo clic no debería salir del DASH")
	}
	if m.rightMode != rightPods || m.rightNS != m.statsOrder[0] {
		t.Fatalf("debería cargar pods de %q a la derecha, modo=%v ns=%q", m.statsOrder[0], m.rightMode, m.rightNS)
	}
}

func TestEnterNamespaceStaysOnDash(t *testing.T) {
	m := panelWithNodes(t)
	m = update(m, keyMsg("enter"))
	if m.nsDash != nil {
		t.Fatal("enter en cabecera no debería salir del DASH")
	}
	if m.rightMode != rightPods || m.rightNS != "default" {
		t.Fatalf("enter debería cargar pods de default a la derecha, modo=%v ns=%q", m.rightMode, m.rightNS)
	}
	if !strings.Contains(m.View(), "PODS · default") {
		t.Error("el panel derecho debería titularse PODS · default")
	}
	// Espacio hace lo mismo; esc vuelve a nodos.
	m = update(m, keyMsg("esc"))
	if m.rightMode != rightNodes {
		t.Fatal("esc debería volver el panel derecho a nodos")
	}
	m = update(m, keyMsg(" "))
	if m.rightMode != rightPods {
		t.Fatal("espacio debería cargar los pods a la derecha")
	}
	// Enter sobre un pod del panel derecho abre sus contenedores.
	m = update(m, keyMsg("down"))
	m = update(m, keyMsg("enter"))
	if m.rightMode != rightContainers {
		t.Fatalf("enter debería abrir contenedores, modo=%v", m.rightMode)
	}
	// Enter en el blade abre el explorador del pod.
	updated, cmd := m.Update(keyMsg("enter"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("enter en el blade debería abrir el explorador")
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

func TestWheelSidebarAndNodes(t *testing.T) {
	m := panelWithNodes(t)
	g := m.panelGeometry()
	m = update(m, wheel(5, g.sideItemsY0, false))
	if m.sideCursor != 3 {
		t.Fatalf("rueda debería bajar 3, cursor=%d", m.sideCursor)
	}
	m = update(m, wheel(g.nodesX0+5, g.nodeY0, false))
	if m.nodeCursor != 1 {
		t.Fatalf("rueda en nodos debería bajar 1, cursor=%d", m.nodeCursor)
	}
}

func TestWheelTable(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	rows := toRows(k8s.DemoRows(k8s.KindPods), k8s.KindPods)
	m = update(m, dataMsg{tab: tabPods, rows: rows})
	m = update(m, wheel(60, 10, false))
	if m.tables[tabPods].Cursor() != 3 {
		t.Fatalf("rueda debería mover la tabla a 3, está en %d", m.tables[tabPods].Cursor())
	}
}

func TestRightClickBack(t *testing.T) {
	m := openExplorer(t)
	m = update(m, rightClick(60, 20))
	if m.podExp != nil {
		t.Fatal("clic derecho debería cerrar el explorador")
	}
	m = panelWithNodes(t)
	m = update(m, keyMsg("t"))
	title, sections := k8s.DemoDescribeFull(k8s.KindDeployments, "x")
	m = update(m, detailMsg{title: title, sections: sections})
	m = update(m, rightClick(60, 20))
	if m.detail != nil {
		t.Fatal("clic derecho debería cerrar el detalle")
	}
}

func TestCtrlClickEqualsRightClick(t *testing.T) {
	// Sobre un pod del árbol: abre el menú (igual que clic derecho).
	m := panelWithNodes(t)
	items := m.sideItems()
	idx := -1
	for i, it := range items {
		if it.pod != "" {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Skip("sin pods en el árbol lateral demo")
	}
	g := m.panelGeometry()
	offset, _ := m.sideWindow(g.topH)
	y := g.sideItemsY0 + (idx - offset)
	updated, cmd := m.Update(ctrlClick(g.sideX0+1, y))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("ctrl+clic en pod debería abrir el menú")
	}
	m = update(m, cmd())
	if m.menu == nil || m.menu.pod != items[idx].pod {
		t.Fatal("ctrl+clic debería abrir el menú del pod bajo el cursor")
	}
	// Fuera del pod: vuelve atrás (cierra el menú abierto).
	m = update(m, ctrlClick(1, 1))
	if m.menu != nil {
		t.Fatal("ctrl+clic fuera debería cerrar el menú")
	}
	// En overlays: cierra como el clic derecho.
	m = openExplorer(t)
	m = update(m, ctrlClick(60, 20))
	if m.podExp != nil {
		t.Fatal("ctrl+clic debería cerrar el explorador")
	}
}

func TestMouseBackChain(t *testing.T) {
	// Pods → shift+clic en vacío → nodos con foco en namespaces.
	m := panelWithUsage(t)
	m = update(m, keyMsg("enter"))
	if m.rightMode != rightPods {
		t.Fatal("enter debería cargar pods")
	}
	m = update(m, shiftClick(1, 1))
	if m.rightMode != rightNodes || m.focus != focusSidebar {
		t.Fatalf("atrás debería volver a nodos+sidebar, modo=%v foco=%v", m.rightMode, m.focus)
	}
	// Contenedores → pods → nodos, con clic derecho en vacío.
	m = panelWithUsage(t)
	m = update(m, keyMsg("enter"))
	m = update(m, keyMsg("enter"))
	if m.rightMode != rightContainers {
		t.Fatal("segundo enter debería abrir contenedores")
	}
	m = update(m, rightClick(1, 1))
	if m.rightMode != rightPods {
		t.Fatalf("atrás debería volver a pods, modo=%v", m.rightMode)
	}
	m = update(m, rightClick(1, 1))
	if m.rightMode != rightNodes || m.focus != focusSidebar {
		t.Fatal("segundo atrás debería volver a nodos+sidebar")
	}
	// Con filtro: primero lo limpia (como esc).
	m = panelWithUsage(t)
	m = update(m, keyMsg("enter"))
	m = update(m, keyMsg("/"))
	m = typeText(t, m, "api")
	m = update(m, shiftClick(1, 1))
	if m.filter != "" {
		t.Fatal("atrás debería limpiar el filtro primero")
	}
	if m.rightMode != rightPods {
		t.Fatal("limpiar el filtro no debería cambiar de blade")
	}
}

func TestShiftClickBack(t *testing.T) {
	// Cierra overlays aunque haya un pod bajo el cursor (nunca abre menú).
	m := openNsDashDemo(t)
	g := m.panelGeometry()
	updated, cmd := m.Update(shiftClick(g.sideX0+1, g.sideItemsY0))
	m = updated.(Model)
	if cmd != nil {
		t.Fatal("shift+clic no debería abrir nada")
	}
	if m.menu != nil {
		t.Fatal("shift+clic no debería abrir el menú")
	}
	if m.nsDash != nil {
		t.Fatal("shift+clic debería cerrar el dashboard")
	}
	m = openExplorer(t)
	m = update(m, shiftClick(60, 20))
	if m.podExp != nil {
		t.Fatal("shift+clic debería cerrar el explorador")
	}
}

func TestClickIgnoredOutside(t *testing.T) {
	m := panelWithNodes(t)
	before := m.sideCursor
	m = update(m, click(5, 1)) // cabecera
	if m.sideCursor != before || m.focus != focusSidebar {
		t.Error("clic en la cabecera no debería hacer nada")
	}
}
