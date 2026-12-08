package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"kube-cmd-v3/internal/k8s"
)

// nsDashView muestra los deployments de un namespace como tarjetas.
type nsDashView struct {
	ns      string
	deploys []k8s.DeployCard
	loose   int
	cursor  int
}

// deployViewState lista los pods de un deployment.
type deployViewState struct {
	ns     string
	deploy string
	pods   []k8s.DeployPod
	cursor int
}

type nsDeploysMsg struct {
	ns      string
	deploys []k8s.DeployCard
	loose   int
	err     error
}

func nsDeploysCmd(ns string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			deploys, loose := k8s.DemoNamespaceDeploys(ns)
			return nsDeploysMsg{ns: ns, deploys: deploys, loose: loose}
		}
		deploys, loose, err := c.NamespaceDeploys(ns)
		return nsDeploysMsg{ns: ns, deploys: deploys, loose: loose, err: err}
	}
}

// nsGeom describe la cuadrícula de tarjetas del namespace.
type nsGeom struct {
	cardsY0, perRow, rows, rowOffset, cardStep int
	cardOuter                                  int
}

func (m Model) nsGeometry() nsGeom {
	fullW := m.width - 6
	minStep := cardContentW + 4 + 2
	perRow := fullW / minStep
	if perRow < 1 {
		perRow = 1
	}
	slotW := fullW / perRow
	cardOuter := slotW - 2
	if cardOuter < 12 {
		cardOuter = 12
	}
	cardsH := m.height - 10
	rows := cardsH / cardHeight
	if rows < 1 {
		rows = 1
	}
	rowOffset := 0
	if m.nsDash != nil && len(m.nsDash.deploys) > 0 {
		totalRows := (len(m.nsDash.deploys) + perRow - 1) / perRow
		if totalRows > rows {
			rowOffset = m.nsDash.cursor/perRow - rows/2
			if rowOffset < 0 {
				rowOffset = 0
			}
			if rowOffset > totalRows-rows {
				rowOffset = totalRows - rows
			}
		}
	}
	return nsGeom{cardsY0: 6, perRow: perRow, rows: rows, rowOffset: rowOffset, cardStep: slotW, cardOuter: cardOuter}
}

// deployWindow calcula la ventana visible de pods del deployment.
func (m Model) deployWindow() (offset, visible int) {
	visible = m.height - 10
	if visible < 1 {
		visible = 1
	}
	if m.deployView != nil && len(m.deployView.pods) > visible {
		offset = m.deployView.cursor - visible/2
		if offset < 0 {
			offset = 0
		}
		if offset > len(m.deployView.pods)-visible {
			offset = len(m.deployView.pods) - visible
		}
	}
	return offset, visible
}

func (m Model) renderNsDash() string {
	nd := m.nsDash
	g := m.nsGeometry()
	title := styleDetailTitle.Render(fmt.Sprintf(" ▤ NAMESPACE · %s ", nd.ns))
	pods, restarts, issues := 0, 0, 0
	for _, d := range nd.deploys {
		pods += len(d.Pods)
		issues += d.Issues()
		for _, p := range d.Pods {
			restarts += p.Restarts
		}
	}
	agg := styleMuted.Render(fmt.Sprintf("%d deployments · %d pods · ↻ %d restarts",
		len(nd.deploys), pods, restarts))
	if issues > 0 {
		agg += "  " + styleCardFooterWarn.Render(fmt.Sprintf("⚠ %d", issues))
	}
	if nd.loose > 0 {
		agg += "  " + styleMuted.Render(fmt.Sprintf("+%d loose pods", nd.loose))
	}
	head := lipgloss.JoinVertical(lipgloss.Left, m.renderHeader(), "", title, agg, "")
	fullW := m.width - 6
	var body string
	switch {
	case m.loading && len(nd.deploys) == 0:
		body = lipgloss.Place(fullW, g.rows*cardHeight, lipgloss.Center, lipgloss.Center,
			m.spinner.View()+styleMuted.Render("  Loading deployments…"))
	case len(nd.deploys) == 0:
		body = lipgloss.Place(fullW, g.rows*cardHeight, lipgloss.Center, lipgloss.Center,
			styleMuted.Render("○  No deployments in this namespace"))
	default:
		start := g.rowOffset * g.perRow
		end := start + g.rows*g.perRow
		if end > len(nd.deploys) {
			end = len(nd.deploys)
		}
		shown := nd.deploys[start:end]
		rows := []string{}
		for i := 0; i < len(shown); i += g.perRow {
			e := i + g.perRow
			if e > len(shown) {
				e = len(shown)
			}
			cards := []string{}
			for j := i; j < e; j++ {
				cards = append(cards, m.renderDeployCard(start+j, shown[j], g.cardOuter))
			}
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cards...))
		}
		body = lipgloss.JoinVertical(lipgloss.Left, rows...)
	}
	return lipgloss.JoinVertical(lipgloss.Left, head, body, "", m.renderStatus(), m.renderHelp())
}

