package ui

import (
	"strings"
	"testing"

	"kube-cmd-v3/internal/k8s"
)

// openMenuDemo abre el menú contextual para el primer pod del deploy demo.
func openMenuDemo(t *testing.T) Model {
	t.Helper()
	m := openNsDashDemo(t)
	m = update(m, keyMsg("enter")) // lista de pods del deploy
	if m.deployView == nil {
		t.Fatal("enter debería abrir la lista de pods")
	}
	updated, cmd := m.Update(keyMsg("x"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("x debería devolver un comando de menú")
	}
	msg, ok := cmd().(menuMsg)
	if !ok {
		t.Fatalf("debería devolver menuMsg, devolvió %T", msg)
	}
	m = update(m, msg)
	if m.menu == nil {
		t.Fatal("el menú debería estar abierto")
	}
	return m
}

func TestMenuRestartConfirmDemo(t *testing.T) {
	m := openMenuDemo(t)
	want := m.deployView.pods[m.deployView.cursor].Name
	if m.menu.pod != want {
		t.Fatalf("el menú debería ser del pod %q, es de %q", want, m.menu.pod)
	}
	// Tecla 4 = reiniciar pod: pide confirmación, no ejecuta.
	m = update(m, keyMsg("4"))
	if m.confirm == nil {
		t.Fatal("reiniciar debería pedir confirmación")
	}
	if m.menu == nil {
		t.Fatal("el menú debería seguir abierto tras pedir confirmación")
	}
	// "n" vuelve al menú sin ejecutar.
	m = update(m, keyMsg("n"))
	if m.confirm != nil {
		t.Fatal("n debería cerrar la confirmación")
	}
	if m.menu == nil {
		t.Fatal("n debería volver al menú")
	}
	// "s" ejecuta (demo) y refresca.
	m = update(m, keyMsg("4"))
	updated, cmd := m.Update(keyMsg("s"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("s debería ejecutar la acción")
	}
	res, ok := cmd().(resultMsg)
	if !ok {
		t.Fatalf("debería devolver resultMsg, devolvió %T", res)
	}
	m = update(m, res)
	if m.menu != nil || m.confirm != nil {
		t.Fatal("tras ejecutar, menú y confirmación deberían cerrarse")
	}
	if !strings.Contains(m.statusOK, "(demo)") {
		t.Fatalf("debería mostrar éxito demo, statusOK=%q", m.statusOK)
	}
	if !strings.Contains(m.View(), "✔") {
		t.Error("la barra debería mostrar ✔ de éxito")
	}
}

func TestMenuRolloutNeedsDeploy(t *testing.T) {
	m := openMenuDemo(t)
	found := false
	for _, it := range m.menu.items {
		if it.action == actRollout {
			found = true
		}
	}
	if m.menu.deploy != "" && !found {
		t.Fatal("con deployment dueño debería ofrecerse rollout")
	}
	if m.menu.deploy == "" && found {
		t.Fatal("sin deployment dueño no debería ofrecerse rollout")
	}
}

func TestMenuRightClickSidebarPod(t *testing.T) {
	m := panelWithNodes(t)
	items := m.sideItems()
	idx := -1
	for i, it := range items {
		if it.pod != "" {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Skip("sin pods en el árbol lateral demo")
	}
	g := m.panelGeometry()
	offset, _ := m.sideWindow(g.topH)
	y := g.sideItemsY0 + (idx - offset)
	updated, cmd := m.Update(rightClick(g.sideX0+1, y))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("clic derecho en pod debería abrir el menú")
	}
	msg, ok := cmd().(menuMsg)
	if !ok {
		t.Fatalf("debería devolver menuMsg, devolvió %T", msg)
	}
	m = update(m, msg)
	if m.menu == nil || m.menu.pod != items[idx].pod {
		t.Fatalf("el menú debería ser del pod %q", items[idx].pod)
	}
	m = update(m, keyMsg("esc"))
	if m.menu != nil {
		t.Fatal("esc debería cerrar el menú")
	}
}

func TestMenuClickExecutesItem(t *testing.T) {
	m := openMenuDemo(t)
	x0, y0, w, _ := m.menuGeometry()
	// Clic en el primer item (explorador): cierra el menú y devuelve comando.
	updated, cmd := m.Update(click(x0+w/2, y0+2))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("clic en item debería ejecutar")
	}
	if m.menu != nil {
		t.Fatal("ejecutar debería cerrar el menú")
	}
	// Reabrir y clicar fuera: no pasa nada.
	m = openMenuDemo(t)
	x0, y0, _, _ = m.menuGeometry()
	m = update(m, click(x0-2, y0))
	if m.menu == nil {
		t.Fatal("clic fuera no debería cerrar el menú")
	}
}

func TestMenuDeployMode(t *testing.T) {
	m := openNsDashDemo(t)
	updated, cmd := m.Update(keyMsg("x"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("x en tarjeta debería abrir el menú del deployment")
	}
	m = update(m, cmd())
	if m.menu == nil {
		t.Fatal("el menú debería estar abierto")
	}
	if m.menu.pod != "" {
		t.Fatalf("modo deployment no debería tener pod, tiene %q", m.menu.pod)
	}
	for _, it := range m.menu.items {
		if it.action == actRestartPod || it.action == actExplorer {
			t.Fatalf("modo deployment no debería ofrecer %q", it.label)
		}
	}
	view := m.View()
	if !strings.Contains(view, "Rollout") {
		t.Error("el menú deployment debería ofrecer rollout")
	}
}

func TestMenuFromTablePods(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	rows := toRows(k8s.DemoRows(k8s.KindPods), k8s.KindPods)
	m = update(m, dataMsg{tab: tabPods, rows: rows})
	updated, cmd := m.Update(keyMsg("x"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("x en tabla de pods debería abrir el menú")
	}
	m = update(m, cmd())
	if m.menu == nil || m.menu.pod == "" {
		t.Fatal("el menú debería abrirse para el pod de la fila")
	}
}
