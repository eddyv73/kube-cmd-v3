package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"kube-cmd-v3/internal/k8s"
)

// render es el punto de entrada de la vista.
func (m Model) render() string {
	if !m.ready {
		return styleMuted.Render("  ☸ iniciando kube-cmd…")
	}
	if !m.connected() {
		return m.renderError()
	}
	if m.imgInput != nil {
		return m.renderImgInput()
	}
	if m.confirm != nil {
		return m.renderConfirm()
	}
	if m.menu != nil {
		return m.renderMenu()
	}
	if m.detail != nil {
		return styleApp.Render(m.renderDetail())
	}
	if m.log != nil {
		return styleApp.Render(m.renderLog())
	}
	if m.beauty != nil {
		return styleApp.Render(m.renderBeauty())
	}
	if m.podExp != nil {
		return styleApp.Render(m.renderExplorer())
	}
	if m.flow != nil {
		return styleApp.Render(m.renderFlow())
	}
	if m.net != nil {
		return styleApp.Render(m.renderNet())
	}
	if m.deployView != nil {
		return styleApp.Render(m.renderDeploy())
	}
	if m.nsDash != nil {
		return styleApp.Render(m.renderNsDash())
	}
	if m.view == viewPanel {
		return styleApp.Render(m.renderPanel())
	}
	body := lipgloss.JoinVertical(lipgloss.Left,
		m.renderHeader(),
		"",
		m.renderTabs(),
		"",
		m.renderBody(),
		"",
		m.renderStatus(),
		m.renderHelp(),
	)
	return styleApp.Render(body)
}

