package ui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"kube-cmd-v3/internal/k8s"
)

// tabLabel devuelve la etiqueta de una pestaña (compartida por render y mouse).
func tabLabel(i int) string {
	t := tabList[i]
	return string(rune('1'+i)) + " " + t.icon + " " + t.title
}

// Fila de pestañas en coordenadas de pantalla (padding + header + blank).
const tabsScreenY = 3

// handleMouse procesa eventos del mouse: rueda, clics y botón derecho.
func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if !m.ready || !m.connected() {
		return m, nil
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
		return m.mouseWheel(msg)
	case tea.MouseButtonRight:
		if msg.Action != tea.MouseActionPress {
			return m, nil
		}
		return m.mouseRight(msg.X, msg.Y)
	case tea.MouseButtonLeft:
		if msg.Action != tea.MouseActionPress {
			return m, nil
		}
		// Shift+clic vuelve atrás siempre; ctrl+clic equivale a clic derecho.
		if msg.Shift {
			return m.mouseBack()
		}
		if msg.Ctrl {
			return m.mouseRight(msg.X, msg.Y)
		}
		return m.mouseClick(msg.X, msg.Y)
	}
	return m, nil
}

// mouseRight abre el menú contextual sobre un pod/deployment,
// o vuelve atrás si no hay nada bajo el cursor.
func (m Model) mouseRight(x, y int) (tea.Model, tea.Cmd) {
	if m.menu != nil || m.confirm != nil {
		return m.mouseBack()
	}
	if ns, pod, ok := m.menuPodAt(x, y); ok {
		return m, m.openPodMenu(ns, pod)
	}
	if ns, dep, ok := m.menuDeployAt(x, y); ok {
		return m, m.openDeployMenu(ns, dep)
	}
	return m.mouseBack()
}

// mouseBack cierra overlays o retrocede un nivel del DASH (como esc).
func (m Model) mouseBack() (tea.Model, tea.Cmd) {
	switch {
	case m.confirm != nil:
		m.confirm = nil
		return m, nil
	case m.menu != nil:
		m.menu = nil
		return m, nil
	case m.detail != nil:
		m.detail = nil
		return m, nil
	case m.log != nil:
		m.closeLogView()
		return m, nil
	case m.beauty != nil:
		m.beauty = nil
		return m, nil
	case m.flow != nil:
		m.flow = nil
		return m, nil
	case m.net != nil:
		m.net = nil
		return m, nil
	case m.podExp != nil:
		m.podExp = nil
		return m, nil
	case m.deployView != nil:
		m.deployView = nil
		return m, nil
	case m.nsDash != nil:
		m.nsDash = nil
		return m, nil
	case m.view == viewPanel:
		return m.goBack()
	}
	return m, nil
}

