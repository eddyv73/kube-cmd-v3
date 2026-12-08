package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"kube-cmd-v3/internal/k8s"
)

// menuAction identifica la acción elegida del menú.
type menuAction int

const (
	actNone menuAction = iota
	actExplorer
	actLogs
	actBeauty
	actRestartPod
	actRollout
	actSetImage
)

type menuItem struct {
	action menuAction
	label  string
	danger bool
}

// ctxMenu es el menú contextual de un pod.
type ctxMenu struct {
	ns     string
	pod    string
	deploy string
	cursor int
	items  []menuItem
}

// menuRow es una fila renderizable del menú.
type menuRow struct {
	action menuAction
	text   string
	num    int
	sep    bool
	danger bool
}

// confirmDialog pide confirmación para acciones destructivas.
type confirmDialog struct {
	title     string
	message   string
	action    menuAction
	ns        string
	pod       string
	deploy    string
	container string
	image     string
}

type (
	menuMsg struct {
		ns     string
		pod    string
		deploy string
	}
	resultMsg struct {
		label string
		err   error
	}
)

// menuW es el ancho total del menú (con borde).
const menuW = 42

// openMenuCmd resuelve el deployment dueño y abre el menú.
func openMenuCmd(ns, pod string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		deploy := ""
		if demo || c == nil {
			deploy = guessDeployFromPod(pod)
		} else if kind, name, err := c.PodOwnerChain(ns, pod); err == nil && kind == "Deployment" {
			deploy = name
		}
		return menuMsg{ns: ns, pod: pod, deploy: deploy}
	}
}

// guessDeployFromPod deduce el deployment por nombre (solo demo).
func guessDeployFromPod(pod string) string {
	parts := strings.Split(pod, "-")
	if len(parts) < 3 {
		return ""
	}
	return strings.Join(parts[:len(parts)-2], "-")
}

// execMenuCmd ejecuta una acción destructiva.
func execMenuCmd(action menuAction, ns, pod, deploy, container, image string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		label := ""
		if demo || c == nil {
			switch action {
			case actRestartPod:
				label = fmt.Sprintf("(demo) pod %s/%s restarted", ns, pod)
			case actRollout:
				label = fmt.Sprintf("(demo) rollout restart of %s/%s", ns, deploy)
			case actSetImage:
				label = fmt.Sprintf("(demo) image of %s in %s/%s to %s", container, ns, deploy, image)
			}
			return resultMsg{label: label}
		}
		var err error
		switch action {
		case actRestartPod:
			err = c.RestartPod(ns, pod)
			label = fmt.Sprintf("pod %s/%s restarted", ns, pod)
		case actRollout:
			err = c.RolloutRestart(ns, deploy)
			label = fmt.Sprintf("rollout restart of %s/%s", ns, deploy)
		case actSetImage:
			err = c.SetImage(ns, deploy, container, image)
			label = fmt.Sprintf("image of %s in %s/%s to %s", container, ns, deploy, image)
		default:
			return resultMsg{label: "", err: fmt.Errorf("unknown action")}
		}
		return resultMsg{label: label, err: err}
	}
}

// buildMenuItems construye los items según haya deployment dueño.
// Sin pod (modo deployment) ofrece logs/describe del deploy más rollout.
func buildMenuItems(pod, deploy string) []menuItem {
	if pod == "" {
		return []menuItem{
			{action: actLogs, label: "☰ View deploy logs"},
			{action: actBeauty, label: "✦ Deploy describe"},
			{action: actRollout, label: "🚀 Rollout " + deploy, danger: true},
		}
	}
	items := []menuItem{
		{action: actExplorer, label: "⬢ Open explorer"},
		{action: actLogs, label: "☰ View logs"},
		{action: actBeauty, label: "✦ Fancy describe"},
		{action: actRestartPod, label: "⟳ Restart pod", danger: true},
	}
	if deploy != "" {
		items = append(items,
			menuItem{action: actRollout, label: "🚀 Rollout " + deploy, danger: true},
		)
	}
	return items
}

