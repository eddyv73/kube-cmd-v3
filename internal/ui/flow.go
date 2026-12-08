package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"kube-cmd-v3/internal/k8s"
)

// flowView muestra el flujo animado servicio → pods.
type flowView struct {
	ns     string
	doc    k8s.FlowDoc
	tick   int
	cursor int // índice de Link seleccionado
}

type flowMsg struct {
	ns  string
	doc k8s.FlowDoc
	err error
}

func flowCmd(ns string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			return flowMsg{ns: ns, doc: k8s.DemoFlowFor(ns)}
		}
		doc, err := c.FlowDataFor(ns)
		return flowMsg{ns: ns, doc: doc, err: err}
	}
}

// animateArrow dibuja un punto luminoso viajando por una pista.
func (v *flowView) animateArrow(width int) string {
	if width <= 0 {
		return "─→"
	}
	offset := v.tick % width
	var b strings.Builder
	for i := 0; i < width; i++ {
		switch {
		case i == offset:
			b.WriteRune('●')
		case i == offset-1:
			b.WriteRune('▸')
		default:
			b.WriteRune('─')
		}
	}
	return lipgloss.NewStyle().Foreground(glow).Render(b.String())
}

// flowGeom describe la geometría de la vista de flujo.
type flowGeom struct {
	gapW    int
	leftW   int
	midW    int
	rightW  int
	cardsY0 int
	rowH    int
}

func flowGeometry(width int) flowGeom {
	gapW := 8
	leftW := 26
	midW := 30
	rightW := width - leftW - midW - gapW*2 - 6
	if rightW < 20 {
		rightW = 20
	}
	return flowGeom{gapW: gapW, leftW: leftW, midW: midW, rightW: rightW, cardsY0: 4, rowH: 8}
}

// flowVisibleH calcula cuántas filas del documento caben en pantalla.
func (m Model) flowVisibleH() int {
	h := m.height - 12
	if h < 6 {
		h = 6
	}
	return h
}

// flowVisible devuelve las líneas visibles ya desplazadas.
func truncateFlow(s string, maxLines int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= maxLines {
		return s
	}
	return strings.Join(lines[:maxLines], "\n")
}

// renderFlow dibuja el flujo completo.
func (m Model) renderFlow() string {
	fv := m.flow
	title := styleDetailTitle.Render(fmt.Sprintf(" ◉ FLOW · %s ", fv.ns))
	head := lipgloss.JoinVertical(lipgloss.Left,
		m.renderHeader(), "", title,
		styleMuted.Render("  service → deploy → pods"),
		"",
	)
	doc := fv.doc
	fw := m.width - 6
	switch {
	case m.loading && len(doc.Deploys) == 0 && len(doc.Links) == 0:
		body := lipgloss.Place(fw, 8, lipgloss.Center, lipgloss.Center,
			m.spinner.View()+styleMuted.Render("  Tracing flow…"))
		return lipgloss.JoinVertical(lipgloss.Left, head, body, "", m.renderStatus(), m.renderHelp())
	case len(doc.Deploys) == 0 && len(doc.Links) == 0 && len(doc.ClusterIPs) == 0:
		body := lipgloss.Place(fw, 8, lipgloss.Center, lipgloss.Center,
			styleMuted.Render("○  No topology in this namespace"))
		return lipgloss.JoinVertical(lipgloss.Left, head, body, "", m.renderStatus(), m.renderHelp())
	}

	g := flowGeometry(fw)
	arrow1 := fv.animateArrow(g.gapW)
	arrow2 := fv.animateArrow(g.gapW)

	// Columna izquierda: servicios (↓ = LoadBalancer arriba).
	left := []string{styleSideTitle.Render("SERVICES")}
	for i, lk := range doc.Links {
		left = append(left, m.flowSvcCard(lk, true, i == fv.cursor))
		left = append(left, "▶ "+arrow1+" "+styleMuted.Render("external"))
	}
	if len(doc.Links) > 0 && len(doc.ClusterIPs) > 0 {
		left = append(left, styleMuted.Render("── ClusterIP ─────────────"))
	}
	for _, ci := range doc.ClusterIPs {
		lk := k8s.FlowLink{Name: ci.Name, Ports: ci.Ports, Endpoints: ci.Endpoints}
		left = append(left, m.flowSvcCard(lk, false, false))
	}
	leftBlock := truncateFlow(strings.Join(left, "\n"), m.flowVisibleH())

	// Columna central: deployments (los implicados primero).
	center := []string{styleSideTitle.Render("DEPLOYS")}
	seen := map[string]bool{}
	for _, lk := range doc.Links {
		for _, fd := range doc.Deploys {
			if fd.Name == lk.Deploy && !seen[fd.Name] {
				center = append(center, m.flowDeployCard(fd, true))
				center = append(center, "▶ "+arrow2+" "+styleMuted.Render("pods"))
				seen[fd.Name] = true
			}
		}
	}
	if len(seen) > 0 && len(doc.Deploys) > len(seen) {
		center = append(center, styleMuted.Render("── internal ─────────────────"))
	}
	for _, fd := range doc.Deploys {
		if !seen[fd.Name] {
			center = append(center, m.flowDeployCard(fd, false))
		}
	}
	centerBlock := truncateFlow(strings.Join(center, "\n"), m.flowVisibleH())

	// Columna derecha: pods del deploy del service elegido.
	right := []string{styleSideTitle.Render("PODS")}
	sel := ""
	if fv.cursor >= 0 && fv.cursor < len(doc.Links) {
		sel = doc.Links[fv.cursor].Deploy
	}
	if sel != "" {
		for _, fd := range doc.Deploys {
			if fd.Name == sel {
				for _, p := range fd.Pods {
					right = append(right, m.flowPodCard(p))
				}
			}
		}
	}
	if len(right) == 1 {
		right = append(right, styleMuted.Render("(pick a service)"))
	}
	rightBlock := truncateFlow(strings.Join(right, "\n"), m.flowVisibleH())

	gap := strings.Repeat(" ", g.gapW)
	body := lipgloss.JoinHorizontal(lipgloss.Top, leftBlock, gap, centerBlock, gap, rightBlock)
	return lipgloss.JoinVertical(lipgloss.Left, head, body, "", m.renderStatus(), m.renderHelp())
}

