package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"

	"kube-cmd-v3/internal/k8s"
)

const (
	maxLogLines  = 3000
	logTailLines = 200
)

// logView es el estado del visor de logs.
type logView struct {
	ns         string
	pod        string
	deploy     string
	pods       []string
	podIdx     int
	containers []string
	contIdx    int
	lines      []string
	follow     bool
	done       bool
	doneErr    string
	demo       bool
	demoCtr    int
	vp         viewport.Model
	ctx        context.Context
	cancel     context.CancelFunc
	linesCh    <-chan string
	errCh      <-chan error
}

type (
	logChunkMsg struct {
		lines []string
	}
	logDoneMsg struct {
		err       error
		cancelled bool
	}
	deployPodsMsg struct {
		deploy string
		ns     string
		pods   []string
		beauty bool
		err    error
	}
)

// openLogView abre el visor de logs de un pod (cierra el anterior si lo hay).
func (m *Model) openLogView(ns string, pod *corev1.Pod, deploy string, pods []string) {
	m.closeLogView()
	containers := []string{}
	for _, c := range pod.Spec.Containers {
		containers = append(containers, c.Name)
	}
	lv := &logView{
		ns: ns, pod: pod.Name, deploy: deploy, pods: pods,
		containers: containers, follow: true, demo: m.demo,
		vp: viewport.New(m.logWidth(), m.logHeight()),
	}
	for i, name := range pods {
		if name == pod.Name {
			lv.podIdx = i
			break
		}
	}
	if m.demo {
		lv.lines = k8s.DemoLogLines(pod.Name)
	} else {
		ctx, cancel := context.WithCancel(context.Background())
		linesCh, errCh := m.client.StreamLogs(ctx, ns, pod.Name, "", logTailLines)
		lv.ctx, lv.cancel = ctx, cancel
		lv.linesCh, lv.errCh = linesCh, errCh
	}
	lv.vp.SetContent(strings.Join(lv.lines, "\n"))
	lv.vp.GotoBottom()
	m.log = lv
}

func (m *Model) closeLogView() {
	if m.log != nil && m.log.cancel != nil {
		m.log.cancel()
	}
	m.log = nil
}

// reopenLog cambia de contenedor o pod dentro del visor.
func (m *Model) reopenLog(contIdx, podIdx int) {
	lv := m.log
	if lv == nil {
		return
	}
	pod := lv.pod
	if len(lv.pods) > 0 {
		pod = lv.pods[podIdx]
	}
	container := ""
	if len(lv.containers) > 0 {
		container = lv.containers[contIdx]
	}
	if lv.cancel != nil {
		lv.cancel()
	}
	lv.pod = pod
	lv.podIdx = podIdx
	lv.contIdx = contIdx
	lv.done = false
	lv.doneErr = ""
	lv.lines = []string{fmt.Sprintf("— %s / %s —", pod, container)}
	if !lv.demo {
		ctx, cancel := context.WithCancel(context.Background())
		linesCh, errCh := m.client.StreamLogs(ctx, lv.ns, pod, container, logTailLines)
		lv.ctx, lv.cancel = ctx, cancel
		lv.linesCh, lv.errCh = linesCh, errCh
	}
	lv.vp.SetContent(strings.Join(lv.lines, "\n"))
	lv.vp.GotoBottom()
}

// waitLogChunk espera el siguiente bloque de líneas del stream.
func waitLogChunk(lv *logView) tea.Cmd {
	if lv == nil || lv.demo {
		return nil
	}
	return func() tea.Msg {
		batch := []string{}
		select {
		case <-lv.ctx.Done():
			return logDoneMsg{cancelled: true}
		case line, ok := <-lv.linesCh:
			if !ok {
				return logDoneMsg{err: <-lv.errCh}
			}
			batch = append(batch, line)
		}
		for len(batch) < 50 {
			select {
			case line, ok := <-lv.linesCh:
				if !ok {
					return logChunkMsg{lines: batch}
				}
				batch = append(batch, line)
			default:
				return logChunkMsg{lines: batch}
			}
		}
		return logChunkMsg{lines: batch}
	}
}