// renderDeployCard dibuja una tarjeta de deployment (8 líneas).
func (m Model) renderDeployCard(idx int, d k8s.DeployCard, outerW int) string {
	inner := outerW - 2
	cw := inner - 2 // ancho útil: el padding reduce la zona de texto
	title := styleCardTitle.Render(truncate(d.Name, cw))
	var dot lipgloss.Color
	var icon string
	switch {
	case d.Issues() == 0 && d.Ready == d.Desired:
		dot, icon = okColor, "●"
	case d.Ready == 0:
		dot, icon = danger, "✖"
	default:
		if m.frame%2 == 0 {
			dot = warn
		} else {
			dot = danger
		}
		icon = "◐"
	}
	status := lipgloss.NewStyle().Foreground(dot).Bold(true).Render(icon) +
		fmt.Sprintf(" %d/%d ready", d.Ready, d.Desired)
	ago := styleMuted.Render("◷ " + d.Age)
	pad := cw - lipgloss.Width(status) - lipgloss.Width(ago)
	if pad < 1 {
		ago = ""
		pad = 1
	}
	statusLine := status + strings.Repeat(" ", pad) + ago
	img := "(no image)"
	if len(d.Images) > 0 {
		suffix := ""
		if len(d.Images) > 1 {
			suffix = fmt.Sprintf(" +%d", len(d.Images)-1)
		}
		img = truncate(d.Images[0], cw-2-len(suffix)) + suffix
	}
	imgLine := styleMuted.Render("⬢ " + img)
	podLines := []string{}
	for i := 0; i < 2; i++ {
		if i < len(d.Pods) {
			p := d.Pods[i]
			podLines = append(podLines, fmt.Sprintf("%s %s",
				statusIcon(p.Status), truncate(p.Name, cw-2)))
		} else {
			podLines = append(podLines, "")
		}
	}
	if len(d.Pods) > 2 {
		podLines[1] = styleMore.Render(fmt.Sprintf("+%d more pods", len(d.Pods)-1))
	}
	var footer string
	if d.Issues() == 0 {
		footer = styleCardFooterOK.Render("all ok")
	} else {
		footer = styleCardFooterWarn.Render(fmt.Sprintf("⚠ %d issues", d.Issues()))
	}
	content := strings.Join([]string{title, statusLine, imgLine, podLines[0], podLines[1], footer}, "\n")
	border := muted
	if m.nsDash != nil && idx == m.nsDash.cursor {
		border = logoCycle[m.frame%len(logoCycle)]
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Width(inner).
		Padding(0, 1).
		MarginRight(2).
		Render(content)
}

func (m Model) renderDeploy() string {
	dv := m.deployView
	title := styleDetailTitle.Render(fmt.Sprintf(" ▲ DEPLOY · %s · %s ", dv.deploy, dv.ns))
	restarts, issues := 0, 0
	for _, p := range dv.pods {
		restarts += p.Restarts
		if p.Status != "Running" && p.Status != "Succeeded" {
			issues++
		}
	}
	agg := styleMuted.Render(fmt.Sprintf("%d pods · ↻ %d restarts", len(dv.pods), restarts))
	if issues > 0 {
		agg += "  " + styleCardFooterWarn.Render(fmt.Sprintf("⚠ %d", issues))
	} else {
		agg += "  " + styleCardFooterOK.Render("all ok")
	}
	head := lipgloss.JoinVertical(lipgloss.Left, m.renderHeader(), "", title, agg, "")
	fullW := m.width - 6
	offset, visible := m.deployWindow()
	lines := []string{}
	end := offset + visible
	if end > len(dv.pods) {
		end = len(dv.pods)
	}
	for i := offset; i < end; i++ {
		p := dv.pods[i]
		row := fmt.Sprintf("%s %-36s  %-5s  ↻ %-3d  %-5s  %-15s  %s",
			statusIcon(p.Status), truncate(p.Name, 36), p.Ready,
			p.Restarts, p.Age, p.IP, p.Node)
		row = ansi.Truncate(row, fullW, "")
		if i == dv.cursor {
			row = highlightRow(row, fullW, true)
		} else if isDeadPod(p.Status) {
			row = deadRow(row, fullW)
		}
		lines = append(lines, row)
	}
	if len(lines) == 0 {
		lines = append(lines, styleMuted.Render("○  No pods"))
	}
	body := strings.Join(lines, "\n")
	return lipgloss.JoinVertical(lipgloss.Left, head, body, "", m.renderStatus(), m.renderHelp())
}

// handleNsDashKey procesa teclas en el dashboard del namespace.
func (m Model) handleNsDashKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	nd := m.nsDash
	perRow := m.nsGeometry().perRow
	switch key {
	case "esc":
		m.nsDash = nil
		return m, nil
	case "t":
		ns := nd.ns
		m.nsDash = nil
		m.deployView = nil
		return m.gotoTable(ns)
	case "f":
		m.flow = &flowView{ns: nd.ns}
		m.loading = true
		return m, flowCmd(nd.ns, m.demo, m.client)
	case "N":
		m.net = &netView{ns: nd.ns}
		m.loading = true
		return m, netCmd(nd.ns, m.demo, m.client)
	case "r":
		m.loading = true
		return m, nsDeploysCmd(nd.ns, m.demo, m.client)
	case "left", "h":
		nd.cursor--
	case "right", "l":
		nd.cursor++
	case "up", "k":
		nd.cursor -= perRow
	case "down", "j":
		nd.cursor += perRow
	case "home":
		nd.cursor = 0
	case "end":
		nd.cursor = len(nd.deploys) - 1
	case "enter":
		return m.openDeployView(nd.cursor)
	case "x":
		if nd.cursor >= 0 && nd.cursor < len(nd.deploys) {
			return m, m.openDeployMenu(nd.ns, nd.deploys[nd.cursor].Name)
		}
		return m, nil
	case "+", "=":
		if nd.cursor >= 0 && nd.cursor < len(nd.deploys) {
			m.loading = true
			return m, scaleDeployCmd(nd.ns, nd.deploys[nd.cursor].Name, 1, m.demo, m.client)
		}
		return m, nil
	case "-", "_":
		if nd.cursor >= 0 && nd.cursor < len(nd.deploys) {
			m.loading = true
			return m, scaleDeployCmd(nd.ns, nd.deploys[nd.cursor].Name, -1, m.demo, m.client)
		}
		return m, nil
	case "R":
		if nd.cursor >= 0 && nd.cursor < len(nd.deploys) {
			m.confirmRollout(nd.ns, nd.deploys[nd.cursor].Name)
		}
		return m, nil
	case "i":
		if nd.cursor >= 0 && nd.cursor < len(nd.deploys) {
			d := nd.deploys[nd.cursor]
			m.openImgInput(nd.ns, d.Name, d.Containers, d.Images)
		}
		return m, nil
	default:
		return m, nil
	}
	if nd.cursor < 0 {
		nd.cursor = 0
	}
	if nd.cursor >= len(nd.deploys) {
		nd.cursor = len(nd.deploys) - 1
	}
	return m, nil
}