// rows aplana título, items (con separador) e hint para render y mouse.
func (v *ctxMenu) rows() []menuRow {
	rows := []menuRow{}
	n := 0
	sepDone := false
	for _, it := range v.items {
		if it.danger && !sepDone {
			rows = append(rows, menuRow{sep: true})
			sepDone = true
		}
		n++
		rows = append(rows, menuRow{text: fmt.Sprintf("%d %s", n, it.label), action: it.action, num: n, danger: it.danger})
	}
	return rows
}

// menuGeometry calcula la posición centrada del menú.
func (m Model) menuGeometry() (x0, y0, w, h int) {
	rows := 0
	if m.menu != nil {
		rows = len(m.menu.rows())
	}
	h = rows + 4 // título + hint + bordes
	w = menuW
	x0 = (m.width - w) / 2
	if x0 < 0 {
		x0 = 0
	}
	y0 = (m.height - h) / 2
	if y0 < 0 {
		y0 = 0
	}
	return x0, y0, w, h
}

// renderMenu dibuja el modal centrado.
func (m Model) renderMenu() string {
	v := m.menu
	inner := menuW - 4
	title := ansi.Truncate(styleCardTitle.Render("⬢ "+v.pod)+" "+styleMuted.Render(v.ns), inner, "")
	lines := []string{title}
	sel := 0
	for _, r := range v.rows() {
		if r.sep {
			lines = append(lines, styleMuted.Render(strings.Repeat("─", inner)))
			continue
		}
		label := ansi.Truncate(r.text, inner, "")
		if sel == v.cursor {
			label = highlightRow(label, inner, true)
		} else if r.danger {
			label = styleError.Render(label)
		}
		lines = append(lines, label)
		sel++
	}
	lines = append(lines, styleMuted.Render("↑↓ num ↵ esc"))
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accent).
		Width(menuW-2).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
	x0, y0, _, _ := m.menuGeometry()
	padded := []string{}
	for _, ln := range strings.Split(box, "\n") {
		padded = append(padded, strings.Repeat(" ", x0)+ln)
	}
	return strings.Repeat("\n", y0) + strings.Join(padded, "\n")
}

// renderConfirm dibuja el diálogo de confirmación centrado.
func (m Model) renderConfirm() string {
	c := m.confirm
	w := 58
	inner := w - 4
	title := styleError.Render("⚠ " + c.title)
	lines := []string{title, ""}
	for _, chunk := range wrap(c.message, inner) {
		lines = append(lines, chunk)
	}
	lines = append(lines, "",
		styleHelpKey.Render("[y]es confirm")+"    "+styleHelpDesc.Render("[n]o back"))
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(danger).
		Width(w-2).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
	H := len(lines) + 2
	x0 := (m.width - w) / 2
	if x0 < 0 {
		x0 = 0
	}
	y0 := (m.height - H) / 2
	if y0 < 0 {
		y0 = 0
	}
	padded := []string{}
	for _, ln := range strings.Split(box, "\n") {
		padded = append(padded, strings.Repeat(" ", x0)+ln)
	}
	return strings.Repeat("\n", y0) + strings.Join(padded, "\n")
}

// openMenuFromTable abre el menú desde la fila elegida (pods o deployments).
func (m Model) openMenuFromTable() (tea.Model, tea.Cmd) {
	kind := tabList[m.tab].kind
	if kind != k8s.KindPods && kind != k8s.KindDeployments {
		return m, nil
	}
	t := m.tables[m.tab]
	row := t.SelectedRow()
	if row == nil || len(row) == 0 {
		return m, nil
	}
	name := row[0]
	ns := m.namespace
	if m.namespace == "" && len(row) > 1 {
		ns = row[1]
	}
	m.loading = true
	if kind == k8s.KindDeployments {
		return m, openDeployMenuCmd(ns, name)
	}
	return m, openMenuCmd(ns, name, m.demo, m.client)
}

