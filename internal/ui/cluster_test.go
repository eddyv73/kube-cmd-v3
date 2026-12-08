package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"kube-cmd-v3/internal/k8s"
)

func TestUsageBar(t *testing.T) {
	if w := lipgloss.Width(usageBar(0.5, 10)); w != 10 {
		t.Errorf("la barra debería medir 10, mide %d", w)
	}
	if w := lipgloss.Width(usageBar(2.0, 10)); w != 10 {
		t.Errorf("la barra debería recortar a 10, mide %d", w)
	}
}

func TestClusterTab(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("6"))
	if m.view != viewTable || m.tab != tabCluster {
		t.Fatalf("6 debería abrir la pestaña clúster, tengo vista %v pestaña %v", m.view, m.tab)
	}
	m = update(m, clusterMsg{data: k8s.DemoClusterData()})
	view := m.View()
	for _, want := range []string{"CLUSTER", "node-1", "CPU", "MEM", "PODS", "7 ok"} {
		if !strings.Contains(view, want) {
			t.Errorf("la vista clúster debería contener %q", want)
		}
	}
}

func TestClusterWithoutMetrics(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("6"))
	d := k8s.DemoClusterData()
	d.MetricsLive = false
	for i := range d.Nodes {
		d.Nodes[i].CPUUsage = -1
		d.Nodes[i].MemUsage = -1
	}
	m = update(m, clusterMsg{data: d})
	view := m.View()
	for _, want := range []string{"metrics-server", "n/a", "node-1"} {
		if !strings.Contains(view, want) {
			t.Errorf("sin métricas debería mostrar %q", want)
		}
	}
}