// openDeployView abre la lista de pods de un deployment (teclado y mouse).
func (m Model) openDeployView(idx int) (tea.Model, tea.Cmd) {
	nd := m.nsDash
	if idx < 0 || idx >= len(nd.deploys) {
		return m, nil
	}
	d := nd.deploys[idx]
	m.deployView = &deployViewState{ns: nd.ns, deploy: d.Name, pods: d.Pods}
	return m, nil
}

// handleDeployKey procesa teclas en la lista de pods del deployment.
func (m Model) handleDeployKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	dv := m.deployView
	switch key {
	case "esc":
		m.deployView = nil
		return m, nil
	case "t":
		ns := dv.ns
		m.nsDash = nil
		m.deployView = nil
		return m.gotoTable(ns)
	case "r":
		m.loading = true
		return m, nsDeploysCmd(dv.ns, m.demo, m.client)
	case "up", "k":
		dv.cursor--
	case "down", "j":
		dv.cursor++
	case "pgup":
		dv.cursor -= 10
	case "pgdown":
		dv.cursor += 10
	case "home":
		dv.cursor = 0
	case "end":
		dv.cursor = len(dv.pods) - 1
	case "enter":
		if dv.cursor >= 0 && dv.cursor < len(dv.pods) {
			return m.openPodExplorer(dv.ns, dv.pods[dv.cursor].Name)
		}
		return m, nil
	case "D":
		if dv.cursor >= 0 && dv.cursor < len(dv.pods) {
			m.loading = true
			return m, podBeautyCmd(dv.ns, dv.pods[dv.cursor].Name, m.demo, m.client)
		}
		return m, nil
	case "l":
		if dv.cursor >= 0 && dv.cursor < len(dv.pods) {
			names := make([]string, 0, len(dv.pods))
			for _, p := range dv.pods {
				names = append(names, p.Name)
			}
			m.loading = true
			return m, podLogCmd(dv.ns, dv.pods[dv.cursor].Name, dv.deploy, names, "", m.demo, m.client)
		}
		return m, nil
	case "x":
		if dv.cursor >= 0 && dv.cursor < len(dv.pods) {
			return m, m.openPodMenu(dv.ns, dv.pods[dv.cursor].Name)
		}
		return m, nil
	default:
		return m, nil
	}
	if dv.cursor < 0 {
		dv.cursor = 0
	}
	if dv.cursor >= len(dv.pods) {
		dv.cursor = len(dv.pods) - 1
	}
	return m, nil
}