// runMenuAction ejecuta la acción elegida del menú.
func (m Model) runMenuAction(a menuAction) (tea.Model, tea.Cmd) {
	v := m.menu
	switch a {
	case actExplorer:
		m.menu = nil
		return m.openPodExplorer(v.ns, v.pod)
	case actLogs:
		m.menu = nil
		m.loading = true
		if v.pod == "" {
			return m, deployPodsCmd(v.ns, v.deploy, false, m.demo, m.client)
		}
		return m, podLogCmd(v.ns, v.pod, "", nil, "", m.demo, m.client)
	case actBeauty:
		m.menu = nil
		m.loading = true
		if v.pod == "" {
			return m, deployPodsCmd(v.ns, v.deploy, true, m.demo, m.client)
		}
		return m, podBeautyCmd(v.ns, v.pod, m.demo, m.client)
	case actRestartPod:
		managed := "orphan pod: will NOT be recreated"
		if v.deploy != "" {
			managed = "managed by Deployment/" + v.deploy + ": will recreate itself"
		}
		m.confirm = &confirmDialog{
			title: "Restart pod", action: a,
			ns: v.ns, pod: v.pod, deploy: v.deploy,
			message: fmt.Sprintf("Delete %s/%s? %s.", v.ns, v.pod, managed),
		}
		return m, nil
	case actRollout:
		m.confirm = &confirmDialog{
			title: "Rollout restart", action: a,
			ns: v.ns, pod: v.pod, deploy: v.deploy,
			message: fmt.Sprintf("Restart Deployment/%s in %s? Its pods will be recreated.", v.deploy, v.ns),
		}
		return m, nil
	}
	return m, nil
}

// handleMenuKey procesa teclas en el menú contextual.
func (m Model) handleMenuKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	v := m.menu
	switch key {
	case "esc":
		m.menu = nil
		return m, nil
	case "up", "k":
		v.cursor--
	case "down", "j":
		v.cursor++
	case "enter":
		if v.cursor >= 0 && v.cursor < len(v.items) {
			return m.runMenuAction(v.items[v.cursor].action)
		}
		return m, nil
	default:
		if len(key) == 1 && key[0] >= '1' && key[0] <= '9' {
			if idx := int(key[0] - '1'); idx < len(v.items) {
				return m.runMenuAction(v.items[idx].action)
			}
		}
		return m, nil
	}
	if v.cursor < 0 {
		v.cursor = 0
	}
	if v.cursor >= len(v.items) {
		v.cursor = len(v.items) - 1
	}
	return m, nil
}

// handleConfirmKey procesa teclas en el diálogo de confirmación.
func (m Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "s", "S", "y", "Y":
		c := m.confirm
		m.loading = true
		return m, execMenuCmd(c.action, c.ns, c.pod, c.deploy, c.container, c.image, m.demo, m.client)
	case "n", "N", "esc":
		m.confirm = nil
		return m, nil
	}
	return m, nil
}

// clickMenu resuelve clics dentro del menú (un clic ejecuta).
func (m Model) clickMenu(x, y int) (tea.Model, tea.Cmd) {
	x0, y0, w, _ := m.menuGeometry()
	if x < x0 || x >= x0+w {
		return m, nil
	}
	rel := y - (y0 + 2) // borde + título
	if rel < 0 {
		return m, nil
	}
	sel := 0
	for _, r := range m.menu.rows() {
		if rel == 0 {
			if r.action == actNone {
				return m, nil
			}
			return m.runMenuAction(m.menu.items[sel].action)
		}
		if r.action != actNone {
			sel++
		}
		rel--
	}
	return m, nil
}

// openPodMenu abre el menú para un pod (resuelve su deployment dueño).
func (m *Model) openPodMenu(ns, pod string) tea.Cmd {
	m.loading = true
	return openMenuCmd(ns, pod, m.demo, m.client)
}

// openDeployMenu abre el menú para un deployment (sin pod concreto).
func (m *Model) openDeployMenu(ns, deploy string) tea.Cmd {
	m.loading = true
	return openDeployMenuCmd(ns, deploy)
}

// openDeployMenuCmd abre el menú en modo deployment (sin resolver dueño).
func openDeployMenuCmd(ns, deploy string) tea.Cmd {
	return func() tea.Msg {
		return menuMsg{ns: ns, pod: "", deploy: deploy}
	}
}

// clamp mantiene el cursor dentro de los items.
func (v *ctxMenu) clamp() {
	if v.cursor < 0 {
		v.cursor = 0
	}
	if v.cursor >= len(v.items) {
		v.cursor = len(v.items) - 1
	}
}
