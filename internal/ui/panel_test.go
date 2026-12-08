package ui

import (
	"strings"
	"testing"

	"kube-cmd-v3/internal/k8s"
)

// panelWithNodes devuelve el panel demo con nodos cargados.
func panelWithNodes(t *testing.T) Model {
	t.Helper()
	m := panelDemoModel(t)
	return update(m, panelMsg{
		pods:  k8s.DemoRows(k8s.KindPods),
		nodes: k8s.DemoClusterData().Nodes,
		live:  true,
	})
}

func TestPanelLayoutNodes(t *testing.T) {
	m := panelWithNodes(t)
	view := m.View()
	for _, want := range []string{"NODES", "node-1", "NAMESPACES", "▓", "all ok"} {
		if !strings.Contains(view, want) {
			t.Errorf("el panel debería contener %q", want)
		}
	}
}

func TestTabCyclesThreeZones(t *testing.T) {
	m := panelWithNodes(t)
	m = update(m, keyMsg("tab"))
	if m.focus != focusNodes {
		t.Fatalf("1er tab → nodos, tengo %v", m.focus)
	}
	m = update(m, keyMsg("tab"))
	if m.focus != focusCards {
		t.Fatalf("2do tab → tarjetas, tengo %v", m.focus)
	}
	m = update(m, keyMsg("tab"))
	if m.focus != focusSidebar {
		t.Fatalf("3er tab → lista, tengo %v", m.focus)
	}
}

func TestNodeEnterOpensDescribe(t *testing.T) {
	m := panelWithNodes(t)
	m = update(m, keyMsg("tab"))
	updated, cmd := m.Update(keyMsg("enter"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("enter en un nodo debería buscar su describe")
	}
	dm, ok := cmd().(detailMsg)
	if !ok {
		t.Fatalf("debería devolver detailMsg, devolvió %T", dm)
	}
	m = update(m, dm)
	if m.detail == nil {
		t.Fatal("el describe del nodo debería abrirse")
	}
	if !strings.Contains(m.View(), "Node") {
		t.Error("la vista debería mostrar el describe del nodo")
	}
}

func TestPanelNodesWithoutMetrics(t *testing.T) {
	m := panelDemoModel(t)
	nodes := k8s.DemoClusterData().Nodes
	for i := range nodes {
		nodes[i].CPUUsage = -1
		nodes[i].MemUsage = -1
	}
	m = update(m, panelMsg{pods: k8s.DemoRows(k8s.KindPods), nodes: nodes})
	view := m.View()
	for _, want := range []string{"NODES", "node-1", "n/a"} {
		if !strings.Contains(view, want) {
			t.Errorf("sin métricas el panel debería mostrar %q", want)
		}
	}
}
