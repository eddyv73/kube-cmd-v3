package ui

import (
	"strings"
	"testing"

	"kube-cmd-v3/internal/k8s"
)

func TestDemoDescribeFullSections(t *testing.T) {
	for _, kind := range []string{k8s.KindPods, k8s.KindDeployments, k8s.KindServices, k8s.KindNamespaces, k8s.KindNodes} {
		title, sections := k8s.DemoDescribeFull(kind, "x")
		if title == "" || len(sections) == 0 {
			t.Errorf("kind %s sin describe", kind)
			continue
		}
		if sections[0].Title != "SUMMARY" {
			t.Errorf("kind %s: primera sección %q, quiero SUMMARY", kind, sections[0].Title)
		}
	}
}

func TestDetailRendersSections(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	title, sections := k8s.DemoDescribeFull(k8s.KindDeployments, "api-gateway")
	m = update(m, detailMsg{title: title, sections: sections})
	view := m.View()
	for _, want := range []string{"Deployment", "SUMMARY", "TEMPLATE", "CONDITIONS", "EVENTS"} {
		if !strings.Contains(view, want) {
			t.Errorf("el detalle debería contener %q", want)
		}
	}
}

func TestDetailRendersPlainLines(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	m = update(m, detailMsg{title: "⚙ ConfigMap · x", lines: k8s.DemoConfigMapData("x")})
	if !strings.Contains(m.View(), "retries") {
		t.Error("el detalle simple debería mostrar las claves")
	}
}

func TestExplorerShowsEvents(t *testing.T) {
	m := openExplorer(t)
	view := m.View()
	for _, want := range []string{"EVENTS", "BackOff", "Scheduled"} {
		if !strings.Contains(view, want) {
			t.Errorf("el explorador debería mostrar %q", want)
		}
	}
}
