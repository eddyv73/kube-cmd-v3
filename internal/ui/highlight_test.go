package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// TestHighlightSingleWrap fija que la fila resaltada usa una sola envoltura
// SGR a ancho exacto (los fondos sobre ANSI anidado se recortaban).
func TestHighlightSingleWrap(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	styled := "CPU " + usageBar(0.5, 6) + " 50% " + styleMuted.Render("extra")
	out := highlightRow(styled, 60, true)
	if w := lipgloss.Width(out); w != 60 {
		t.Errorf("ancho %d, quiero 60", w)
	}
	if n := strings.Count(out, "\x1b["); n != 2 {
		t.Errorf("quiero una sola envoltura SGR (2 secuencias), tengo %d: %q", n, out)
	}
	long := highlightRow(strings.Repeat("a", 100), 60, false)
	if w := lipgloss.Width(long); w != 60 {
		t.Errorf("ancho largo %d, quiero 60", w)
	}
	if !strings.Contains(long, "…") {
		t.Error("el texto largo debería truncarse con …")
	}
}

func TestHighlightPodRowSingleLine(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m := panelWithUsage(t)
	m = update(m, keyMsg("enter"))
	pods := m.rightPods()
	if len(pods) == 0 {
		t.Fatal("debería haber pods a la derecha")
	}
	row := m.renderPodRow(pods[0], 30, false, podNetCell{show: true, ok: true, rx: 12800, tx: 4200})
	for _, want := range []string{pods[0].ready, "%", "↓13K ↑4.2K"} {
		if !strings.Contains(row, want) {
			t.Errorf("la fila debería contener %q: %q", want, row)
		}
	}
	head := podRowHeader(30, false, true)
	for _, want := range []string{"POD", "READY", "AGE", "CPU", "MEM", "%", "NET"} {
		if !strings.Contains(head, want) {
			t.Errorf("el encabezado debería contener %q: %q", want, head)
		}
	}
	// Alineación: READY cae sobre el ready del pod (en celdas, no bytes).
	plain := ansi.Strip(row)
	plainHead := ansi.Strip(head)
	runeIdx := func(s, sub string) int { return len([]rune(s[:strings.Index(s, sub)])) }
	if runeIdx(plainHead, "READY") != runeIdx(plain, pods[0].ready) {
		t.Errorf("READY desalineado: head=%q row=%q", plainHead, plain)
	}
	out := highlightRow(row, 80, true)
	if w := lipgloss.Width(out); w != 80 {
		t.Errorf("ancho %d, quiero 80", w)
	}
	if n := strings.Count(out, "\x1b["); n != 2 {
		t.Errorf("quiero una sola envoltura SGR (2 secuencias), tengo %d", n)
	}
	// En la vista real hay encabezado y filas de una línea.
	view := m.View()
	if !strings.Contains(view, "READY") {
		t.Error("la vista debería mostrar el encabezado de columnas")
	}
	found := false
	for _, ln := range strings.Split(view, "\n") {
		if strings.Contains(ln, "api-gateway-7d4f9c8b-2xk4m") && strings.Contains(ln, "%") {
			found = true
		}
	}
	if !found {
		t.Error("nombre y % deberían ir en una sola línea")
	}
}