func portKind(external bool) string {
	if external {
		return "LB"
	}
	return "ClusterIP"
}

func truncJoin(s []string, max int) string {
	if len(s) == 0 {
		return "—"
	}
	if len(s) <= max {
		return strings.Join(s, ",")
	}
	return strings.Join(s[:max], ",") + fmt.Sprintf("+%d", len(s)-max)
}

func (m Model) flowSvcCard(lk k8s.FlowLink, external bool, selected bool) string {
	g := flowGeometry(m.width - 6)
	title := "● " + lk.Name
	if external {
		title = "◉ " + lk.Name
	}
	port := "?"
	if len(lk.Ports) > 0 {
		port = strings.Join(lk.Ports, ",")
	}
	body := strings.Join([]string{
		styleCardTitle.Render(truncate(title, g.leftW-4)),
		"  " + truncate(port, g.leftW-6),
		"  " + styleMuted.Render(truncate(portKind(external)+" · "+truncJoin(lk.Endpoints, 1), g.leftW-6)),
	}, "\n")
	border := muted
	if selected {
		border = logoCycle[m.frame%len(logoCycle)]
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Width(g.leftW-2).
		Padding(0, 1).
		MarginBottom(1).
		Render(body)
}

func (m Model) flowDeployCard(fd k8s.FlowDeploy, hot bool) string {
	g := flowGeometry(m.width - 6)
	var icon string
	switch {
	case fd.Ready == fd.Want && fd.Want > 0:
		icon = "●"
	case fd.Ready == 0:
		icon = "✖"
	default:
		icon = "◐"
	}
	bar := usageBar(pct(int64(fd.Ready), int64(fd.Want)), 10)
	body := strings.Join([]string{
		styleCardTitle.Render(truncate("▲ "+fd.Name, g.midW-4)),
		fmt.Sprintf("  %s %d/%d  %s", icon, fd.Ready, fd.Want, bar),
		"  " + styleMuted.Render("replicas"),
	}, "\n")
	border := muted
	if hot {
		border = accent
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Width(g.midW-2).
		Padding(0, 1).
		MarginBottom(1).
		Render(body)
}

func (m Model) flowPodCard(p k8s.FlowPod) string {
	g := flowGeometry(m.width - 6)
	body := strings.Join([]string{
		styleCardTitle.Render(truncate("⬢ "+p.Name, g.rightW-4)),
		"  " + fmt.Sprintf("%s %-10s %s", statusIcon(p.Status), p.Status, p.Ready),
	}, "\n")
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(muted).
		Width(g.rightW-2).
		Padding(0, 1).
		MarginBottom(1).
		Render(body)
}

// handleFlowKey procesa teclas en la vista de flujo.
func (m Model) handleFlowKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	fv := m.flow
	switch key {
	case "esc":
		m.flow = nil
		return m, nil
	case "t":
		ns := fv.ns
		m.flow = nil
		return m.gotoTable(ns)
	case "N":
		m.net = &netView{ns: fv.ns}
		m.flow = nil
		m.loading = true
		return m, netCmd(fv.ns, m.demo, m.client)
	case "r":
		m.loading = true
		return m, flowCmd(fv.ns, m.demo, m.client)
	case "up", "k":
		fv.cursor--
	case "down", "j":
		fv.cursor++
	case "enter":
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
	default:
		return m, nil
	}
	if fv.cursor < 0 {
		fv.cursor = 0
	}
	if fv.cursor >= len(fv.doc.Links) {
		fv.cursor = len(fv.doc.Links) - 1
	}
	return m, nil
}
