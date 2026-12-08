package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func typeText(t *testing.T, m Model, s string) Model {
	t.Helper()
	for _, r := range s {
		m = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return m
}

func TestFilterNarrowsSidebar(t *testing.T) {
	m := panelWithNodes(t)
	m = update(m, keyMsg("/"))
	if !m.filtering {
		t.Fatal("/ debería entrar en modo filtro")
	}
	m = typeText(t, m, "api")
	items := m.sideItems()
	if len(items) != 3 {
		t.Fatalf("filtro api debería dar cabecera + 2 pods, tengo %d", len(items))
	}
	if items[0].pod != "" || items[0].ns != "default" {
		t.Errorf("primera fila debería ser cabecera default: %+v", items[0])
	}
	m = update(m, keyMsg("enter"))
	if m.filtering || m.filter != "api" {
		t.Error("enter debería salir del modo guardando el filtro")
	}
}

func TestFilterNsMatchShowsAllPods(t *testing.T) {
	m := panelWithNodes(t)
	m = update(m, keyMsg("/"))
	m = typeText(t, m, "infra")
	items := m.sideItems()
	if len(items) != 3 {
		t.Fatalf("filtro infra debería dar cabecera + 2 pods, tengo %d", len(items))
	}
	if items[0].ns != "infra" || items[0].pod != "" {
		t.Errorf("debería mostrar solo infra: %+v", items[0])
	}
}

func TestFilterBackspaceAndBadge(t *testing.T) {
	m := panelWithNodes(t)
	m = update(m, keyMsg("/"))
	m = typeText(t, m, "apix")
	m = update(m, tea.KeyMsg{Type: tea.KeyBackspace})
	if m.filter != "api" {
		t.Fatalf("backspace debería dejar api, tengo %q", m.filter)
	}
	if !strings.Contains(m.View(), "filter: api") {
		t.Error("la barra debería mostrar el filtro")
	}
}

func TestFilterRightPods(t *testing.T) {
	m := panelWithNodes(t)
	m = update(m, keyMsg("enter")) // pods de default a la derecha
	if len(m.rightPods()) != 5 {
		t.Fatalf("default debería tener 5 pods, tiene %d", len(m.rightPods()))
	}
	m = update(m, keyMsg("/"))
	m = typeText(t, m, "front")
	if got := m.rightPods(); len(got) != 1 || !strings.Contains(got[0].name, "front") {
		t.Fatalf("el blade debería filtrar a frontend: %+v", got)
	}
}

func TestFilterEscPriority(t *testing.T) {
	m := panelWithNodes(t)
	m = update(m, keyMsg("enter"))
	m = update(m, keyMsg("/"))
	m = typeText(t, m, "api")
	m = update(m, keyMsg("enter")) // sale del modo, guarda filtro
	m = update(m, keyMsg("esc"))   // primero limpia el filtro
	if m.filter != "" || m.rightMode != rightPods {
		t.Fatalf("primer esc limpia filtro (filtro=%q modo=%v)", m.filter, m.rightMode)
	}
	m = update(m, keyMsg("esc")) // ahora sí vuelve a nodos
	if m.rightMode != rightNodes {
		t.Fatal("segundo esc debería volver a nodos")
	}
}

func TestPreviewPods(t *testing.T) {
	pods := []podBrief{
		{name: "a", status: "Running"},
		{name: "b", status: "Pending"},
		{name: "c", status: "Running"},
	}
	got := previewPods(pods)
	if len(got) != 2 || got[0].name != "b" || got[1].name != "a" {
		t.Errorf("debería priorizar b: %+v", got)
	}
	if got := previewPods(pods[:1]); len(got) != 1 || got[0].name != "a" {
		t.Errorf("con uno sano: %+v", got)
	}
	if got := previewPods(nil); len(got) != 0 {
		t.Errorf("vacío: %+v", got)
	}
}