// mouseWheel desplaza la zona bajo el cursor.
func (m Model) mouseWheel(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	up := msg.Button == tea.MouseButtonWheelUp
	const step = 3

	if m.menu != nil {
		if up {
			m.menu.cursor--
		} else {
			m.menu.cursor++
		}
		m.menu.clamp()
		return m, nil
	}

	if m.detail != nil {
		if up {
			m.detail.vp.LineUp(step)
		} else {
			m.detail.vp.LineDown(step)
		}
		return m, nil
	}
	if m.log != nil {
		if up {
			m.log.follow = false
			m.log.vp.LineUp(step)
		} else {
			m.log.vp.LineDown(step)
		}
		return m, nil
	}
	if m.beauty != nil {
		if up {
			m.beauty.vp.LineUp(step)
		} else {
			m.beauty.vp.LineDown(step)
		}
		return m, nil
	}
	if m.podExp != nil {
		if up {
			m.podExp.cursor -= step
		} else {
			m.podExp.cursor += step
		}
		if m.podExp.cursor < 0 {
			m.podExp.cursor = 0
		}
		if m.podExp.cursor >= len(m.podExp.items) {
			m.podExp.cursor = len(m.podExp.items) - 1
		}
		return m, nil
	}
	if m.deployView != nil {
		if up {
			m.deployView.cursor -= step
		} else {
			m.deployView.cursor += step
		}
		if m.deployView.cursor < 0 {
			m.deployView.cursor = 0
		}
		if m.deployView.cursor >= len(m.deployView.pods) {
			m.deployView.cursor = len(m.deployView.pods) - 1
		}
		return m, nil
	}
	if m.nsDash != nil {
		g := m.nsGeometry()
		if up {
			m.nsDash.cursor -= g.perRow
		} else {
			m.nsDash.cursor += g.perRow
		}
		if m.nsDash.cursor < 0 {
			m.nsDash.cursor = 0
		}
		if m.nsDash.cursor >= len(m.nsDash.deploys) {
			m.nsDash.cursor = len(m.nsDash.deploys) - 1
		}
		return m, nil
	}
	if m.view == viewTable {
		t := m.tables[m.tab]
		if up {
			t.MoveUp(step)
		} else {
			t.MoveDown(step)
		}
		m.tables[m.tab] = t
		return m, nil
	}
	g := m.panelGeometry()
	if msg.Y < g.topY0 || msg.Y >= g.topY0+g.topH {
		return m, nil
	}
	if msg.X >= g.sideX0 && msg.X < g.sideX0+sideTotalWidth {
		if up {
			m.sideCursor -= step
		} else {
			m.sideCursor += step
		}
		m.clampCursors()
		return m, nil
	}
	if msg.X >= g.nodesX0 {
		if m.rightMode == rightContainers {
			if up {
				m.contCursor -= step
			} else {
				m.contCursor += step
			}
			m.clampContCursor()
			return m, nil
		}
		if m.rightMode == rightPods {
			if up {
				m.rightCursor -= step
			} else {
				m.rightCursor += step
			}
			m.clampRightCursor()
			return m, nil
		}
		if m.rightMode == rightTop {
			if up {
				m.topCursor -= step
			} else {
				m.topCursor += step
			}
			m.clampTopCursor()
			return m, nil
		}
		if up {
			m.nodeCursor--
		} else {
			m.nodeCursor++
		}
		m.clampCursors()
	}
	return m, nil
}

// mouseClick resuelve un clic izquierdo.
func (m Model) mouseClick(x, y int) (tea.Model, tea.Cmd) {
	if m.menu != nil {
		return m.clickMenu(x, y)
	}
	if m.confirm != nil {
		return m, nil
	}
	if m.detail != nil || m.log != nil || m.beauty != nil || m.podExp != nil {
		return m, nil
	}
	if m.flow != nil {
		return m.clickFlow(x, y)
	}
	if m.net != nil {
		return m.clickNet(x, y)
	}
	if m.deployView != nil {
		return m.clickDeployRow(x, y)
	}
	if m.nsDash != nil {
		return m.clickNsCard(x, y)
	}
	if m.view == viewTable {
		return m.clickTable(x, y)
	}
	return m.clickPanel(x, y)
}

func (m Model) clickFlow(x, y int) (tea.Model, tea.Cmd) {
	g := flowGeometry(m.width - 6)
	if y < g.cardsY0 {
		return m, nil
	}
	rel := y - g.cardsY0
	idx := rel / g.rowH
	if idx < 0 || idx >= len(m.flow.doc.Links) {
		return m, nil
	}
	if x >= 2 && x < 2+g.leftW && idx == m.flow.cursor {
		// Confirmar: saltar al deploy.
		fv := m.flow
		if m.nsDash != nil && fv.cursor >= 0 && fv.cursor < len(fv.doc.Links) {
			lk := fv.doc.Links[fv.cursor]
			if lk.Deploy != "" {
				for i, d := range m.nsDash.deploys {
					if d.Name == lk.Deploy {
						m.flow = nil
						m.nsDash.cursor = i
						return m.openDeployView(i)
					}
				}
			}
		}
		return m, nil
	}
	m.flow.cursor = idx
	return m, nil
}

