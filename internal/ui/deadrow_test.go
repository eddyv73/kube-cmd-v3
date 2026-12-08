package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"kube-cmd-v3/internal/k8s"
)

const deadBg = "48;2;77;15;22" // #4D0F16

func TestIsDeadPod(t *testing.T) {
	dead := []string{"Failed", "Error", "CrashLoopBackOff", "ImagePullBackOff", "OOMKilled", "Evicted", "WeirdState"}
	for _, s := range dead {
		if !isDeadPod(s) {
			t.Errorf("%s debería contar como muerto", s)
		}
	}
	alive := []string{"Running", "Succeeded", "Pending", "ContainerCreating"}
	for _, s := range alive {
		if isDeadPod(s) {
			t.Errorf("%s no debería contar como muerto", s)
		}
	}
}

func TestDeadRowFullWidth(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	out := deadRow("CPU "+usageBar(0.5, 6)+" 50%", 60)
	if w := lipgloss.Width(out); w != 60 {
		t.Errorf("ancho %d, quiero 60", w)
	}
	if !strings.Contains(out, deadBg) {
		t.Error("la fila debería llevar fondo rojo")
	}
	if n := strings.Count(out, "\x1b["); n != 2 {
		t.Errorf("quiero una sola envoltura SGR (2 secuencias), tengo %d", n)
	}
}

func TestDeadPodsShadedInBlade(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	// default: sin muertos (Pending no cuenta) → sin rojo.
	m := panelWithUsage(t)
	m = update(m, keyMsg("enter"))
	if strings.Contains(m.View(), deadBg) {
		t.Error("default no debería tener filas rojas")
	}
	// infra: monitor-prom en CrashLoopBackOff → rojo.
	m = panelWithUsage(t)
	m = update(m, keyMsg("n"))
	m = update(m, keyMsg("enter"))
	if m.rightNS != "infra" {
		t.Fatalf("deberían cargarse los pods de infra, tengo %q", m.rightNS)
	}
	if !strings.Contains(m.View(), deadBg) {
		t.Error("el pod muerto debería sombrearse en rojo")
	}
}

func TestDeadPodsShadedInDeploy(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m := sizedModel(New(nil, nil, true))
	m.deployView = &deployViewState{ns: "infra", deploy: "x", pods: []k8s.DeployPod{
		{Name: "ok-1", Status: "Running"},
		{Name: "bad-1", Status: "CrashLoopBackOff"},
	}}
	if !strings.Contains(m.View(), deadBg) {
		t.Error("el pod muerto del deploy debería sombrearse en rojo")
	}
}
