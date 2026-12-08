package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"kube-cmd-v3/internal/k8s"
)

// usageBar dibuja una barra de uso coloreada por porcentaje.
func usageBar(pct float64, width int) string {
	if width < 1 {
		width = 1
	}
	if pct < 0 {
		pct = 0
	}
	filled := int(pct*float64(width) + 0.5)
	if filled > width {
		filled = width
	}
	var color lipgloss.Color
	switch {
	case pct < 0.6:
		color = okColor
	case pct < 0.85:
		color = warn
	default:
		color = danger
	}
	bar := strings.Repeat("▓", filled) + strings.Repeat("░", width-filled)
	return lipgloss.NewStyle().Foreground(color).Render(bar)
}

var (
	styleClusterTitle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(accent).
				Padding(0, 1)

	styleNodeName = lipgloss.NewStyle().
			Bold(true).
			Foreground(fg)

	styleMetricLabel = lipgloss.NewStyle().
				Foreground(muted).
				Width(5)
)

// renderCluster dibuja el resumen del clúster con métricas.
func (m Model) renderCluster() string {
	w := m.width - 6
	if w < 40 {
		w = 40
	}
	if m.loading && m.cluster == nil {
		msg := m.spinner.View() + styleMuted.Render("  Measuring cluster…")
		return lipgloss.Place(w, 10, lipgloss.Center, lipgloss.Center, msg)
	}
	d := m.cluster
	if d == nil {
		return lipgloss.Place(w, 10, lipgloss.Center, lipgloss.Center,
			styleMuted.Render("○  No cluster data"))
	}

	ctxName := "demo"
	if m.client != nil && !m.demo {
		ctxName = m.client.ContextName
	}
	header := styleClusterTitle.Render(" ◉ CLUSTER ") + "  " +
		styleMuted.Render(fmt.Sprintf("%s · ⎇ %s · %d nodes · %d ns · %d pods (%d ok)",
			d.Version, ctxName, len(d.Nodes), d.Namespaces, d.PodsTotal, d.PodsRunning))

	var cpuCap, cpuUse, memCap, memUse int64
	var podsCap int64
	for _, n := range d.Nodes {
		cpuCap += n.CPUCap
		memCap += n.MemCap
		podsCap += n.PodsCap
		if n.CPUUsage >= 0 {
			cpuUse += n.CPUUsage
		}
		if n.MemUsage >= 0 {
			memUse += n.MemUsage
		}
	}
	barW := w - 34
	if barW > 30 {
		barW = 30
	}
	if barW < 10 {
		barW = 10
	}
	cpuVal, memVal := "cap "+k8s.FormatCores(cpuCap), "cap "+k8s.FormatBytes(memCap)
	if d.MetricsLive {
		cpuVal = k8s.FormatCores(cpuUse) + "/" + k8s.FormatCores(cpuCap)
		memVal = k8s.FormatBytes(memUse) + "/" + k8s.FormatBytes(memCap)
	}
	totals := []string{
		totalLine("CPU", cpuVal, pct(cpuUse, cpuCap), barW, d.MetricsLive),
		totalLine("MEM", memVal, pct(memUse, memCap), barW, d.MetricsLive),
		podsTotalLine(d.PodsTotal, d.PodsRunning, podsCap),
	}

	lines := []string{header, "", strings.Join(totals, "\n")}
	if !d.MetricsLive {
		lines = append(lines, "", styleCardFooterWarn.Render("⚠ no metrics-server: live usage unavailable · on microk8s: microk8s enable metrics-server"))
	}
	for _, n := range d.Nodes {
		lines = append(lines, "", m.renderNode(n, w, barW))
	}
	return strings.Join(lines, "\n")
}

func pct(used, cap int64) float64 {
	if cap <= 0 {
		return 0
	}
	return float64(used) / float64(cap)
}

func totalLine(label, val string, p float64, barW int, live bool) string {
	left := styleMetricLabel.Render(label) + " " + styleContext.Render(val)
	if !live {
		return left + "  " + styleMuted.Render("n/a live")
	}
	return fmt.Sprintf("%s  %3.0f%%  %s", left, p*100, usageBar(p, barW))
}

func podsTotalLine(total, running int, cap int64) string {
	return styleMetricLabel.Render("PODS") + " " +
		styleContext.Render(fmt.Sprintf("%d/%d", total, cap)) +
		styleMuted.Render(fmt.Sprintf("  ·  %d running", running))
}

func (m Model) renderNode(n k8s.NodeStat, w, barW int) string {
	_ = w
	status := "● Ready"
	if !n.Ready {
		status = "✖ NotReady"
	}
	head := styleNodeName.Render("■ "+n.Name) + "  " +
		styleMuted.Render(fmt.Sprintf("%s · %s · %s · %s", n.Roles, n.Version, status, n.Age))
	cpuVal, memVal := "cap "+k8s.FormatCores(n.CPUCap), "cap "+k8s.FormatBytes(n.MemCap)
	if n.CPUUsage >= 0 {
		cpuVal = k8s.FormatCores(n.CPUUsage) + "/" + k8s.FormatCores(n.CPUCap)
	}
	if n.MemUsage >= 0 {
		memVal = k8s.FormatBytes(n.MemUsage) + "/" + k8s.FormatBytes(n.MemCap)
	}
	cpu := nodeMetric("CPU", cpuVal, pct(n.CPUUsage, n.CPUCap), barW, n.CPUUsage >= 0)
	mem := nodeMetric("MEM", memVal, pct(n.MemUsage, n.MemCap), barW, n.MemUsage >= 0)
	foot := styleMuted.Render(fmt.Sprintf("PODS %d/%d  ·  ↻ %d restarts  ·  ephemeral %s",
		n.PodsUsed, n.PodsCap, n.Restarts, k8s.FormatBytes(n.EphemCap)))
	return head + "\n  " + cpu + "\n  " + mem + "\n  " + foot
}

func nodeMetric(label, val string, p float64, barW int, known bool) string {
	left := styleMetricLabel.Render(label) + " " + val
	if !known {
		return left + "  " + styleMuted.Render("n/a")
	}
	return fmt.Sprintf("%s  %3.0f%%  %s", left, p*100, usageBar(p, barW))
}
