package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"kube-cmd-v3/internal/k8s"
)

// netView muestra el mapa de red animado ingress → service → pods.
type netView struct {
	ns     string
	doc    k8s.NetDoc
	tick   int
	cursor int // índice de Service seleccionado
}

type netMsg struct {
	ns  string
	doc k8s.NetDoc
	err error
}

func netCmd(ns string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			return netMsg{ns: ns, doc: k8s.DemoNetFor(ns)}
		}
		doc, err := c.NetDataFor(ns)
		return netMsg{ns: ns, doc: doc, err: err}
	}
}

// netPacket dibuja un paquete luminoso viajando por una pista.
func netPacket(tick, width int) string {
	if width <= 0 {
		return "─→"
	}
	offset := tick % width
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

const netRowH = 6 // tarjeta 3+borde+margen, igual en las 3 columnas

// netGeom describe la geometría de la vista de red.
type netGeom struct {
	leftW, midW, gapW int
	midX0             int
	cardsY0           int
	maxRows           int
	midOffset         int
}

func (m Model) netGeometry() netGeom {
	leftW, midW, gapW := 28, 30, 10
	cardsY0 := 7
	maxRows := (m.height - 13) / netRowH
	if maxRows < 1 {
		maxRows = 1
	}
	offset := 0
	if m.net != nil && len(m.net.doc.Services) > maxRows {
		offset = m.net.cursor - maxRows/2
		if offset < 0 {
			offset = 0
		}
		if offset > len(m.net.doc.Services)-maxRows {
			offset = len(m.net.doc.Services) - maxRows
		}
	}
	return netGeom{
		leftW: leftW, midW: midW, gapW: gapW,
		midX0:   2 + leftW + 2 + gapW + 2,
		cardsY0: cardsY0, maxRows: maxRows, midOffset: offset,
	}
}

// netCard dibuja una tarjeta fija de 3 líneas de contenido.
func netCard(title string, l2, l3 string, width int, border lipgloss.Color) string {
	body := strings.Join([]string{
		styleCardTitle.Render(truncate(title, width-4)),
		"  " + truncate(l2, width-6),
		"  " + truncate(l3, width-6),
	}, "\n")
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Width(width-2).
		Padding(0, 1).
		MarginBottom(1).
		Render(body)
}

// renderNet dibuja el mapa de red completo.
func (m Model) renderNet() string {
	nv := m.net
	title := styleDetailTitle.Render(fmt.Sprintf(" ◉ NET · %s ", nv.ns))
	head := lipgloss.JoinVertical(lipgloss.Left,
		m.renderHeader(), "", title,
		styleMuted.Render("  deploy → service → pods"),
		"",
	)
	doc := nv.doc
	fw := m.width - 6
	if m.loading && len(doc.Services) == 0 && len(doc.Deploys) == 0 {
		body := lipgloss.Place(fw, 8, lipgloss.Center, lipgloss.Center,
			m.spinner.View()+styleMuted.Render("  Scanning network…"))
		return lipgloss.JoinVertical(lipgloss.Left, head, body, "", m.renderStatus(), m.renderHelp())
	}
	if len(doc.Services) == 0 && len(doc.Deploys) == 0 {
		body := lipgloss.Place(fw, 8, lipgloss.Center, lipgloss.Center,
			styleMuted.Render("○  No network topology in this namespace"))
		return lipgloss.JoinVertical(lipgloss.Left, head, body, "", m.renderStatus(), m.renderHelp())
	}

	g := m.netGeometry()
	sel := ""
	if nv.cursor >= 0 && nv.cursor < len(doc.Services) {
		sel = doc.Services[nv.cursor].Name
	}
	// Deployments cuyos pods respalda el servicio elegido.
	selPods := map[string]bool{}
	for _, s := range doc.Services {
		if s.Name == sel {
			for _, p := range s.Pods {
				selPods[p] = true
			}
		}
	}
	linked := map[string]bool{}
	for _, d := range doc.Deploys {
		for _, p := range d.Pods {
			if selPods[p] {
				linked[d.Name] = true
				break
			}
		}
	}

	H := 1 + g.maxRows*netRowH
	rightW := fw - g.leftW - g.midW - g.gapW*2 - 8
	if rightW < 20 {
		rightW = 20
	}

	depTitle := fmt.Sprintf("DEPLOYS · %d", len(doc.Deploys))
	shownDep := doc.Deploys
	if len(shownDep) > g.maxRows {
		depTitle += fmt.Sprintf(" (+%d)", len(shownDep)-g.maxRows)
		shownDep = shownDep[:g.maxRows]
	}
	left := []string{styleSideTitle.Render(depTitle)}
	if len(shownDep) == 0 {
		left = append(left, styleMuted.Render("(no deploys)"))
	}
	for _, d := range shownDep {
		border := muted
		if linked[d.Name] {
			border = accent
		}
		left = append(left, netCard("▲ "+d.Name,
			fmt.Sprintf("%d/%d ready", d.Ready, d.Want),
			fmt.Sprintf("%d pods", len(d.Pods)), g.leftW, border))
	}

	center := []string{styleSideTitle.Render(fmt.Sprintf("SERVICES · %d", len(doc.Services)))}
	end := g.midOffset + g.maxRows
	if end > len(doc.Services) {
		end = len(doc.Services)
	}
	for i := g.midOffset; i < end; i++ {
		svc := doc.Services[i]
		l3 := fmt.Sprintf("%d pods", len(svc.Pods))
		if !svc.HasPods {
			l3 = "⚠ no endpoints"
		}
		border := muted
		if svc.Name == sel {
			border = logoCycle[m.frame%len(logoCycle)]
		}
		icon := "◉ "
		if svc.Kind == "LB" {
			icon = "🌐 "
		}
		center = append(center, netCard(icon+svc.Name,
			svc.Kind+" · "+strings.Join(svc.Ports, ","), l3, g.midW, border))
	}

	pods := k8s.NetSvcPods(doc, sel)
	podTitle := fmt.Sprintf("PODS · %s · %d", truncate(sel, 12), len(pods))
	if len(pods) > g.maxRows {
		podTitle += fmt.Sprintf(" (+%d)", len(pods)-g.maxRows)
		pods = pods[:g.maxRows]
	}
	right := []string{styleSideTitle.Render(podTitle)}
	if len(pods) == 0 {
		right = append(right, styleMuted.Render("(no target pods)"))
	}
	for _, p := range pods {
		ip := p.IP
		if ip == "" {
			ip = "—"
		}
		right = append(right, netCard("⬢ "+p.Name,
			fmt.Sprintf("%s %s", statusIcon(p.Status), p.Status), ip, rightW, muted))
	}

	// Paquetes solo en las filas de la ruta elegida.
	gap1Active := make([]bool, g.maxRows)
	for i, d := range shownDep {
		if i < g.maxRows && linked[d.Name] {
			gap1Active[i] = true
		}
	}
	gap2Active := make([]bool, g.maxRows)
	for i := range pods {
		if i < g.maxRows {
			gap2Active[i] = true
		}
	}
	leftLines := fixedBlock(left, g.leftW, H)
	midLines := fixedBlock(center, g.midW, H)
	rightLines := fixedBlock(right, rightW, H)
	gap1 := gapLines("rutas", gap1Active, nv.tick, g.gapW, H)
	gap2 := gapLines("endpoints", gap2Active, nv.tick+3, g.gapW, H)
	rows := make([]string, H)
	for i := 0; i < H; i++ {
		rows[i] = leftLines[i] + "  " + gap1[i] + "  " + midLines[i] + "  " + gap2[i] + "  " + rightLines[i]
	}
	body := strings.Join(rows, "\n")
	return lipgloss.JoinVertical(lipgloss.Left, head, body, "", m.renderStatus(), m.renderHelp())
}

// fixedBlock normaliza un bloque a ancho y alto exactos (respeta ANSI).
func fixedBlock(lines []string, width, height int) []string {
	flat := []string{}
	for _, ln := range lines {
		flat = append(flat, strings.Split(ln, "\n")...)
	}
	out := make([]string, 0, height)
	for i := 0; i < height && i < len(flat); i++ {
		part := flat[i]
		if w := lipgloss.Width(part); w < width {
			part += strings.Repeat(" ", width-w)
		}
		out = append(out, part)
	}
	blank := strings.Repeat(" ", width)
	for len(out) < height {
		out = append(out, blank)
	}
	return out
}

// gapLines dibuja la etiqueta y un paquete por fila activa.
func gapLines(label string, active []bool, tick, gapW, H int) []string {
	out := make([]string, H)
	lw := lipgloss.Width(label)
	pad := 0
	if lw < gapW {
		pad = (gapW - lw) / 2
	}
	out[0] = strings.Repeat(" ", pad) + styleMuted.Render(label) +
		strings.Repeat(" ", gapW-pad-lw)
	for r := 0; r < len(active); r++ {
		y := 1 + r*netRowH + 2
		if y < H && active[r] {
			out[y] = netPacket(tick+r*2, gapW)
		}
	}
	blank := strings.Repeat(" ", gapW)
	for i := range out {
		if out[i] == "" {
			out[i] = blank
		}
	}
	return out
}

// openNetSvcDescribe abre el describe del servicio (teclado y mouse).
func (m Model) openNetSvcDescribe(idx int) (tea.Model, tea.Cmd) {
	if m.net == nil || idx < 0 || idx >= len(m.net.doc.Services) {
		return m, nil
	}
	m.loading = true
	return m, detailCmd(k8s.KindServices, m.net.ns, m.net.doc.Services[idx].Name, m.demo, m.client)
}

// handleNetKey procesa teclas en la vista de red.
func (m Model) handleNetKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	fv := m.net
	switch key {
	case "esc":
		m.net = nil
		return m, nil
	case "t":
		ns := fv.ns
		m.net = nil
		return m.gotoTable(ns)
	case "r":
		m.loading = true
		return m, netCmd(fv.ns, m.demo, m.client)
	case "up", "k":
		fv.cursor--
	case "down", "j":
		fv.cursor++
	case "enter":
		return m.openNetSvcDescribe(fv.cursor)
	default:
		return m, nil
	}
	if fv.cursor < 0 {
		fv.cursor = 0
	}
	if fv.cursor >= len(fv.doc.Services) {
		fv.cursor = len(fv.doc.Services) - 1
	}
	return m, nil
}
