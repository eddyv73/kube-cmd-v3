package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"kube-cmd-v3/internal/k8s"
)

// openNetDemo abre la red demo desde el namespace default.
func openNetDemo(t *testing.T) Model {
	t.Helper()
	m := openNsDashDemo(t)
	updated, cmd := m.Update(keyMsg("N"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("N debería trazar la red")
	}
	nm, ok := cmd().(netMsg)
	if !ok {
		t.Fatalf("debería devolver netMsg, devolvió %T", nm)
	}
	return update(m, nm)
}

func TestNetShowsTopology(t *testing.T) {
	m := openNetDemo(t)
	view := m.View()
	for _, want := range []string{"NET", "DEPLOYS", "SERVICES", "PODS", "worker-cola", "frontend", "10.244.1.12", "no endpoints"} {
		if !strings.Contains(view, want) {
			t.Errorf("la red debería contener %q", want)
		}
	}
}

func TestNetAnimates(t *testing.T) {
	a := netPacket(0, 8)
	b := netPacket(2, 8)
	if a == b {
		t.Error("el paquete debería animarse entre ticks")
	}
	if !strings.HasPrefix(a, "●") {
		t.Errorf("tick 0 debería empezar con ●, tengo %q", a)
	}
}

func TestNetSelectAndDescribe(t *testing.T) {
	m := openNetDemo(t)
	m = update(m, keyMsg("down"))
	if m.net.cursor != 1 {
		t.Fatalf("cursor esperado 1, tengo %d", m.net.cursor)
	}
	updated, cmd := m.Update(keyMsg("enter"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("enter debería abrir el describe")
	}
	dm, ok := cmd().(detailMsg)
	if !ok {
		t.Fatalf("debería devolver detailMsg, devolvió %T", dm)
	}
	m = update(m, dm)
	if m.detail == nil {
		t.Fatal("debería abrirse el describe del servicio")
	}
	m = update(m, keyMsg("esc"))
	if m.detail != nil || m.net == nil {
		t.Fatal("esc debería volver a la red")
	}
	m = update(m, keyMsg("esc"))
	if m.net != nil || m.nsDash == nil {
		t.Fatal("esc debería volver al namespace")
	}
}

func TestNetMouse(t *testing.T) {
	m := openNetDemo(t)
	g := m.netGeometry()
	// Clic en la segunda fila de SERVICES (cola) → selecciona índice 2.
	m = update(m, click(g.midX0+2, g.cardsY0+netRowH))
	if m.net.cursor != 2 {
		t.Fatalf("clic debería seleccionar servicio 2, cursor=%d", m.net.cursor)
	}
	// Segundo clic → describe.
	updated, cmd := m.Update(click(g.midX0+2, g.cardsY0+netRowH))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("segundo clic debería abrir el describe")
	}
	m = update(m, cmd().(detailMsg))
	if m.detail == nil {
		t.Fatal("debería abrirse el describe del servicio")
	}
	// Clic derecho vuelve a la red y luego al namespace.
	m = update(m, rightClick(60, 20))
	if m.detail != nil || m.net == nil {
		t.Fatal("clic derecho debería volver a la red")
	}
	m = update(m, rightClick(60, 20))
	if m.net != nil || m.nsDash == nil {
		t.Fatal("clic derecho debería volver al namespace")
	}
}

func TestNetLBColumn(t *testing.T) {
	m := openNetDemo(t)
	view := m.View()
	for _, want := range []string{"LB · 1", "🌐 frontend", "SERVICES · 2", "route"} {
		if !strings.Contains(view, want) {
			t.Errorf("la red debería contener %q", want)
		}
	}
	// Clic en la columna LB → selecciona frontend (índice 1).
	g := m.netGeometry()
	m = update(m, click(g.lbX0+2, g.cardsY0))
	if m.net.cursor != 1 {
		t.Fatalf("clic en LB debería seleccionar servicio 1, cursor=%d", m.net.cursor)
	}
	// Sin LBs: placeholder.
	m2 := panelWithNodes(t)
	m2.net = &netView{ns: "infra"}
	m2 = update(m2, netMsg{ns: "infra", doc: k8s.DemoNetFor("infra")})
	if !strings.Contains(m2.View(), "(no LB)") {
		t.Error("sin LBs debería mostrarse (no LB)")
	}
}

func TestNetLayoutNoOverlap(t *testing.T) {
	// Namespace sin deploys: el placeholder no debe pegarse a las etiquetas.
	m := panelWithNodes(t)
	m.net = &netView{ns: "infra"}
	m = update(m, netMsg{ns: "infra", doc: k8s.DemoNetFor("infra")})
	view := m.View()
	if !strings.Contains(view, "(no deploys)") {
		t.Fatal("debería mostrarse el placeholder sin deploys")
	}
	if strings.Contains(view, ")routes") || strings.Contains(view, ")endpts") {
		t.Error("las etiquetas no deben pegarse al contenido")
	}
	for i, ln := range strings.Split(view, "\n") {
		if w := lipgloss.Width(ln); w > 140 {
			t.Fatalf("línea %d excede el ancho (%d): %q", i, w, ln)
		}
	}
}
