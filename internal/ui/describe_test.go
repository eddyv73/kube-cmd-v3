package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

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

// El describe y el beauty no deben desbordar la altura del terminal:
// si lo hacen, el héroe y la cabecera se salen de pantalla al hacer scroll.
func TestDetailAndBeautyFitScreen(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	title, sections := k8s.DemoDescribeFull(k8s.KindDeployments, "api-gateway")
	m = update(m, detailMsg{title: title, sections: sections})
	if h := lipgloss.Height(m.View()); h > m.height {
		t.Errorf("detail ocupa %d líneas con terminal de %d", h, m.height)
	}

	m = panelDemoModel(t)
	m = update(m, keyMsg("down"))
	updated, cmd := m.Update(keyMsg("D"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("D sobre un pod debería devolver un comando")
	}
	msg, ok := cmd().(podMsg)
	if !ok {
		t.Fatalf("el comando debería devolver podMsg, devolvió %T", cmd())
	}
	m = update(m, msg)
	if m.beauty == nil {
		t.Fatal("el describe elegante debería estar abierto")
	}
	if h := lipgloss.Height(m.View()); h > m.height {
		t.Errorf("beauty ocupa %d líneas con terminal de %d", h, m.height)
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
