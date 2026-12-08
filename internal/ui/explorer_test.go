package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"kube-cmd-v3/internal/k8s"
)

func TestBuildPodItems(t *testing.T) {
	items := buildPodItems(k8s.DemoPod(""))
	labels := []string{}
	for _, it := range items {
		labels = append(labels, it.label)
	}
	joined := strings.Join(labels, "\n")
	for _, want := range []string{"CONTAINERS", "ENVIRONMENT", "VOLUMES", "api", "PORT", "api-config", "db-creds", "tls-certs", "emptyDir"} {
		if !strings.Contains(joined, want) {
			t.Errorf("los items deberían contener %q", want)
		}
	}
	cm, sec := 0, 0
	for _, it := range items {
		switch it.refKind {
		case refConfigMap:
			cm++
		case refSecret:
			sec++
		}
	}
	if cm == 0 || sec == 0 {
		t.Errorf("debería haber refs a configmaps (%d) y secrets (%d)", cm, sec)
	}
}

func TestPodReferences(t *testing.T) {
	refs := k8s.PodReferences(k8s.DemoPod(""))
	if len(refs.ConfigMaps) != 1 || refs.ConfigMaps[0] != "api-config" {
		t.Errorf("configmaps: %v", refs.ConfigMaps)
	}
	if len(refs.Secrets) != 2 {
		t.Errorf("secrets esperados 2, tengo %v", refs.Secrets)
	}
	if got := k8s.PodRestarts(k8s.DemoPod("")); got != 1 {
		t.Errorf("reinicios esperados 1, tengo %d", got)
	}
}

// openExplorer abre el explorador del primer pod del panel demo.
func openExplorer(t *testing.T) Model {
	t.Helper()
	m := panelDemoModel(t)
	m = update(m, keyMsg("down")) // primer pod de default
	updated, cmd := m.Update(keyMsg("enter"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("enter en un pod debería devolver un comando")
	}
	msg, ok := cmd().(podMsg)
	if !ok {
		t.Fatalf("el comando debería devolver podMsg, devolvió %T", cmd())
	}
	return update(m, msg)
}

func TestExplorerOpensFromSidebar(t *testing.T) {
	m := openExplorer(t)
	if m.podExp == nil {
		t.Fatal("el explorador debería estar abierto")
	}
	view := m.View()
	for _, want := range []string{"Pod ·", "CONTAINERS", "ENVIRONMENT", "VOLUMES", "api-config", "Restarts"} {
		if !strings.Contains(view, want) {
			t.Errorf("el explorador debería contener %q", want)
		}
	}
	if closed := update(m, keyMsg("esc")); closed.podExp != nil {
		t.Error("esc debería cerrar el explorador")
	}
}

func TestExplorerDrillToSecret(t *testing.T) {
	m := openExplorer(t)
	idx := -1
	for i, it := range m.podExp.items {
		if it.refKind == refSecret {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("el pod demo debería referenciar un secret")
	}
	m.podExp.cursor = idx
	updated, cmd := m.Update(keyMsg("enter"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("enter en un secret debería devolver un comando")
	}
	dm, ok := cmd().(detailMsg)
	if !ok {
		t.Fatalf("el comando debería devolver detailMsg, devolvió %T", dm)
	}
	if !strings.Contains(dm.title, "Secret") || len(dm.lines) == 0 {
		t.Errorf("título o líneas inesperados: %q (%d líneas)", dm.title, len(dm.lines))
	}
	m = update(m, dm)
	if !strings.Contains(m.View(), "password") {
		t.Error("la vista debería mostrar la clave password del secret")
	}
	// Volver: detalle -> explorador -> panel.
	m = update(m, keyMsg("esc"))
	if m.detail != nil || m.podExp == nil {
		t.Fatal("esc debería volver al explorador")
	}
	if closed := update(m, keyMsg("esc")); closed.podExp != nil {
		t.Error("esc debería cerrar el explorador")
	}
}

func TestExplorerDrillToConfigMap(t *testing.T) {
	m := openExplorer(t)
	idx := -1
	for i, it := range m.podExp.items {
		if it.refKind == refConfigMap {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("el pod demo debería referenciar un configmap")
	}
	m.podExp.cursor = idx
	updated, cmd := m.Update(keyMsg("enter"))
	m = updated.(Model)
	dm, ok := cmd().(detailMsg)
	if !ok {
		t.Fatalf("el comando debería devolver detailMsg, devolvió %T", dm)
	}
	m = update(m, dm)
	view := m.View()
	for _, want := range []string{"ConfigMap", "url", "app.json"} {
		if !strings.Contains(view, want) {
			t.Errorf("la vista del configmap debería contener %q", want)
		}
	}
}

func TestTablePodEnterOpensExplorer(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	rows := toRows(k8s.DemoRows(k8s.KindPods), k8s.KindPods)
	m = update(m, dataMsg{tab: tabPods, rows: rows})

	updated, cmd := m.Update(keyMsg("enter"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("enter en un pod debería devolver un comando")
	}
	pm, ok := cmd().(podMsg)
	if !ok {
		t.Fatalf("debería devolver podMsg, devolvió %T", pm)
	}
	m = update(m, pm)
	if m.podExp == nil {
		t.Fatal("enter en la tabla de pods debería abrir el explorador")
	}
}

func TestExplorerReload(t *testing.T) {
	m := openExplorer(t)
	updated, cmd := m.Update(keyMsg("r"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("r debería recargar el pod")
	}
	var _ tea.Msg = cmd()
}

func TestWrapMultiline(t *testing.T) {
	got := wrap("hola\nmundo", 10)
	if len(got) != 2 || got[0] != "hola" || got[1] != "mundo" {
		t.Errorf("wrap debería respetar saltos de línea: %q", got)
	}
}
