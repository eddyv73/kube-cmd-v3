package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"

	"kube-cmd-v3/internal/k8s"
)

// beautyView muestra el describe elegante de un pod (solo lectura).
type beautyView struct {
	ns   string
	name string
	vp   viewport.Model
}

// renderBeautyContent compone el describe elegante: héroe + secciones.
func renderBeautyContent(pod *corev1.Pod, events []k8s.EventBrief, width int) string {
	status := string(pod.Status.Phase)
	if pod.DeletionTimestamp != nil {
		status = "Terminating"
	}
	var badge lipgloss.Color
	switch status {
	case "Running":
		badge = okColor
	case "Pending", "Terminating":
		badge = warn
	default:
		badge = danger
	}
	name := styleDetailTitle.Render(fmt.Sprintf(" ⬢ %s ", truncate(pod.Name, width-16)))
	tag := lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(badge).
		Bold(true).Padding(0, 1).Render("● " + status)
	gap := width - lipgloss.Width(name) - lipgloss.Width(tag) - 2
	if gap < 2 {
		gap = 2
	}
	hero := name + strings.Repeat(" ", gap) + tag
	created := pod.CreationTimestamp.Time.Format("2006-01-02 15:04")
	if pod.CreationTimestamp.IsZero() {
		created = "—"
	}
	meta := styleMuted.Render(fmt.Sprintf("%s · %s · %s · created %s · ↻ %d",
		pod.Namespace, pod.Spec.NodeName, pod.Status.PodIP, created, k8s.PodRestarts(pod)))

	lines := []string{hero, meta, ""}
	items := append(buildPodItems(pod), eventItems(events)...)
	for _, it := range items {
		if it.section {
			bar := it.label + " "
			bar += strings.Repeat("─", max(0, width-len(it.label)-1))
			lines = append(lines, "", styleExpSection.Render(bar))
			continue
		}
		lines = append(lines, "  "+truncate(it.label, width-4))
	}
	return strings.Join(lines, "\n")
}

// openBeautyFromTable abre el describe elegante desde pods o deploys.
func (m Model) openBeautyFromTable() (tea.Model, tea.Cmd) {
	t := m.tables[m.tab]
	row := t.SelectedRow()
	if row == nil || len(row) == 0 {
		return m, nil
	}
	kind := tabList[m.tab].kind
	if kind != k8s.KindPods && kind != k8s.KindDeployments {
		return m, nil
	}
	name := row[0]
	ns := m.namespace
	if m.namespace == "" && len(row) > 1 {
		ns = row[1]
	}
	m.loading = true
	if kind == k8s.KindDeployments {
		return m, deployPodsCmd(ns, name, true, m.demo, m.client)
	}
	return m, podBeautyCmd(ns, name, m.demo, m.client)
}

// handleBeautyKey procesa teclas en el describe elegante.
func (m Model) handleBeautyKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "esc" {
		m.beauty = nil
		return m, nil
	}
	vp, cmd := m.beauty.vp.Update(msg)
	m.beauty.vp = vp
	return m, cmd
}

// renderBeauty dibuja el describe elegante a pantalla completa.
func (m Model) renderBeauty() string {
	vp := m.beauty.vp
	panel := stylePanel.Width(m.detailWidth() + 4).Render(vp.View())
	footer := styleMuted.Render("  ↑↓ scroll · esc back")
	h := m.height - 14
	if h < 3 {
		h = 3
	}
	return lipgloss.Place(m.width-6, h+vp.Height, lipgloss.Center, lipgloss.Top,
		lipgloss.JoinVertical(lipgloss.Left, panel, "", footer))
}
