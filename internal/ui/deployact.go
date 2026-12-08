package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"kube-cmd-v3/internal/k8s"
)

// deploySpecMsg trae los contenedores de un deployment para el diálogo de imagen.
type deploySpecMsg struct {
	ns     string
	deploy string
	names  []string
	images []string
	err    error
}

// imgInputState es el diálogo de cambio de imagen de un deployment.
type imgInputState struct {
	ns     string
	deploy string
	names  []string
	images []string
	text   string
	err    string
}

// scaleDeployCmd escala un deployment en delta réplicas (lee y parchea en un viaje).
func scaleDeployCmd(ns, deploy string, delta int32, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		var desired int32
		if demo || c == nil {
			desired, _, _ = demoDeploySpec(ns, deploy)
		} else {
			var err error
			desired, _, _, err = c.DeploySpec(ns, deploy)
			if err != nil {
				return resultMsg{err: fmt.Errorf("could not read %s/%s: %w", ns, deploy, err)}
			}
		}
		target := desired + delta
		if target < 0 {
			target = 0
		}
		unit := "replicas"
		if target == 1 {
			unit = "replica"
		}
		if demo || c == nil {
			return resultMsg{label: fmt.Sprintf("(demo) %s/%s scaled to %d %s", ns, deploy, target, unit)}
		}
		if err := c.ScaleDeployment(ns, deploy, target); err != nil {
			return resultMsg{err: fmt.Errorf("could not scale %s/%s: %w", ns, deploy, err)}
		}
		return resultMsg{label: fmt.Sprintf("%s/%s scaled to %d %s", ns, deploy, target, unit)}
	}
}

// deploySpecCmd trae los contenedores e imágenes de un deployment.
func deploySpecCmd(ns, deploy string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			_, names, images := demoDeploySpec(ns, deploy)
			return deploySpecMsg{ns: ns, deploy: deploy, names: names, images: images}
		}
		_, names, images, err := c.DeploySpec(ns, deploy)
		if err != nil {
			return deploySpecMsg{err: fmt.Errorf("could not read %s/%s: %w", ns, deploy, err)}
		}
		return deploySpecMsg{ns: ns, deploy: deploy, names: names, images: images}
	}
}

// demoDeploySpec busca el spec en los datos demo (con respaldo genérico).
func demoDeploySpec(ns, deploy string) (int32, []string, []string) {
	cards, _ := k8s.DemoNamespaceDeploys(ns)
	for _, d := range cards {
		if d.Name == deploy {
			return d.Desired, d.Containers, d.Images
		}
	}
	return 1, []string{"app"}, []string{"demo/app:old"}
}

// openImgInput abre el diálogo de imagen con los datos del deployment.
func (m *Model) openImgInput(ns, deploy string, names, images []string) {
	m.imgInput = &imgInputState{ns: ns, deploy: deploy, names: names, images: images}
}

// parseImgInput interpreta "imagen" o "contenedor=imagen".
func parseImgInput(text string, names []string) (container, image string, err error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", "", fmt.Errorf("type the new image")
	}
	if i := strings.Index(text, "="); i >= 0 {
		container = strings.TrimSpace(text[:i])
		image = strings.TrimSpace(text[i+1:])
		if container == "" || image == "" {
			return "", "", fmt.Errorf("use container=image")
		}
		for _, n := range names {
			if n == container {
				return container, image, nil
			}
		}
		return "", "", fmt.Errorf("container %q does not exist (have: %s)", container, strings.Join(names, ", "))
	}
	if len(names) != 1 {
		return "", "", fmt.Errorf("%d containers: use container=image", len(names))
	}
	return names[0], text, nil
}

// handleImgInputKey procesa teclas en el diálogo de imagen.
func (m Model) handleImgInputKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	st := m.imgInput
	switch msg.Type {
	case tea.KeyEsc:
		m.imgInput = nil
		return m, nil
	case tea.KeyEnter:
		container, image, err := parseImgInput(st.text, st.names)
		if err != nil {
			st.err = err.Error()
			return m, nil
		}
		m.imgInput = nil
		m.confirm = &confirmDialog{
			title: "Change image", action: actSetImage,
			ns: st.ns, deploy: st.deploy, container: container, image: image,
			message: fmt.Sprintf("Image of %s in %s/%s to %q. Will trigger a rollout.", container, st.ns, st.deploy, image),
		}
		return m, nil
	case tea.KeyBackspace:
		if st.text != "" {
			r := []rune(st.text)
			st.text = string(r[:len(r)-1])
		}
		return m, nil
	case tea.KeyRunes:
		st.text += string(msg.Runes)
		st.err = ""
		return m, nil
	case tea.KeySpace:
		st.text += " "
		st.err = ""
		return m, nil
	}
	return m, nil
}

// renderImgInput dibuja el diálogo de cambio de imagen centrado.
func (m Model) renderImgInput() string {
	st := m.imgInput
	w := 64
	inner := w - 4
	title := ansi.Truncate(styleCardTitle.Render("🖼 "+st.deploy)+" "+styleMuted.Render(st.ns), inner, "")
	lines := []string{title, ""}
	shown := 0
	for i, n := range st.names {
		if shown >= 3 {
			break
		}
		img := ""
		if i < len(st.images) {
			img = st.images[i]
		}
		lines = append(lines, styleMuted.Render("current: ")+ansi.Truncate(n+"="+img, inner-8, "…"))
		shown++
	}
	if len(st.names) > 3 {
		lines = append(lines, styleMuted.Render(fmt.Sprintf("…+%d containers", len(st.names)-3)))
	}
	lines = append(lines, "",
		"› "+st.text+styleHelpKey.Render("▊"), "")
	if st.err != "" {
		lines = append(lines, ansi.Truncate(styleError.Render("✖ "+st.err), inner, "…"), "")
	}
	lines = append(lines, styleMuted.Render("container=image · enter OK · esc back"))
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accent).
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

// selectedDeploy devuelve el deployment de la fila elegida en la tabla.
func (m Model) selectedDeploy() (ns, name string, ok bool) {
	if m.tab != tabDeployments {
		return "", "", false
	}
	row := m.tables[m.tab].SelectedRow()
	if row == nil || len(row) == 0 {
		return "", "", false
	}
	ns = m.namespace
	if m.namespace == "" && len(row) > 1 {
		ns = row[1]
	}
	return ns, row[0], true
}

// confirmRollout abre la confirmación de rollout para un deployment.
func (m *Model) confirmRollout(ns, deploy string) {
	m.confirm = &confirmDialog{
		title: "Rollout restart", action: actRollout,
		ns: ns, deploy: deploy,
		message: fmt.Sprintf("Restart Deployment/%s in %s? Its pods will be recreated.", deploy, ns),
	}
}
