package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"

	"kube-cmd-v3/internal/k8s"
)

// Referencias abribles desde el explorador.
const (
	refConfigMap = "configmap"
	refSecret    = "secret"
)

// expItem es una fila del explorador del pod.
type expItem struct {
	section bool
	label   string
	refKind string // refConfigMap, refSecret o "" si no abre nada
	refName string
}

// podExplorer es el estado de la vista dentro de un pod.
type podExplorer struct {
	pod    *corev1.Pod
	ns     string
	items  []expItem
	cursor int
}

// buildPodItems aplana contenedores, variables y volúmenes en filas.
func buildPodItems(pod *corev1.Pod) []expItem {
	items := []expItem{{section: true, label: "CONTAINERS"}}
	for _, c := range pod.Spec.Containers {
		ready := ""
		for _, cs := range pod.Status.ContainerStatuses {
			if cs.Name == c.Name {
				if cs.Ready {
					ready = " ●"
				} else {
					ready = " ◐"
				}
				break
			}
		}
		items = append(items, expItem{
			label: fmt.Sprintf("⬢ %s  ·  %s%s", c.Name, truncate(c.Image, 42), ready),
		})
	}

	items = append(items, expItem{section: true, label: "ENVIRONMENT"})
	hasEnv := false
	for _, c := range pod.Spec.Containers {
		for _, e := range c.Env {
			hasEnv = true
			items = append(items, envItem(c.Name, e))
		}
		for _, ef := range c.EnvFrom {
			hasEnv = true
			switch {
			case ef.ConfigMapRef != nil:
				items = append(items, expItem{
					label:   fmt.Sprintf("∗ %s  ←  ⚙ %s%s", c.Name, ef.ConfigMapRef.Name, envPrefix(ef.Prefix)),
					refKind: refConfigMap, refName: ef.ConfigMapRef.Name,
				})
			case ef.SecretRef != nil:
				items = append(items, expItem{
					label:   fmt.Sprintf("∗ %s  ←  🔒 %s%s", c.Name, ef.SecretRef.Name, envPrefix(ef.Prefix)),
					refKind: refSecret, refName: ef.SecretRef.Name,
				})
			}
		}
	}
	if !hasEnv {
		items = append(items, expItem{label: "(no variables)"})
	}

	items = append(items, expItem{section: true, label: "VOLUMES"})
	if len(pod.Spec.Volumes) == 0 {
		items = append(items, expItem{label: "(no volumes)"})
	}
	for _, v := range pod.Spec.Volumes {
		items = append(items, volumeItem(v))
	}
	return items
}

func envItem(container string, e corev1.EnvVar) expItem {
	base := fmt.Sprintf("%s · %s", container, e.Name)
	if e.ValueFrom == nil {
		return expItem{label: fmt.Sprintf("%s = %s", base, truncate(e.Value, 40))}
	}
	if e.ValueFrom.ConfigMapKeyRef != nil {
		r := e.ValueFrom.ConfigMapKeyRef
		return expItem{
			label:   fmt.Sprintf("%s  →  ⚙ %s : %s", base, r.Name, r.Key),
			refKind: refConfigMap, refName: r.Name,
		}
	}
	if e.ValueFrom.SecretKeyRef != nil {
		r := e.ValueFrom.SecretKeyRef
		return expItem{
			label:   fmt.Sprintf("%s  →  🔒 %s : %s", base, r.Name, r.Key),
			refKind: refSecret, refName: r.Name,
		}
	}
	if e.ValueFrom.FieldRef != nil {
		return expItem{label: fmt.Sprintf("%s = field %s", base, e.ValueFrom.FieldRef.FieldPath)}
	}
	return expItem{label: base + " = (referencia)"}
}

func envPrefix(p string) string {
	if p == "" {
		return ""
	}
	return " (prefijo " + p + ")"
}