func (m Model) renderHeader() string {
	logoColor := logoCycle[m.frame%len(logoCycle)]
	logo := styleLogo.Foreground(logoColor).Render("☸")
	title := styleTitle.Render(" KUBE-CMD")

	left := logo + title
	if m.demo {
		left += "  " + styleDemo.Render("DEMO MODE")
	}

	ns := m.namespace
	if ns == "" {
		ns = "all"
	}
	ctxName := "demo"
	if m.client != nil && !m.demo {
		ctxName = m.client.ContextName
	}
	right := styleMuted.Render("⎇ ") + styleContext.Render(ctxName) +
		styleMuted.Render("  ·  ns: ") + styleContext.Render(ns) +
		styleMuted.Render("  ·  "+m.now.Format("15:04:05"))

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right) - 6
	if gap < 2 {
		gap = 2
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m Model) renderTabs() string {
	tabs := make([]string, 0, len(tabList))
	for i := range tabList {
		label := tabLabel(i)
		if tabID(i) == m.tab {
			tabs = append(tabs, styleTabActive.Render(label))
		} else {
			tabs = append(tabs, styleTabInactive.Render(label))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

func (m Model) renderBody() string {
	if m.tab == tabCluster {
		return m.renderCluster()
	}
	if m.firstLoad && m.loading {
		h := m.height - 12
		if h < 5 {
			h = 5
		}
		msg := m.spinner.View() + styleMuted.Render("  Connecting to cluster…")
		if m.demo {
			msg = m.spinner.View() + styleMuted.Render("  Loading sample data…")
		}
		return lipgloss.Place(m.width-6, h, lipgloss.Center, lipgloss.Center, msg)
	}
	t := m.tables[m.tab]
	if len(t.Rows()) == 0 && !m.loading {
		h := m.height - 12
		if h < 5 {
			h = 5
		}
		return lipgloss.Place(m.width-6, h, lipgloss.Center, lipgloss.Center,
			styleMuted.Render("○  No resources in this namespace"))
	}
	return t.View()
}

func (m Model) renderStatus() string {
	var left string
	hint := styleMuted.Render("↵ detail")
	if m.view == viewPanel {
		hint = styleMuted.Render("t tables")
	}
	if m.loading {
		left = m.spinner.View() + styleMuted.Render("  updating…")
	} else if m.fetchErr != nil {
		left = styleError.Render("✖ ") + styleMuted.Render("refresh failed")
	} else if m.view == viewPanel {
		ago := time.Since(m.lastRefresh).Round(time.Second)
		pods, healthy := 0, 0
		for _, st := range m.stats {
			pods += st.total
			healthy += st.healthy()
		}
		left = styleMuted.Render("● updated ") +
			styleContext.Render(ago.String()+" ago") +
			styleMuted.Render("  ·  ") +
			styleContext.Render(itoa(len(m.statsOrder))+" ns") +
			styleMuted.Render("  ·  ") +
			styleContext.Render(itoa(pods)+" pods ("+itoa(healthy)+" ok)")
	} else {
		ago := time.Since(m.lastRefresh).Round(time.Second)
		n := len(m.tables[m.tab].Rows())
		left = styleMuted.Render("● updated ") +
			styleContext.Render(ago.String()+" ago") +
			styleMuted.Render("  ·  "+itoa(n)+" resources")
	}
	if m.statusOK != "" {
		left = styleOK.Render("✔ " + m.statusOK)
	}
	if m.statusMsg != "" {
		left = styleError.Render("✖ " + m.statusMsg)
	}
	if m.view == viewPanel && (m.filtering || m.filter != "") {
		badge := "filter: " + m.filter
		if m.filtering {
			badge += "▊"
		}
		n := 0
		for _, it := range m.sideItems() {
			if it.pod != "" {
				n++
			}
		}
		badge += " (" + itoa(n) + ")"
		left = styleHelpKey.Render("🔍 "+badge) + "  " + left
	}
	if m.view == viewTable && (m.tabFiltering || m.tabFilter != "") {
		badge := "filter: " + m.tabFilter
		if m.tabFiltering {
			badge += "▊"
		}
		badge += " (" + itoa(len(m.tables[m.tab].Rows())) + ")"
		left = styleHelpKey.Render("🔍 "+badge) + "  " + left
	}
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(hint) - 8
	if gap < 2 {
		gap = 2
	}
	return styleStatusBar.Render(left + strings.Repeat(" ", gap) + hint)
}

func (m Model) renderHelp() string {
	if m.imgInput != nil {
		return m.helpLine([][2]string{
			{"type", "image"},
			{"↵", "confirm"},
			{"esc", "back"},
			{"q", "quit"},
		})
	}
	if m.confirm != nil {
		return m.helpLine([][2]string{
			{"y", "confirm"},
			{"n", "back"},
			{"q", "quit"},
		})
	}
	if m.menu != nil {
		return m.helpLine([][2]string{
			{"↑↓", "move"},
			{"1-9/↵", "run"},
			{"esc", "close"},
			{"q", "quit"},
		})
	}
	if m.detail != nil || m.beauty != nil {
		return m.helpLine([][2]string{
			{"↑↓", "scroll"},
			{"esc", "back"},
			{"q", "quit"},
		})
	}
	if m.log != nil {
		keys := [][2]string{
			{"f", "follow"},
			{"↑↓", "read"},
		}
		if len(m.log.containers) > 1 {
			keys = append(keys, [2]string{"c", "container"})
		}
		if len(m.log.pods) > 1 {
			keys = append(keys, [2]string{"n", "pod"})
		}
		keys = append(keys, [2]string{"esc", "back"}, [2]string{"q", "quit"})
		return m.helpLine(keys)
	}
	if m.podExp != nil {
		return m.helpLine([][2]string{
			{"↑↓", "move"},
			{"↵", "open"},
			{"l", "logs"},
			{"r", "reload"},
			{"esc", "back"},
			{"q", "quit"},
		})
	}
	if m.flow != nil {
		return m.helpLine([][2]string{
			{"↑↓", "service"},
			{"↵", "open deploy"},
			{"N", "network"},
			{"t", "table"},
			{"r", "refresh"},
			{"esc", "back"},
			{"q", "quit"},
		})
	}
	if m.net != nil {
		return m.helpLine([][2]string{
			{"↑↓", "service"},
			{"↵", "describe"},
			{"t", "table"},
			{"r", "refresh"},
			{"esc", "back"},
			{"q", "quit"},
		})
	}
	if m.deployView != nil {
		return m.helpLine([][2]string{
			{"↑↓", "move"},
			{"↵", "explorer"},
			{"D", "describe"},
			{"l", "logs"},
			{"x", "menu"},
			{"esc", "back"},
			{"q", "quit"},
		})
	}
	if m.nsDash != nil {
		return m.helpLine([][2]string{
			{"↑↓←→", "move"},
			{"↵", "open"},
			{"+/-", "replicas"},
			{"R", "rollout"},
			{"i", "image"},
			{"f", "flow"},
			{"N", "network"},
			{"t", "table"},
			{"x", "menu"},
			{"r", "refresh"},
			{"esc", "back"},
			{"q", "quit"},
		})
	}
	if m.view == viewPanel {
		if m.focus == focusCards {
			return m.helpLine([][2]string{
				{"←→", "card"},
				{"o", "open ns"},
				{"N", "network"},
				{"tab", "list"},
				{"t", "tables"},
				{"r", "refresh"},
				{"q", "quit"},
			})
		}
		if m.focus == focusNodes {
			if m.rightMode == rightTop {
				return m.helpLine([][2]string{
					{"↑↓", "pod"},
					{"↵", "explorer"},
					{"l", "logs"},
					{"D", "describe"},
					{"x", "menu"},
					{"s", "sort"},
					{"esc", "nodes"},
					{"q", "quit"},
				})
			}
			if m.rightMode == rightContainers {
				return m.helpLine([][2]string{
					{"↑↓", "container"},
					{"↵", "explorer"},
					{"l", "logs"},
					{"x", "menu"},
					{"T", "top"},
					{"o", "deploys"},
					{"N", "network"},
					{"/", "filter"},
					{"esc", "pods"},
					{"q", "quit"},
				})
			}
			if m.rightMode == rightPods {
				return m.helpLine([][2]string{
					{"↑↓", "pod"},
					{"↵", "containers"},
					{"l", "logs"},
					{"D", "describe"},
					{"x", "menu"},
					{"T", "top"},
					{"o", "deploys"},
					{"N", "network"},
					{"/", "filter"},
					{"esc", "nodes"},
					{"q", "quit"},
				})
			}
			return m.helpLine([][2]string{
				{"↑↓", "move"},
				{"↵", "describe"},
				{"T", "top"},
				{"tab", "cards"},
				{"t", "tables"},
				{"r", "refresh"},
				{"q", "quit"},
			})
		}
		return m.helpLine([][2]string{
			{"↑↓", "move"},
			{"↵", "pods right"},
			{"o", "deploys"},
			{"N", "network"},
			{"l", "logs"},
			{"x", "menu"},
			{"T", "top"},
			{"←→", "fold"},
			{"tab", "nodes"},
			{"t", "tables"},
			{"n/P", "next/prev ns"},
			{"/", "filter"},
			{"r", "refresh"},
			{"🖱", "click/wheel"},
			{"shift+click", "back"},
			{"q", "quit"},
		})
	}
	keys := [][2]string{
		{"1-6", "tabs"},
		{"↑↓/jk", "move"},
		{"↵", "detail"},
		{"l", "logs"},
		{"D", "describe"},
		{"x", "menu"},
		{"/", "filter"},
	}
	if m.tab == tabDeployments {
		keys = append(keys,
			[2]string{"+/-", "replicas"},
			[2]string{"R", "rollout"},
			[2]string{"i", "image"},
		)
	}
	keys = append(keys,
		[2]string{"n", "namespace"},
		[2]string{"t", "dash"},
		[2]string{"r", "refresh"},
		[2]string{"d", "demo"},
		[2]string{"🖱", "click/wheel"},
		[2]string{"q", "quit"},
	)
	return m.helpLine(keys)
}

func (m Model) helpLine(keys [][2]string) string {
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, styleHelpKey.Render(k[0])+" "+styleHelpDesc.Render(k[1]))
	}
	line := "  " + strings.Join(parts, "   ")
	maxW := m.width - 4
	if maxW < 20 {
		maxW = 20
	}
	if len(keys) > 3 && lipgloss.Width(line) > maxW {
		line = "  " + parts[0] + "   " +
			styleHelpDesc.Render("…+"+itoa(len(parts)-2)) + "   " + parts[len(parts)-1]
	}
	return line
}

func (m Model) renderDetail() string {
	vp := m.detail.vp
	panel := stylePanel.Width(m.detailWidth() + 4).Render(vp.View())
	footer := styleMuted.Render("  esc or ↵ to go back")
	h := m.height - 14
	if h < 3 {
		h = 3
	}
	_ = footer
	return lipgloss.Place(m.width-6, h+vp.Height, lipgloss.Center, lipgloss.Top,
		lipgloss.JoinVertical(lipgloss.Left, panel, "", footer))
}

// renderDetailContent da formato al detalle, con o sin secciones.
func renderDetailContent(title string, lines [][2]string, sections []k8s.DescSection, width int) string {
	var b strings.Builder
	b.WriteString(styleDetailTitle.Render(" "+title+" ") + "\n\n")
	maxVal := width - 22
	if maxVal < 20 {
		maxVal = 20
	}
	if len(sections) > 0 {
		for _, s := range sections {
			b.WriteString(styleExpSection.Render(s.Title) + "\n")
			for _, ln := range s.Lines {
				writeKV(&b, ln, maxVal)
			}
			b.WriteString("\n")
		}
		return b.String()
	}
	for _, ln := range lines {
		writeKV(&b, ln, maxVal)
	}
	return b.String()
}

func writeKV(b *strings.Builder, ln [2]string, maxVal int) {
	key := styleDetailKey.Render(ln[0])
	for i, chunk := range wrap(ln[1], maxVal) {
		if i == 0 {
			b.WriteString(key + "  " + chunk + "\n")
		} else {
			b.WriteString(strings.Repeat(" ", 20) + chunk + "\n")
		}
	}
}

// wrap corta un texto largo en varias líneas por palabras,
// respetando los saltos de línea (útil para certificados y JSON).
func wrap(s string, max int) []string {
	out := []string{}
	for _, seg := range strings.Split(s, "\n") {
		out = append(out, wrapSegment(seg, max)...)
	}
	if len(out) == 0 {
		return []string{s}
	}
	return out
}

func wrapSegment(s string, max int) []string {
	if len(s) <= max {
		return []string{s}
	}
	words := strings.Fields(strings.ReplaceAll(s, ",", ", "))
	lines := []string{}
	cur := ""
	for _, w := range words {
		if cur == "" {
			cur = w
			continue
		}
		if len(cur)+1+len(w) > max {
			lines = append(lines, cur)
			cur = w
		} else {
			cur += " " + w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) == 0 {
		return []string{s}
	}
	return lines
}

func (m Model) renderError() string {
	title := styleError.Render("✖  No connection to Kubernetes")
	msg := styleMuted.Render(m.connErr.Error())
	tips := styleMuted.Render(
		"Check your cluster:\n" +
			"  • kubectl cluster-info\n" +
			"  • minikube start   /   kind / k3d / Docker Desktop\n" +
			"  • export KUBECONFIG=~/.kube/config",
	)
	keys := m.helpLine([][2]string{
		{"r", "retry"},
		{"d", "demo mode"},
		{"q", "quit"},
	})
	panel := stylePanel.Render(lipgloss.JoinVertical(lipgloss.Left,
		title, "", msg, "", tips, "", keys,
	))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, panel)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	if neg {
		return "-" + string(digits)
	}
	return string(digits)
}
