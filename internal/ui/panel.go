package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"kube-cmd-v3/internal/k8s"
)

// viewMode alterna entre el panel en vivo y las tablas clásicas.
type viewMode int

const (
	viewPanel viewMode = iota
	viewTable
)

// focusZone indica qué zona del panel tiene el foco.
type focusZone int

const (
	focusSidebar focusZone = iota
	focusNodes
	focusCards
)

const (
	sideTotalWidth = 26
	cardContentW   = 30
	cardHeight     = 8 // 6 líneas + borde (deployments)
	nsCardHeight   = 6 // 4 líneas + borde (namespaces)
)

// podBrief resume un pod para el panel.
type podBrief struct {
	name   string
	status string
}

// rightMode indica qué muestra el panel derecho del DASH.
type rightMode int

const (
	rightNodes rightMode = iota
	rightPods
	rightContainers
	rightTop
)

// dashPod es un pod detallado para el panel derecho.
// Fila cruda: nombre, namespace, ready, estado, restarts, edad, ip, nodo.
type dashPod struct {
	name     string
	status   string
	ready    string
	restarts string
	age      string
	ip       string
	node     string
	cpuPct   float64 // -1 si se desconoce
	memPct   float64
	basis    string
	cpu      int64
	mem      int64
	reqCPU   int64
	limCPU   int64
	reqMem   int64
	limMem   int64
	ports    []string
	services []string
	ctrs     []dashContainer
}

// dashContainer es un contenedor con % propio.
type dashContainer struct {
	name   string
	cpu    int64
	mem    int64
	cpuPct float64
	memPct float64
	reqCPU int64
	limCPU int64
	reqMem int64
	limMem int64
}

// computeDashPods agrupa filas crudas de pods por namespace con su uso.
func computeDashPods(rows [][]string, usage map[string]k8s.PodUse) map[string][]dashPod {
	out := map[string][]dashPod{}
	for _, r := range rows {
		if len(r) < 8 {
			continue
		}
		p := dashPod{
			name: r[0], status: r[3], ready: r[2],
			restarts: r[4], age: r[5], ip: r[6], node: r[7],
			cpuPct: -1, memPct: -1,
		}
		if u, ok := usage[r[1]+"/"+r[0]]; ok {
			p.cpuPct, p.memPct = u.CPUPct, u.MemPct
			p.basis = u.Basis
			p.cpu, p.mem = u.CPU, u.Mem
			p.reqCPU, p.limCPU, p.reqMem, p.limMem = u.ReqCPU, u.LimCPU, u.ReqMem, u.LimMem
			p.ports = u.Ports
			p.services = u.Services
			for _, c := range u.Containers {
				p.ctrs = append(p.ctrs, dashContainer{
					name: c.Name, cpu: c.CPU, mem: c.Mem,
					cpuPct: c.CPUPct, memPct: c.MemPct,
					reqCPU: c.ReqCPU, limCPU: c.LimCPU,
					reqMem: c.ReqMem, limMem: c.LimMem,
				})
			}
		}
		out[r[1]] = append(out[r[1]], p)
	}
	for ns := range out {
		sort.Slice(out[ns], func(i, j int) bool { return out[ns][i].name < out[ns][j].name })
	}
	return out
}

// nsStat agrega el estado de un namespace.
type nsStat struct {
	name      string
	total     int
	running   int
	succeeded int
	restarts  int
	pods      []podBrief
}

// healthy devuelve los pods en buen estado (Running o Succeeded).
func (s *nsStat) healthy() int { return s.running + s.succeeded }

// issues devuelve los pods que necesitan atención.
func (s *nsStat) issues() int { return s.total - s.healthy() }

// sideItem es una fila del árbol lateral (cabecera o pod).
type sideItem struct {
	ns     string
	pod    string // "" = cabecera de namespace
	status string // solo para pods
}

// computeStats agrupa filas crudas de pods por namespace.
// Formato de fila: nombre, namespace, ready, estado, restarts, edad, ip, nodo.
func computeStats(rows [][]string) map[string]*nsStat {
	stats := map[string]*nsStat{}
	for _, r := range rows {
		if len(r) < 5 {
			continue
		}
		name, ns, status := r[0], r[1], r[3]
		rest := 0
		fmt.Sscanf(r[4], "%d", &rest)
		st, ok := stats[ns]
		if !ok {
			st = &nsStat{name: ns}
			stats[ns] = st
		}
		st.total++
		switch status {
		case "Running":
			st.running++
		case "Succeeded":
			st.succeeded++
		}
		st.restarts += rest
		st.pods = append(st.pods, podBrief{name: name, status: status})
	}
	for _, st := range stats {
		sort.Slice(st.pods, func(i, j int) bool { return st.pods[i].name < st.pods[j].name })
	}
	return stats
}

