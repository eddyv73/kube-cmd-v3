package ui

import (
	"strings"
	"testing"
)

func openTopDemo(t *testing.T) Model {
	t.Helper()
	m := panelWithUsage(t)
	m = update(m, keyMsg("T"))
	if m.rightMode != rightTop {
		t.Fatal("T debería abrir el blade TOP")
	}
	return m
}

func TestTopSortCPU(t *testing.T) {
	m := openTopDemo(t)
	entries := m.topPods()
	if len(entries) != 9 {
		t.Fatalf("debería haber 9 pods, hay %d", len(entries))
	}
	if entries[0].ns != "infra" || !strings.Contains(entries[0].pod.name, "monitor-prom") {
		t.Errorf("primero debería ser monitor-prom: %s/%s", entries[0].ns, entries[0].pod.name)
	}
	last := entries[len(entries)-1]
	if !strings.Contains(last.pod.name, "migracion") {
		t.Errorf("sin métricas debería ir último: %s", last.pod.name)
	}
	view := m.View()
	for _, want := range []string{"TOP", "by CPU", "monitor-prom", "▓"} {
		if !strings.Contains(view, want) {
			t.Errorf("la vista debería contener %q", want)
		}
	}
}

func TestTopSortToggle(t *testing.T) {
	m := openTopDemo(t)
	if !strings.Contains(m.topPods()[3].pod.name, "cache-redis") {
		t.Fatal("por CPU el cuarto debería ser cache-redis")
	}
	m = update(m, keyMsg("s"))
	if !m.topByMem {
		t.Fatal("s debería alternar a MEM")
	}
	if !strings.Contains(m.topPods()[3].pod.name, "2xk4m") {
		t.Error("por MEM el cuarto debería ser api-gateway-2xk4m")
	}
	if !strings.Contains(m.View(), "by MEM") {
		t.Error("el título debería decir by MEM")
	}
}

func TestTopFilter(t *testing.T) {
	m := panelWithUsage(t)
	m = update(m, keyMsg("/"))
	m = typeText(t, m, "coredns")
	m = update(m, keyMsg("enter"))
	m = update(m, keyMsg("T"))
	if len(m.topPods()) != 2 {
		t.Fatalf("filtrado debería dejar 2, hay %d", len(m.topPods()))
	}
}

func TestTopEnterExplorer(t *testing.T) {
	m := openTopDemo(t)
	updated, cmd := m.Update(keyMsg("enter"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("enter debería abrir el explorador")
	}
	m = update(m, cmd())
	if m.podExp == nil {
		t.Fatal("debería abrirse el explorador del pod top")
	}
	m = update(m, keyMsg("esc"))
	if m.podExp != nil || m.rightMode != rightTop {
		t.Fatal("esc debería volver al TOP")
	}
	m = update(m, keyMsg("esc"))
	if m.rightMode != rightNodes || m.focus != focusSidebar {
		t.Fatal("segundo esc debería volver a nodos+sidebar")
	}
}

func TestTopLogsAndMenu(t *testing.T) {
	m := openTopDemo(t)
	updated, cmd := m.Update(keyMsg("l"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("l debería abrir logs")
	}
	m = update(m, cmd())
	if m.log == nil {
		t.Fatal("deberían abrirse los logs del pod top")
	}
	m = update(m, keyMsg("esc"))
	updated, cmd = m.Update(keyMsg("x"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("x debería abrir el menú")
	}
	m = update(m, cmd())
	if m.menu == nil || m.menu.pod == "" {
		t.Fatal("debería abrirse el menú del pod top")
	}
}

func TestTopMouse(t *testing.T) {
	m := openTopDemo(t)
	g := m.panelGeometry()
	m = update(m, click(g.nodesX0+5, g.nodeY0+1))
	if m.topCursor != 1 {
		t.Fatalf("clic debería seleccionar 1, cursor=%d", m.topCursor)
	}
	updated, cmd := m.Update(click(g.nodesX0+5, g.nodeY0+1))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("segundo clic debería abrir el explorador")
	}
	m = update(m, cmd())
	if m.podExp == nil {
		t.Fatal("debería abrirse el explorador")
	}
}

func TestTopRightClickMenu(t *testing.T) {
	m := openTopDemo(t)
	g := m.panelGeometry()
	updated, cmd := m.Update(rightClick(g.nodesX0+5, g.nodeY0))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("clic derecho debería abrir el menú")
	}
	m = update(m, cmd())
	ns, pod := m.topSelection()
	if m.menu == nil || m.menu.pod != pod || m.menu.ns != ns {
		t.Fatalf("menú debería ser de %s/%s", ns, pod)
	}
}