func (m Model) clickNet(x, y int) (tea.Model, tea.Cmd) {
	g := m.netGeometry()
	if y < g.cardsY0 {
		return m, nil
	}
	lb, rest := k8s.SplitLB(m.net.doc)
	if x >= g.lbX0 && x < g.lbX0+g.lbW {
		idx := g.lbOffset + (y-g.cardsY0)/netRowH
		if idx < 0 || idx >= len(lb) {
			return m, nil
		}
		return m.selectNetSvc(k8s.SvcIndex(m.net.doc, lb[idx].Name))
	}
	if x < g.midX0 || x >= g.midX0+g.midW {
		return m, nil
	}
	idx := g.midOffset + (y-g.cardsY0)/netRowH
	if idx < 0 || idx >= len(rest) {
		return m, nil
	}
	return m.selectNetSvc(k8s.SvcIndex(m.net.doc, rest[idx].Name))
}

// selectNetSvc selecciona un servicio (segundo clic abre el describe).
func (m Model) selectNetSvc(idx int) (tea.Model, tea.Cmd) {
	if idx < 0 || idx >= len(m.net.doc.Services) {
		return m, nil
	}
	if idx == m.net.cursor {
		return m.openNetSvcDescribe(idx)
	}
	m.net.cursor = idx
	return m, nil
}

func (m Model) clickDeployRow(x, y int) (tea.Model, tea.Cmd) {
	offset, visible := m.deployWindow()
	rel := y - 6
	if rel < 0 || rel >= visible {
		return m, nil
	}
	idx := offset + rel
	if idx < 0 || idx >= len(m.deployView.pods) {
		return m, nil
	}
	if idx == m.deployView.cursor {
		return m.openPodExplorer(m.deployView.ns, m.deployView.pods[idx].Name)
	}
	m.deployView.cursor = idx
	return m, nil
}

func (m Model) clickNsCard(x, y int) (tea.Model, tea.Cmd) {
	g := m.nsGeometry()
	if y < g.cardsY0 || y >= g.cardsY0+g.rows*cardHeight || x < 2 {
		return m, nil
	}
	cx := x - 2
	if cx%g.cardStep >= g.cardOuter {
		return m, nil // margen entre tarjetas
	}
	idx := ((y-g.cardsY0)/cardHeight+g.rowOffset)*g.perRow + cx/g.cardStep
	if idx < 0 || idx >= len(m.nsDash.deploys) {
		return m, nil
	}
	if idx == m.nsDash.cursor {
		return m.openDeployView(idx)
	}
	m.nsDash.cursor = idx
	return m, nil
}

func (m Model) clickTable(x, y int) (tea.Model, tea.Cmd) {
	if y != tabsScreenY {
		return m, nil
	}
	cx := 2
	for i := range tabList {
		w := lipgloss.Width(tabLabel(i)) + 4
		if x >= cx && x < cx+w {
			m.view = viewTable
			return m.switchTab(tabID(i))
		}
		cx += w + 1
	}
	return m, nil
}