// mergeOrder ordena namespaces: primero los conocidos, luego extras.
func mergeOrder(known []string, stats map[string]*nsStat) []string {
	order := []string{}
	seen := map[string]bool{}
	for _, ns := range known {
		if _, ok := stats[ns]; ok {
			order = append(order, ns)
			seen[ns] = true
		}
	}
	extras := []string{}
	for ns := range stats {
		if !seen[ns] {
			extras = append(extras, ns)
		}
	}
	sort.Strings(extras)
	return append(order, extras...)
}

// flattenSidebar aplana el árbol en filas visibles, aplicando el filtro.
// Con filtro: solo namespaces que coinciden (muestran todos sus pods) o que
// tienen pods coincidentes (auto-expandidos).
func flattenSidebar(order []string, stats map[string]*nsStat, expanded map[string]bool, filter string) []sideItem {
	items := []sideItem{}
	q := strings.ToLower(filter)
	for _, ns := range order {
		st, ok := stats[ns]
		if q != "" {
			nsMatch := strings.Contains(strings.ToLower(ns), q)
			if !nsMatch && !nsHasMatch(st, q) {
				continue
			}
			items = append(items, sideItem{ns: ns})
			if !ok {
				continue
			}
			for _, p := range st.pods {
				if nsMatch || strings.Contains(strings.ToLower(p.name), q) {
					items = append(items, sideItem{ns: ns, pod: p.name, status: p.status})
				}
			}
			continue
		}
		items = append(items, sideItem{ns: ns})
		if !expanded[ns] {
			continue
		}
		if ok {
			for _, p := range st.pods {
				items = append(items, sideItem{ns: ns, pod: p.name, status: p.status})
			}
		}
	}
	return items
}

func nsHasMatch(st *nsStat, q string) bool {
	if st == nil {
		return false
	}
	for _, p := range st.pods {
		if strings.Contains(strings.ToLower(p.name), q) {
			return true
		}
	}
	return false
}

// previewPods elige hasta 2 pods: primero los que necesitan atención.
func previewPods(pods []podBrief) []podBrief {
	out := []podBrief{}
	for _, p := range pods {
		if len(out) >= 2 {
			break
		}
		if p.status != "Running" && p.status != "Succeeded" {
			out = append(out, p)
		}
	}
	for _, p := range pods {
		if len(out) >= 2 {
			break
		}
		dup := false
		for _, q := range out {
			if q.name == p.name {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, p)
		}
	}
	return out
}

var sparkBlocks = []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// sparkline dibuja una mini-gráfica con los últimos valores.
func sparkline(vals []int, width int) string {
	if width <= 0 {
		return ""
	}
	if len(vals) == 0 {
		return strings.Repeat(string(sparkBlocks[0]), width)
	}
	tail := vals
	if len(tail) > width {
		tail = tail[len(tail)-width:]
	}
	max := 0
	for _, v := range tail {
		if v > max {
			max = v
		}
	}
	var b strings.Builder
	for i := 0; i < width-len(tail); i++ {
		b.WriteRune(sparkBlocks[0])
	}
	for _, v := range tail {
		if max == 0 {
			b.WriteRune(sparkBlocks[0])
			continue
		}
		idx := v * (len(sparkBlocks) - 1) / max
		b.WriteRune(sparkBlocks[idx])
	}
	return b.String()
}

func agoShort(t time.Time) string {
	d := time.Since(t)
	if d < 0 {
		d = 0
	}
	if d < time.Minute {
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	}
	return fmt.Sprintf("%dm ago", int(d.Minutes()))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return "…"
	}
	return s[:n-1] + "…"
}

// Estilos del panel.
var (
	stylePanelTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentSoft)

	styleLiveLabel = lipgloss.NewStyle().
			Bold(true).
			Foreground(fg)

	styleSideTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentSoft)

	styleSideSelected = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(accent)

	styleSideBlur = lipgloss.NewStyle().
			Foreground(fg).
			Background(bgSubtle)

	styleDeadRow = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#4D0F16"))

	styleCardTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(fg)

	styleCardFooterOK = lipgloss.NewStyle().
				Foreground(muted)

	styleCardFooterWarn = lipgloss.NewStyle().
				Foreground(warn).
				Bold(true)

	styleMore = lipgloss.NewStyle().
			Foreground(muted).
			Italic(true)
)

// highlightRow pinta una fila seleccionada a ancho exacto. Primero elimina
// los estilos anidados para que el fondo cubra toda la fila con una sola
// secuencia (los fondos sobre ANSI anidado se recortan en algunos renderers).
func highlightRow(s string, width int, focused bool) string {
	plain := ansi.Strip(s)
	plain = ansi.Truncate(plain, width, "…")
	if w := lipgloss.Width(plain); w < width {
		plain += strings.Repeat(" ", width-w)
	}
	if focused {
		return styleSideSelected.Render(plain)
	}
	return styleSideBlur.Render(plain)
}

// isDeadPod dice si un estado cuenta como pod muerto (rojo).
func isDeadPod(status string) bool {
	return statusIcon(status) == "✖"
}

