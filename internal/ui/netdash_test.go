package ui

import (
	"strings"
	"testing"
)

func TestDashNOpensNet(t *testing.T) {
	m := panelWithNodes(t)
	updated, cmd := m.Update(keyMsg("N"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("N debería abrir la red del namespace")
	}
	nm, ok := cmd().(netMsg)
	if !ok {
		t.Fatalf("debería devolver netMsg, devolvió %T", nm)
	}
	m = update(m, nm)
	if m.net == nil || m.net.ns != "default" {
		t.Fatal("debería abrirse la red de default")
	}
	if !strings.Contains(m.View(), "NET") {
		t.Error("la vista debería titularse RED")
	}
}

func TestDashNFromCard(t *testing.T) {
	m := panelWithNodes(t)
	m = update(m, keyMsg("tab"))
	m = update(m, keyMsg("tab"))
	m = update(m, keyMsg("right"))
	updated, cmd := m.Update(keyMsg("N"))
	m = updated.(Model)
	nm, ok := cmd().(netMsg)
	if !ok {
		t.Fatalf("debería devolver netMsg, devolvió %T", nm)
	}
	m = update(m, nm)
	if m.net == nil || m.net.ns != m.statsOrder[1] {
		t.Fatalf("debería abrirse la red de %q", m.statsOrder[1])
	}
}

func TestDashPPrevHeader(t *testing.T) {
	m := panelWithNodes(t)
	m = update(m, keyMsg("n"))
	if m.sideCursor == 0 {
		t.Fatal("n debería avanzar de cabecera")
	}
	m = update(m, keyMsg("P"))
	if m.sideCursor != 0 {
		t.Fatalf("P debería volver a la primera cabecera, cursor=%d", m.sideCursor)
	}
	if m.net != nil {
		t.Error("P no debería abrir la red")
	}
}