func (m Model) clickPanel(x, y int) (tea.Model, tea.Cmd) {
	g := m.panelGeometry()
	// Tarjetas (abajo, todo el ancho).
	if y >= g.cardsY0 && y < g.cardsY0+g.cardRows*nsCardHeight {
		if x < 2 {
			return m, nil
		}
		cx := x - 2
		if cx%g.cardStep >= g.cardOuter {
			return m, nil // margen entre tarjetas
		}
		idx := ((y - g.cardsY0) / nsCardHeight) * g.perRow
		idx += cx / g.cardStep
		shown := g.cardRows * g.perRow
		if idx < 0 || idx >= shown || idx >= len(m.statsOrder) {
			return m, nil
		}
		if idx == m.cardCursor && m.focus == focusCards {
			// Segundo clic: cargar sus pods a la derecha (el primero selecciona).
			return m.loadRightPods(m.statsOrder[idx])
		}
		m.cardCursor = idx
		m.focus = focusCards
		return m, nil
	}
	if y < g.topY0 || y >= g.topY0+g.topH {
		return m, nil
	}
	// Árbol lateral.
	if x >= g.sideX0 && x < g.sideX0+sideTotalWidth {
		if y < g.sideItemsY0 {
			return m, nil
		}
		offset, visible := m.sideWindow(g.topH)
		rel := y - g.sideItemsY0
		if rel >= visible {
			return m, nil
		}
		idx := offset + rel
		if idx < 0 || idx >= len(m.sideItems()) {
			return m, nil
		}
		if idx == m.sideCursor && m.focus == focusSidebar {
			// Segundo clic: cabecera carga pods a la derecha; pod abre explorador.
			if m.sideItems()[idx].pod == "" {
				return m.loadRightPods(m.sideItems()[idx].ns)
			}
			return m.activateSideItem(idx)
		}
		m.sideCursor = idx
		m.focus = focusSidebar
		return m, nil
	}
	// Panel derecho: pods cargados o nodos.
	if x >= g.nodesX0 {
		if y < g.nodeY0 {
			return m, nil
		}
		if m.rightMode == rightContainers {
			offset, visible := m.rightWindow(g.topH)
			rel := y - g.nodeY0
			if rel >= visible {
				return m, nil
			}
			idx := offset + rel
			ctrs := m.rightContainers()
			if idx < 0 || idx >= len(ctrs) {
				return m, nil
			}
			if idx == m.contCursor && m.focus == focusNodes {
				return m.openPodExplorer(m.rightNS, m.rightPod)
			}
			m.contCursor = idx
			m.focus = focusNodes
			return m, nil
		}
		if m.rightMode == rightTop {
			offset, visible := m.rightWindow(g.topH)
			rel := y - g.nodeY0
			if rel >= visible {
				return m, nil
			}
			idx := offset + rel
			entries := m.topPods()
			if idx < 0 || idx >= len(entries) {
				return m, nil
			}
			if idx == m.topCursor && m.focus == focusNodes {
				return m.openPodExplorer(entries[idx].ns, entries[idx].pod.name)
			}
			m.topCursor = idx
			m.focus = focusNodes
			return m, nil
		}
		if m.rightMode == rightPods {
			offset, visible := m.rightWindow(g.topH)
			rel := y - g.nodeY0
			if rel >= visible {
				return m, nil
			}
			idx := offset + rel
			pods := m.rightPods()
			if idx < 0 || idx >= len(pods) {
				return m, nil
			}
			if idx == m.rightCursor && m.focus == focusNodes {
				return m.loadRightContainers(m.rightNS, pods[idx].name)
			}
			m.rightCursor = idx
			m.focus = focusNodes
			return m, nil
		}
		offset, visible := m.nodeWindow(g.topH)
		rel := y - g.nodeY0
		if rel >= visible*2 {
			return m, nil
		}
		idx := offset + rel/2
		if idx < 0 || idx >= len(m.panelNodes) {
			return m, nil
		}
		if idx == m.nodeCursor && m.focus == focusNodes {
			return m.openNodeDescribe(idx)
		}
		m.nodeCursor = idx
		m.focus = focusNodes
	}
	return m, nil
}