// deadRow sombrea en rojo una fila de pod muerto a ancho exacto, con
// una sola envoltura SGR igual que highlightRow.
func deadRow(s string, width int) string {
	plain := ansi.Strip(s)
	plain = ansi.Truncate(plain, width, "")
	if w := lipgloss.Width(plain); w < width {
		plain += strings.Repeat(" ", width-w)
	}
	return styleDeadRow.Render(plain)
}

// panelGeom describe la geometría del panel en coordenadas de pantalla
// (origen 0,0). La usan el render y el manejo del mouse.
type panelGeom struct {
	topH, cardRows, perRow int
	topY0                  int
	sideX0                 int
	sideItemsY0            int
	nodesX0                int
	nodeY0                 int
	cardsY0                int
	cardStep               int
	cardOuter              int
}

func (m Model) panelGeometry() panelGeom {
	bodyH := m.height - 10
	if bodyH < 6 {
		bodyH = 6
	}
	fullW := m.width - 6
	minStep := cardContentW + 4 + 2
	perRow := fullW / minStep
	if perRow < 1 {
		perRow = 1
	}
	// Las tarjetas se estiran para llenar la fila.
	slotW := fullW / perRow
	cardOuter := slotW - 2
	if cardOuter < 12 {
		cardOuter = 12
	}
	need := (len(m.statsOrder) + perRow - 1) / perRow
	if need < 1 {
		need = 1
	}
	maxRows := (bodyH - 2 - 10) / nsCardHeight
	if maxRows < 1 {
		maxRows = 1
	}
	if maxRows > 2 {
		maxRows = 2
	}
	rows := need
	if rows > maxRows {
		rows = maxRows
	}
	topH := bodyH - 2 - rows*nsCardHeight
	if topH < 8 {
		topH = 8
	}
	topY0 := 6
	nodeY0 := topY0 + 2
	if m.rightMode == rightPods || m.rightMode == rightTop {
		nodeY0++ // PODS y TOP tienen encabezado de columnas
	}
	return panelGeom{
		topH: topH, cardRows: rows, perRow: perRow,
		topY0:       topY0,
		sideX0:      2,
		sideItemsY0: topY0 + 2,
		nodesX0:     2 + sideTotalWidth + 2,
		nodeY0:      nodeY0,
		cardsY0:     topY0 + topH + 2,
		cardStep:    slotW,
		cardOuter:   cardOuter,
	}
}

// renderPanel dibuja la vista principal: sidebar, nodos y tarjetas.
func (m Model) renderPanel() string {
	g := m.panelGeometry()
	side := m.renderSidebar(g.topH)
	nodesW := m.width - 6 - sideTotalWidth - 2
	if nodesW < 20 {
		nodesW = 20
	}
	nodes := m.renderRightPanel(nodesW, g.topH)
	top := lipgloss.JoinHorizontal(lipgloss.Top, side, "  ", nodes)
	fullW := m.width - 6
	cardsTitle := fmt.Sprintf("NAMESPACES · %d", len(m.statsOrder))
	if hidden := len(m.statsOrder) - g.cardRows*g.perRow; hidden > 0 {
		cardsTitle += fmt.Sprintf(" (+%d more)", hidden)
	}
	bottom := lipgloss.JoinVertical(lipgloss.Left,
		styleSideTitle.Render(cardsTitle),
		m.renderCards(fullW, g.cardRows*nsCardHeight),
	)
	body := lipgloss.JoinVertical(lipgloss.Left, top, "", bottom)
	return lipgloss.JoinVertical(lipgloss.Left,
		m.renderHeader(),
		"",
		stylePanelTitle.Render("MAIN DASH"),
		m.renderLive(),
		"",
		body,
		"",
		m.renderStatus(),
		m.renderHelp(),
	)
}

// renderLive dibuja la línea de agregados con punto pulsante.
func (m Model) renderLive() string {
	pods, healthy, restarts := 0, 0, 0
	for _, st := range m.stats {
		pods += st.total
		healthy += st.healthy()
		restarts += st.restarts
	}
	issues := pods - healthy
	var dot lipgloss.Color
	if issues > 0 {
		// Pulso de alerta entre ámbar y rojo.
		if m.frame%2 == 0 {
			dot = warn
		} else {
			dot = danger
		}
	} else {
		// Pulso normal entre acento y brillo.
		if m.frame%2 == 0 {
			dot = accentSoft
		} else {
			dot = glow
		}
	}
	line := lipgloss.NewStyle().Foreground(dot).Bold(true).Render("●") + " " +
		styleLiveLabel.Render("LIVE") +
		styleMuted.Render(fmt.Sprintf("  ns: %d · pods: %d · ok: %d · restarts: %d",
			len(m.statsOrder), pods, healthy, restarts))
	if issues > 0 {
		line += "  " + styleCardFooterWarn.Render(fmt.Sprintf("⚠ %d", issues))
	}
	return line
}

// sideWindow calcula la ventana visible del árbol lateral.
func (m Model) sideWindow(height int) (offset, visible int) {
	items := m.sideItems()
	visible = height - 2
	if visible < 1 {
		visible = 1
	}
	if len(items) > visible {
		offset = m.sideCursor - visible/2
		if offset < 0 {
			offset = 0
		}
		if offset > len(items)-visible {
			offset = len(items) - visible
		}
	}
	return offset, visible
}