func volumeItem(v corev1.Volume) expItem {
	src := v.VolumeSource
	switch {
	case src.ConfigMap != nil:
		return expItem{
			label:   fmt.Sprintf("%s  →  ⚙ %s", v.Name, src.ConfigMap.Name),
			refKind: refConfigMap, refName: src.ConfigMap.Name,
		}
	case src.Secret != nil:
		return expItem{
			label:   fmt.Sprintf("%s  →  🔒 %s", v.Name, src.Secret.SecretName),
			refKind: refSecret, refName: src.Secret.SecretName,
		}
	case src.PersistentVolumeClaim != nil:
		return expItem{label: fmt.Sprintf("%s  →  ▤ pvc/%s", v.Name, src.PersistentVolumeClaim.ClaimName)}
	case src.EmptyDir != nil:
		return expItem{label: fmt.Sprintf("%s  →  ◦ emptyDir", v.Name)}
	case src.HostPath != nil:
		return expItem{label: fmt.Sprintf("%s  →  ⌂ %s", v.Name, truncate(src.HostPath.Path, 40))}
	case src.Projected != nil:
		refs := k8s.PodReferences(&corev1.Pod{Spec: corev1.PodSpec{Volumes: []corev1.Volume{v}}})
		n := len(refs.ConfigMaps) + len(refs.Secrets)
		return expItem{label: fmt.Sprintf("%s  →  ▦ projected (%d refs)", v.Name, n)}
	default:
		return expItem{label: fmt.Sprintf("%s  →  ? volume", v.Name)}
	}
}

// eventItems convierte eventos en filas del explorador.
func eventItems(events []k8s.EventBrief) []expItem {
	items := []expItem{{section: true, label: "EVENTS"}}
	if len(events) == 0 {
		return append(items, expItem{label: "(no recent events)"})
	}
	for _, e := range events {
		icon := "ℹ"
		if e.Type == "Warning" {
			icon = "⚠"
		}
		val := e.Msg
		if e.Count > 1 {
			val += fmt.Sprintf(" (×%d)", e.Count)
		}
		items = append(items, expItem{
			label: fmt.Sprintf("%s %s: %s · %s", icon, e.Reason, truncate(val, 52), e.Age),
		})
	}
	return items
}

// buildPodSummary devuelve las líneas de resumen del pod.
func buildPodSummary(pod *corev1.Pod) [][2]string {
	status := string(pod.Status.Phase)
	if pod.DeletionTimestamp != nil {
		status = "Terminating"
	}
	created := pod.CreationTimestamp.Time.Format("2006-01-02 15:04")
	if pod.CreationTimestamp.IsZero() {
		created = "—"
	}
	return [][2]string{
		{"Status", statusIcon(status) + " " + status},
		{"Namespace", pod.Namespace},
		{"Node", pod.Spec.NodeName},
		{"IP", pod.Status.PodIP},
		{"Containers", k8s.PodSummaryLine(pod)},
		{"Restarts", fmt.Sprintf("%d", k8s.PodRestarts(pod))},
		{"Created", created},
	}
}

var (
	styleExpSection = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentSoft).
			MarginTop(1)

	styleExpRef = lipgloss.NewStyle().
			Foreground(glow)
)

// renderExplorer dibuja la vista dentro del pod.
func (m Model) renderExplorer() string {
	exp := m.podExp
	w := m.detailWidth()
	totalH := m.height - 8
	if totalH < 10 {
		totalH = 10
	}

	title := styleDetailTitle.Render(fmt.Sprintf(" ⬢ Pod · %s ", exp.pod.Name))
	summary := buildPodSummary(exp.pod)
	lines := []string{title, ""}
	for _, ln := range summary {
		lines = append(lines, styleDetailKey.Render(ln[0])+"  "+truncate(ln[1], w-24))
	}

	visible := totalH - len(lines) - 3
	if visible < 3 {
		visible = 3
	}
	offset := 0
	if len(exp.items) > visible {
		offset = exp.cursor - visible/2
		if offset < 0 {
			offset = 0
		}
		if offset > len(exp.items)-visible {
			offset = len(exp.items) - visible
		}
	}
	end := offset + visible
	if end > len(exp.items) {
		end = len(exp.items)
	}
	inner := w - 2
	list := []string{}
	for i := offset; i < end; i++ {
		it := exp.items[i]
		if it.section {
			list = append(list, styleExpSection.Render(it.label))
			continue
		}
		label := "  " + truncate(it.label, inner-4)
		if it.refKind != "" {
			label += "  " + styleExpRef.Render("↵")
		}
		if i == exp.cursor {
			label = highlightRow(label, inner, true)
		}
		list = append(list, label)
	}

	content := strings.Join(lines, "\n") + "\n" + strings.Join(list, "\n")
	panel := stylePanel.Width(w + 4).Render(content)
	footer := styleMuted.Render("  ↵ open configmap/secret · r reload · esc back to list")
	return lipgloss.Place(m.width-6, totalH+4, lipgloss.Center, lipgloss.Top,
		lipgloss.JoinVertical(lipgloss.Left, panel, "", footer))
}