// menuPodAt resuelve el pod bajo el cursor para el menú contextual.
// En vistas sin hit-testing de filas (tablas) usa la fila elegida.
func (m *Model) menuPodAt(x, y int) (string, string, bool) {
	if m.podExp != nil || m.detail != nil || m.log != nil || m.beauty != nil || m.flow != nil || m.net != nil {
		return "", "", false
	}
	if m.deployView != nil {
		offset, visible := m.deployWindow()
		rel := y - 6
		idx := offset + rel
		if rel < 0 || rel >= visible || idx < 0 || idx >= len(m.deployView.pods) {
			return "", "", false
		}
		m.deployView.cursor = idx
		return m.deployView.ns, m.deployView.pods[idx].Name, true
	}
	if m.view == viewTable && m.tab == tabPods {
		row := m.tables[m.tab].SelectedRow()
		if row == nil || len(row) == 0 {
			return "", "", false
		}
		ns := m.namespace
		if m.namespace == "" && len(row) > 1 {
			ns = row[1]
		}
		return ns, row[0], true
	}
	if m.view != viewPanel {
		return "", "", false
	}
	g := m.panelGeometry()
	if y < g.topY0 || y >= g.topY0+g.topH {
		return "", "", false
	}
	if x >= g.sideX0 && x < g.sideX0+sideTotalWidth && y >= g.sideItemsY0 {
		offset, visible := m.sideWindow(g.topH)
		idx := offset + (y - g.sideItemsY0)
		items := m.sideItems()
		if y-g.sideItemsY0 >= visible || idx < 0 || idx >= len(items) || items[idx].pod == "" {
			return "", "", false
		}
		m.sideCursor = idx
		m.focus = focusSidebar
		return items[idx].ns, items[idx].pod, true
	}
	if x >= g.nodesX0 && y >= g.nodeY0 {
		if m.rightMode == rightContainers {
			offset, visible := m.rightWindow(g.topH)
			idx := offset + (y - g.nodeY0)
			if y-g.nodeY0 >= visible || idx < 0 || idx >= len(m.rightContainers()) || m.rightPod == "" {
				return "", "", false
			}
			m.contCursor = idx
			m.focus = focusNodes
			return m.rightNS, m.rightPod, true
		}
		if m.rightMode == rightTop {
			offset, visible := m.rightWindow(g.topH)
			rel := y - g.nodeY0
			idx := offset + rel
			entries := m.topPods()
			if rel >= visible || idx < 0 || idx >= len(entries) {
				return "", "", false
			}
			m.topCursor = idx
			m.focus = focusNodes
			return entries[idx].ns, entries[idx].pod.name, true
		}
		if m.rightMode == rightPods {
			offset, visible := m.rightWindow(g.topH)
			rel := y - g.nodeY0
			idx := offset + rel
			pods := m.rightPods()
			if rel >= visible || idx < 0 || idx >= len(pods) {
				return "", "", false
			}
			m.rightCursor = idx
			m.focus = focusNodes
			return m.rightNS, pods[idx].name, true
		}
	}
	return "", "", false
}

// menuDeployAt resuelve el deployment bajo el cursor (tarjetas o tabla).
func (m *Model) menuDeployAt(x, y int) (string, string, bool) {
	if m.deployView != nil || m.podExp != nil || m.detail != nil || m.log != nil || m.beauty != nil || m.flow != nil || m.net != nil {
		return "", "", false
	}
	if m.nsDash != nil {
		g := m.nsGeometry()
		if y < g.cardsY0 || y >= g.cardsY0+g.rows*cardHeight || x < 2 {
			return "", "", false
		}
		cx := x - 2
		if cx%g.cardStep >= g.cardOuter {
			return "", "", false
		}
		idx := ((y-g.cardsY0)/cardHeight+g.rowOffset)*g.perRow + cx/g.cardStep
		if idx < 0 || idx >= len(m.nsDash.deploys) {
			return "", "", false
		}
		m.nsDash.cursor = idx
		return m.nsDash.ns, m.nsDash.deploys[idx].Name, true
	}
	if m.view == viewTable && m.tab == tabDeployments {
		row := m.tables[m.tab].SelectedRow()
		if row == nil || len(row) == 0 {
			return "", "", false
		}
		ns := m.namespace
		if m.namespace == "" && len(row) > 1 {
			ns = row[1]
		}
		return ns, row[0], true
	}
	return "", "", false
}