// renderSidebar dibuja el árbol namespaces → pods.
func (m Model) renderSidebar(height int) string {
	items := m.sideItems()
	offset, visible := m.sideWindow(height)
	inner := sideTotalWidth - 4
	lines := []string{styleSideTitle.Render("NS ▸ PODS")}
	end := offset + visible
	if end > len(items) {
		end = len(items)
	}
	for i := offset; i < end; i++ {
		it := items[i]
		var line string
		if it.pod == "" {
			arrow := "▸"
			if m.expanded[it.ns] {
				arrow = "▾"
			}
			n := 0
			if st, ok := m.stats[it.ns]; ok {
				n = st.total
			}
			line = fmt.Sprintf("%s %s (%d)", arrow, truncate(it.ns, inner-8), n)
		} else {
			line = fmt.Sprintf("  %s %s", statusIcon(it.status), truncate(it.pod, inner-4))
		}
		if i == m.sideCursor {
			line = highlightRow(line, inner, m.focus == focusSidebar)
		}
		lines = append(lines, line)
	}
	// Rellenar hasta la altura para alinear con las tarjetas.
	for len(lines) < visible+1 {
		lines = append(lines, "")
	}
	borderColor := muted
	if m.focus == focusSidebar {
		borderColor = accent
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(sideTotalWidth-2).
		Height(height-2).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

// nodeWindow calcula la ventana visible de nodos (2 líneas por nodo).
func (m Model) nodeWindow(height int) (offset, visible int) {
	visible = (height - 3) / 2
	if visible < 1 {
		visible = 1
	}
	if len(m.panelNodes) > visible {
		offset = m.nodeCursor - visible/2
		if offset < 0 {
			offset = 0
		}
		if offset > len(m.panelNodes)-visible {
			offset = len(m.panelNodes) - visible
		}
	}
	return offset, visible
}

// renderRightPanel alterna nodos, pods y contenedores.
func (m Model) renderRightPanel(width, height int) string {
	switch m.rightMode {
	case rightContainers:
		return m.renderRightContainers(width, height)
	case rightPods:
		return m.renderRightPods(width, height)
	case rightTop:
		return m.renderTop(width, height)
	default:
		return m.renderNodesPanel(width, height)
	}
}

// rightPods devuelve los pods cargados en el panel derecho.
func (m Model) rightPods() []dashPod {
	if m.dashPods == nil {
		return nil
	}
	pods := m.dashPods[m.rightNS]
	if m.filter == "" {
		return pods
	}
	q := strings.ToLower(m.filter)
	out := []dashPod{}
	for _, p := range pods {
		if strings.Contains(strings.ToLower(p.name), q) {
			out = append(out, p)
		}
	}
	return out
}

// sparklineF dibuja una mini-gráfica desde valores 0..1.
func sparklineF(vals []float64, width int) string {
	iv := make([]int, len(vals))
	for i, v := range vals {
		if v < 0 {
			v = 0
		}
		iv[i] = int(v*100 + 0.5)
	}
	return sparkline(iv, width)
}

func pctColor(p float64) lipgloss.Color {
	switch {
	case p < 0.6:
		return okColor
	case p < 0.85:
		return warn
	default:
		return danger
	}
}

func formatRes(v int64, cpu bool) string {
	if cpu {
		return k8s.FormatMilli(v)
	}
	return k8s.FormatBytes(v)
}

// writeRes escribe "uso/lim pct% barra spark (req …)" o "uso (req …)".
func writeRes(b *strings.Builder, use, lim, req int64, pct float64, cpu bool, spark string, barW int) {
	fu := formatRes(use, cpu)
	cap := lim
	if cap <= 0 {
		cap = req
	}
	if pct < 0 || cap <= 0 {
		if use > 0 {
			b.WriteString(fu + " n/a")
		} else {
			b.WriteString("n/a")
		}
		return
	}
	if lim > 0 {
		fmt.Fprintf(b, "%s/%s %3.0f%% %s", fu, formatRes(lim, cpu), pct*100, usageBar(pct, barW))
	} else {
		fmt.Fprintf(b, "%s (req %s) %3.0f%% %s", fu, formatRes(req, cpu), pct*100, usageBar(pct, barW))
	}
	if spark != "" {
		fmt.Fprintf(b, " %s", lipgloss.NewStyle().Foreground(pctColor(pct)).Render(spark))
	}
	if lim > 0 && req > 0 && req != lim {
		fmt.Fprintf(b, " (req %s)", formatRes(req, cpu))
	}
}

// Anchos fijos de las columnas del blade PODS (el nombre es flexible).
const (
	podWReady = 5 // "READY"
	podWRest  = 4 // "↻" + 3
	podWAge   = 4 // "AGE"
	podWUse   = 7
	podWPct   = 4
	podWNet   = 11 // "↓999M ↑999M"
	podWSpark = 7  // espacio + 6 bloques
)

// podTailWidth calcula el ancho visible de la parte fija de la fila.
func podTailWidth(showSpark, showNet bool) int {
	w := 2 + podWReady + 2 + podWRest + 2 + podWAge + 2 +
		podWUse + 1 + podWPct + 2 + podWUse + 1 + podWPct
	if showNet {
		w += 2 + podWNet
	}
	if showSpark {
		w += podWSpark
	}
	return w
}

// podNetCell es la celda NET de una fila (tasas Prometheus).
type podNetCell struct {
	show   bool
	ok     bool
	rx, tx float64
}

// fit recorta un valor a su ancho de columna.
func fit(s string, w int) string {
	return ansi.Truncate(s, w, "")
}

// compactNet formatea "↓rx ↑tx" o — sin datos.
func compactNet(ok bool, rx, tx float64) string {
	if !ok {
		return "—"
	}
	return "↓" + k8s.FormatRate(rx) + " ↑" + k8s.FormatRate(tx)
}

// renderPodRow dibuja un pod en una sola línea con columnas alineadas.
func (m Model) renderPodRow(p dashPod, nameW int, showSpark bool, net podNetCell) string {
	spark := ""
	if showSpark {
		if hist := m.podHist[m.rightNS+"/"+p.name]; len(hist) > 0 {
			spark = " " + lipgloss.NewStyle().Foreground(pctColor(p.cpuPct)).Render(sparklineF(hist, 6))
		} else {
			spark = strings.Repeat(" ", podWSpark)
		}
	}
	netStr := ""
	if net.show {
		netStr = fmt.Sprintf("  %*s", podWNet, compactNet(net.ok, net.rx, net.tx))
	}
	tail := fmt.Sprintf("  %-*s  ↻%-3s  %-*s  %*s %s  %*s %s%s%s",
		podWReady, fit(p.ready, podWReady),
		fit(p.restarts, 3),
		podWAge, fit(p.age, podWAge),
		podWUse, fit(compactUse(p.cpu, p.cpuPct, true), podWUse), compactPct(p.cpuPct),
		podWUse, fit(compactUse(p.mem, p.memPct, false), podWUse), compactPct(p.memPct),
		netStr, spark)
	return fmt.Sprintf("%s %-*s%s", statusIcon(p.status), nameW, ansi.Truncate(p.name, nameW, "…"), tail)
}

// podRowHeader dibuja el encabezado de columnas del blade PODS.
func podRowHeader(nameW int, showSpark, showNet bool) string {
	netH := ""
	if showNet {
		netH = fmt.Sprintf("  %*s", podWNet, "NET ↓↑")
	}
	sparkH := ""
	if showSpark {
		sparkH = fmt.Sprintf("  %-*s", podWSpark-2, "TREND")
	}
	h := fmt.Sprintf("  %-*s  %-*s  ↻%-3s  %-*s  %*s %*s  %*s %*s%s%s",
		nameW, "POD", podWReady, "READY", "",
		podWAge, "AGE",
		podWUse, "CPU", podWPct, "%", podWUse, "MEM", podWPct, "%",
		netH, sparkH)
	return styleMuted.Render(h)
}

// compactUse formatea un uso ("2m", "127Mi") o n/a sin métricas.
func compactUse(v int64, pct float64, cpu bool) string {
	if v > 0 || pct >= 0 {
		return formatRes(v, cpu)
	}
	return "n/a"
}

// compactPct formatea un porcentaje coloreado (siempre 4 celdas) o n/a.
func compactPct(pct float64) string {
	plain := " n/a"
	if pct >= 0 {
		plain = fmt.Sprintf("%3.0f%%", pct*100)
	}
	return lipgloss.NewStyle().Foreground(pctColor(pct)).Bold(true).Render(plain)
}

// rightContainers devuelve los contenedores del pod del blade.
func (m Model) rightContainers() []dashContainer {
	for _, p := range m.rightPods() {
		if p.name == m.rightPod {
			return p.ctrs
		}
	}
	return nil
}

// rightWindow calcula la ventana visible del panel derecho (1 línea por fila).
func (m Model) rightWindow(height int) (offset, visible int) {
	n := len(m.rightPods())
	cursor := m.rightCursor
	visible = height - 5 // borde + título + encabezado + pie
	switch m.rightMode {
	case rightContainers:
		n = len(m.rightContainers())
		cursor = m.contCursor
		visible = height - 4 // sin encabezado
	case rightTop:
		n = len(m.topPods())
		cursor = m.topCursor
	}
	if visible < 1 {
		visible = 1
	}
	if n > visible {
		offset = cursor - visible/2
		if offset < 0 {
			offset = 0
		}
		if offset > n-visible {
			offset = n - visible
		}
	}
	return offset, visible
}

// rightLinesPer devuelve las líneas por fila del panel derecho.
// renderRightContainers dibuja los contenedores del pod en el blade.
func (m Model) renderRightContainers(width, height int) string {
	ctrs := m.rightContainers()
	offset, visible := m.rightWindow(height)
	inner := width - 4
	if inner < 10 {
		inner = 10
	}
	title := styleSideTitle.Render(fmt.Sprintf("CONTAINERS · %s/%s · %d", m.rightNS, truncate(m.rightPod, 24), len(ctrs)))
	lines := []string{title}
	if len(ctrs) == 0 {
		lines = append(lines, styleMuted.Render("(no container data)"))
	}
	end := offset + visible
	if end > len(ctrs) {
		end = len(ctrs)
	}
	for i := offset; i < end; i++ {
		row := ansi.Truncate(m.renderContainerRow(ctrs[i], inner), inner, "")
		if i == m.contCursor {
			row = highlightRow(row, inner, m.focus == focusNodes)
		}
		lines = append(lines, row)
	}
	for len(lines) < visible+1 {
		lines = append(lines, "")
	}
	lines = append(lines, styleMuted.Render("↵ explorer · l logs · esc pods"))
	return m.rightFrame(lines, width, height)
}

// renderContainerRow dibuja un contenedor con % y sparkline animado.
func (m Model) renderContainerRow(c dashContainer, inner int) string {
	barW, sparkW := 8, 8
	if inner < 80 {
		barW, sparkW = 5, 0
	}
	var b strings.Builder
	fmt.Fprintf(&b, "⬢ %-16s CPU ", truncate(c.name, 16))
	spark := ""
	if sparkW > 0 {
		if hist := m.podHist[m.rightNS+"/"+m.rightPod+"#"+c.name]; len(hist) > 0 {
			spark = sparklineF(hist, sparkW)
		}
	}
	writeRes(&b, c.cpu, c.limCPU, c.reqCPU, c.cpuPct, true, spark, barW)
	b.WriteString("  MEM ")
	writeRes(&b, c.mem, c.limMem, c.reqMem, c.memPct, false, "", barW)
	return b.String()
}

// rightFrame envuelve las líneas del panel derecho con borde y foco.
func (m Model) rightFrame(lines []string, width, height int) string {
	borderColor := muted
	if m.focus == focusNodes {
		borderColor = accent
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(width-2).
		Height(height-2).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

// renderRightPods dibuja el blade derecho: pods o contenedores.
func (m Model) renderRightPods(width, height int) string {
	if m.rightMode == rightContainers {
		return m.renderRightContainers(width, height)
	}
	pods := m.rightPods()
	offset, visible := m.rightWindow(height)
	inner := width - 4
	if inner < 10 {
		inner = 10
	}
	showSpark := inner >= 90
	showNet := m.demo || m.promURL != ""
	nameW := inner - 2 - podTailWidth(showSpark, showNet)
	if nameW < 8 {
		nameW = 8
	}
	title := styleSideTitle.Render(fmt.Sprintf("PODS · %s · %d", m.rightNS, len(pods)))
	if m.promErr != nil {
		title += " " + styleError.Render("PROM ✖")
	}
	lines := []string{title, ansi.Truncate(podRowHeader(nameW, showSpark, showNet), inner, "")}
	if len(pods) == 0 {
		lines = append(lines, styleMuted.Render("(no pods in this namespace)"))
	}
	end := offset + visible
	if end > len(pods) {
		end = len(pods)
	}
	for i := offset; i < end; i++ {
		p := pods[i]
		cell := podNetCell{show: showNet}
		if rate, ok := m.promNet[m.rightNS+"/"+p.name]; ok {
			cell.ok, cell.rx, cell.tx = true, rate.Rx, rate.Tx
		}
		row := ansi.Truncate(m.renderPodRow(p, nameW, showSpark, cell), inner, "")
		if i == m.rightCursor {
			row = highlightRow(row, inner, m.focus == focusNodes)
		} else if isDeadPod(p.status) {
			row = deadRow(row, inner)
		}
		lines = append(lines, row)
	}
	for len(lines) < visible+2 {
		lines = append(lines, "")
	}
	lines = append(lines, styleMuted.Render("↵ containers · l logs · D describe · esc nodes"))
	borderColor := muted
	if m.focus == focusNodes {
		borderColor = accent
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(width-2).
		Height(height-2).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

// topEntry es un pod con su namespace para el blade TOP.
type topEntry struct {
	ns  string
	pod dashPod
}

// topPods aplana todos los pods, filtra y ordena por uso (CPU o MEM).
func (m Model) topPods() []topEntry {
	if m.dashPods == nil {
		return nil
	}
	nss := make([]string, 0, len(m.dashPods))
	for ns := range m.dashPods {
		nss = append(nss, ns)
	}
	sort.Strings(nss)
	q := strings.ToLower(m.filter)
	out := []topEntry{}
	for _, ns := range nss {
		for _, p := range m.dashPods[ns] {
			if q != "" && !strings.Contains(strings.ToLower(ns+"/"+p.name), q) {
				continue
			}
			out = append(out, topEntry{ns: ns, pod: p})
		}
	}
	byMem := m.topByMem
	sort.SliceStable(out, func(i, j int) bool {
		pi, pj := out[i].pod.cpuPct, out[j].pod.cpuPct
		if byMem {
			pi, pj = out[i].pod.memPct, out[j].pod.memPct
		}
		if (pi < 0) != (pj < 0) {
			return pj < 0 // conocidos primero
		}
		if pi != pj {
			return pi > pj
		}
		if out[i].ns != out[j].ns {
			return out[i].ns < out[j].ns
		}
		return out[i].pod.name < out[j].pod.name
	})
	return out
}

// topSelection devuelve ns y pod del TOP bajo el cursor.
func (m Model) topSelection() (string, string) {
	entries := m.topPods()
	if m.topCursor >= 0 && m.topCursor < len(entries) {
		return entries[m.topCursor].ns, entries[m.topCursor].pod.name
	}
	return "", ""
}

// topTailWidth calcula el ancho fijo de la fila TOP.
func topTailWidth() int {
	return 2 + podWUse + 1 + podWPct + 2 + podWUse + 1 + podWPct + 2 + 10
}

// renderTopRow dibuja una fila del TOP con barra de la métrica ordenada.
func (m Model) renderTopRow(e topEntry, nameW int) string {
	p := e.pod
	pct := p.cpuPct
	if m.topByMem {
		pct = p.memPct
	}
	tail := fmt.Sprintf("  %*s %s  %*s %s  %s",
		podWUse, fit(compactUse(p.cpu, p.cpuPct, true), podWUse), compactPct(p.cpuPct),
		podWUse, fit(compactUse(p.mem, p.memPct, false), podWUse), compactPct(p.memPct),
		usageBar(pct, 10))
	name := ansi.Truncate(e.ns+"/"+p.name, nameW, "…")
	return fmt.Sprintf("%s %-*s%s", statusIcon(p.status), nameW, name, tail)
}

// topRowHeader dibuja el encabezado del TOP.
func topRowHeader(nameW int, sortKey string) string {
	h := fmt.Sprintf("  %-*s  %*s %*s  %*s %*s  %-*s",
		nameW, "POD", podWUse, "CPU", podWPct, "%", podWUse, "MEM", podWPct, "%", 10, sortKey)
	return styleMuted.Render(h)
}

// renderTop dibuja el blade de pods ordenados por uso.
func (m Model) renderTop(width, height int) string {
	entries := m.topPods()
	offset, visible := m.rightWindow(height)
	inner := width - 4
	if inner < 10 {
		inner = 10
	}
	sortKey := "CPU"
	if m.topByMem {
		sortKey = "MEM"
	}
	nameW := inner - 2 - topTailWidth()
	if nameW < 8 {
		nameW = 8
	}
	title := styleSideTitle.Render(fmt.Sprintf("TOP · %d pods · by %s", len(entries), sortKey))
	lines := []string{title, ansi.Truncate(topRowHeader(nameW, sortKey), inner, "")}
	if len(entries) == 0 {
		lines = append(lines, styleMuted.Render("(no pods)"))
	}
	end := offset + visible
	if end > len(entries) {
		end = len(entries)
	}
	for i := offset; i < end; i++ {
		p := entries[i].pod
		row := ansi.Truncate(m.renderTopRow(entries[i], nameW), inner, "")
		if i == m.topCursor {
			row = highlightRow(row, inner, m.focus == focusNodes)
		} else if isDeadPod(p.status) {
			row = deadRow(row, inner)
		}
		lines = append(lines, row)
	}
	for len(lines) < visible+2 {
		lines = append(lines, "")
	}
	lines = append(lines, styleMuted.Render("↵ explorer · l logs · s sort · esc nodes"))
	return m.rightFrame(lines, width, height)
}

// renderNodesPanel dibuja los nodos con mini gráficas de uso.
func (m Model) renderNodesPanel(width, height int) string {
	offset, visible := m.nodeWindow(height)
	inner := width - 4
	if inner < 10 {
		inner = 10
	}
	title := styleSideTitle.Render(fmt.Sprintf("NODES · %d", len(m.panelNodes)))
	if m.panelLive {
		var dot lipgloss.Color
		if m.frame%2 == 0 {
			dot = accentSoft
		} else {
			dot = glow
		}
		title += " " + lipgloss.NewStyle().Foreground(dot).Bold(true).Render("● live")
	} else {
		title += " " + styleMuted.Render("○ n/a")
	}
	lines := []string{title}
	if len(m.panelNodes) == 0 {
		if m.loading {
			lines = append(lines, m.spinner.View()+styleMuted.Render("  loading nodes…"))
		} else {
			lines = append(lines, styleMuted.Render("(no nodes)"))
		}
	}
	end := offset + visible
	if end > len(m.panelNodes) {
		end = len(m.panelNodes)
	}
	for i := offset; i < end; i++ {
		n := m.panelNodes[i]
		lines = append(lines, m.renderNodeRow(n, inner, i)...)
	}
	for len(lines) < visible*2+1 {
		lines = append(lines, "")
	}
	borderColor := muted
	if m.focus == focusNodes {
		borderColor = accent
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(width-2).
		Height(height-2).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

// renderNodeRow dibuja las 2 líneas de un nodo con sus gráficas.
func (m Model) renderNodeRow(n k8s.NodeStat, inner, idx int) []string {
	status := "●"
	if !n.Ready {
		status = "✖"
	}
	head := fmt.Sprintf("■ %s  %s", truncate(n.Name, 18), styleMuted.Render(
		fmt.Sprintf("%s · %s · %s · %s", truncate(n.Roles, 14), n.Version, status, n.Age)))
	var metrics string
	if n.CPUUsage >= 0 && n.MemUsage >= 0 {
		cpuP := pct(n.CPUUsage, n.CPUCap)
		memP := pct(n.MemUsage, n.MemCap)
		metrics = fmt.Sprintf("CPU %s %3.0f%%  MEM %s %3.0f%%  PODS %d/%d  ↻ %d",
			usageBar(cpuP, 8), cpuP*100, usageBar(memP, 8), memP*100,
			n.PodsUsed, n.PodsCap, n.Restarts)
	} else {
		metrics = styleMuted.Render(fmt.Sprintf("CPU cap %s · MEM cap %s · PODS %d/%d · ↻ %d",
			k8s.FormatCores(n.CPUCap), k8s.FormatBytes(n.MemCap),
			n.PodsUsed, n.PodsCap, n.Restarts))
	}
	row1, row2 := ansi.Truncate(head, inner, ""), ansi.Truncate("  "+metrics, inner, "")
	if idx == m.nodeCursor && len(m.panelNodes) > 0 {
		row1 = highlightRow(row1, inner, m.focus == focusNodes)
		row2 = highlightRow(row2, inner, m.focus == focusNodes)
	}
	return []string{row1, row2}
}

// renderCards dibuja las tarjetas por namespace, paginadas por altura.
func (m Model) renderCards(width, height int) string {
	if m.loading && len(m.statsOrder) == 0 {
		msg := m.spinner.View() + styleMuted.Render("  Loading cluster state…")
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, msg)
	}
	if len(m.statsOrder) == 0 {
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center,
			styleMuted.Render("○  No data"))
	}
	g := m.panelGeometry()
	perRow := g.perRow
	maxRows := height / nsCardHeight
	if maxRows < 1 {
		maxRows = 1
	}
	shown := m.statsOrder
	if len(shown) > perRow*maxRows {
		shown = shown[:perRow*maxRows]
	}
	rows := []string{}
	for i := 0; i < len(shown); i += perRow {
		end := i + perRow
		if end > len(shown) {
			end = len(shown)
		}
		cards := []string{}
		for j := i; j < end; j++ {
			cards = append(cards, m.renderCard(j, shown[j], g.cardOuter))
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cards...))
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// renderCard dibuja una tarjeta de namespace de ancho outerW.
func (m Model) renderCard(idx int, ns string, outerW int) string {
	st := m.stats[ns]
	if st == nil {
		st = &nsStat{name: ns}
	}
	inner := outerW - 2
	cw := inner - 2 // ancho útil: el padding reduce la zona de texto
	title := styleCardTitle.Render(truncate(st.name, cw))

	var dot lipgloss.Color
	var icon string
	switch {
	case st.total == 0 || st.issues() == 0:
		dot = okColor
		icon = "●"
	case st.healthy() == 0:
		dot = danger
		icon = "✖"
	default:
		// Ámbar pulsante si hay incidencias parciales.
		if m.frame%2 == 0 {
			dot = warn
		} else {
			dot = danger
		}
		icon = "◐"
	}
	status := lipgloss.NewStyle().Foreground(dot).Bold(true).Render(icon) +
		fmt.Sprintf(" %d/%d ok", st.healthy(), st.total)
	ago := styleMuted.Render("◷ " + agoShort(m.lastRefresh))
	pad := cw - lipgloss.Width(status) - lipgloss.Width(ago)
	if pad < 1 {
		ago = ""
		pad = 1
	}
	statusLine := status + strings.Repeat(" ", pad) + ago

	sparkTxt := ansi.Truncate(sparkline(m.history[ns], 8)+
		fmt.Sprintf(" · %d restarts", st.restarts), cw, "")
	spark := styleMuted.Render(sparkTxt)

	var last string
	if st.issues() == 0 {
		last = styleCardFooterOK.Render("○ all ok")
	} else {
		shown := previewPods(st.pods)
		suffix := ""
		if st.issues() > 1 {
			suffix = fmt.Sprintf(" (+%d)", st.issues()-1)
		}
		txt := "✖ " + truncate(shown[0].name, cw-2-len(suffix)) + suffix
		last = styleCardFooterWarn.Render(txt)
	}

	content := strings.Join([]string{title, statusLine, spark, last}, "\n")
	border := muted
	if idx == m.cardCursor {
		if m.focus == focusCards {
			// Resplandor animado en la tarjeta seleccionada.
			border = logoCycle[m.frame%len(logoCycle)]
		} else {
			border = accentSoft
		}
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Width(inner).
		Padding(0, 1).
		MarginRight(2).
		Render(content)
}