// openLogFromTable abre logs desde la fila seleccionada (pods o deploys).
func (m Model) openLogFromTable() (tea.Model, tea.Cmd) {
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
		return m, deployPodsCmd(ns, name, false, m.demo, m.client)
	}
	return m, podLogCmd(ns, name, "", nil, "", m.demo, m.client)
}

// handleLogKey procesa teclas en el visor de logs.
func (m Model) handleLogKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	lv := m.log
	switch key {
	case "esc":
		m.closeLogView()
		return m, nil
	case "f", " ":
		lv.follow = !lv.follow
		if lv.follow {
			lv.vp.GotoBottom()
		}
		return m, nil
	case "c":
		if len(lv.containers) > 1 {
			m.reopenLog((lv.contIdx+1)%len(lv.containers), lv.podIdx)
		}
		return m, waitLogChunk(m.log)
	case "n":
		if len(lv.pods) > 1 {
			m.reopenLog(lv.contIdx, (lv.podIdx+1)%len(lv.pods))
		}
		return m, waitLogChunk(m.log)
	case "N":
		if len(lv.pods) > 1 {
			m.reopenLog(lv.contIdx, (lv.podIdx+len(lv.pods)-1)%len(lv.pods))
		}
		return m, waitLogChunk(m.log)
	case "up", "down", "pgup", "pgdown", "home", "end":
		lv.follow = false
		vp, cmd := lv.vp.Update(msg)
		lv.vp = vp
		return m, cmd
	default:
		vp, cmd := lv.vp.Update(msg)
		lv.vp = vp
		return m, cmd
	}
}

func (m Model) logWidth() int {
	w := m.width - 10
	if w < 30 {
		w = 30
	}
	return w
}

func (m Model) logHeight() int {
	h := m.height - 12
	if h < 6 {
		h = 6
	}
	return h
}

var demoLogMsgs = []string{
	"GET /api/pods 200 3ms",
	"reconciling state… ok",
	"API heartbeat ok",
	"cache refreshed (42 objects)",
	"POST /api/refresh 200 11ms",
}

func demoLogLine(i int) string {
	return fmt.Sprintf("%s %s", time.Now().Format("15:04:05"), demoLogMsgs[i%len(demoLogMsgs)])
}

// renderLog dibuja el visor de logs.
func (m Model) renderLog() string {
	lv := m.log
	title := fmt.Sprintf(" ☰ Logs · %s/%s ", lv.ns, lv.pod)
	if lv.deploy != "" {
		extra := lv.deploy
		if len(lv.pods) > 1 {
			extra = fmt.Sprintf("%s (%d/%d)", lv.deploy, lv.podIdx+1, len(lv.pods))
		}
		title = fmt.Sprintf(" ☰ Logs · deploy/%s · %s ", extra, lv.pod)
	}
	if len(lv.containers) > 1 {
		title += fmt.Sprintf(" · %s ", lv.containers[lv.contIdx])
	}
	head := styleDetailTitle.Render(title)
	var badge string
	if lv.follow {
		badge = lipgloss.NewStyle().Foreground(okColor).Bold(true).Render("● FOLLOWING")
	} else {
		badge = styleMuted.Render("○ PAUSED")
	}
	info := styleMuted.Render(fmt.Sprintf("%d lines", len(lv.lines)))
	gap := m.logWidth() - lipgloss.Width(head) - lipgloss.Width(badge) - lipgloss.Width(info) - 4
	if gap < 2 {
		gap = 2
	}
	header := head + strings.Repeat(" ", gap) + badge + "  " + info
	panel := stylePanel.Width(m.logWidth() + 4).Render(header + "\n\n" + lv.vp.View())
	footer := "  f follow/pause · ↑↓ scroll"
	if len(lv.containers) > 1 {
		footer += " · c container"
	}
	if len(lv.pods) > 1 {
		footer += " · n/N pod"
	}
	footer += " · esc back"
	if lv.done {
		if lv.doneErr != "" {
			footer = "  ✖ stream ended: " + lv.doneErr + " · esc back"
		} else {
			footer += "   ·   stream ended"
		}
	}
	return lipgloss.Place(m.width-6, m.logHeight()+8, lipgloss.Center, lipgloss.Top,
		lipgloss.JoinVertical(lipgloss.Left, panel, "", styleMuted.Render(footer)))
}
