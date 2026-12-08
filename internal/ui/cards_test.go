package ui

import (
	"testing"
)

// TestCardsFillRow fija que las tarjetas llenan la fila al estirar:
// perRow crece con el ancho y cardOuter*perRow cubre casi todo fullW.
func TestCardsFillRow(t *testing.T) {
	m := panelWithNodes(t)
	m = resizeModel(t, m, 100, 40)
	g100 := m.panelGeometry()
	m = resizeModel(t, m, 220, 40)
	g220 := m.panelGeometry()
	if g220.perRow <= g100.perRow {
		t.Errorf("perRow debería crecer (100→%d, 220→%d)", g100.perRow, g220.perRow)
	}
	for _, g := range []panelGeom{g100, g220} {
		if g.cardOuter != g.cardStep-2 {
			t.Errorf("cardOuter %d debería ser step-2 (%d)", g.cardOuter, g.cardStep)
		}
	}
	// A 220 de ancho, 5 tarjetas de 42 + márgenes llenan la fila.
	if g220.perRow != 5 || g220.cardOuter != 40 {
		t.Errorf("a 220: perRow=%d cardOuter=%d, quiero 5 y 40", g220.perRow, g220.cardOuter)
	}
}

func TestNsCardsFillRow(t *testing.T) {
	m := openNsDashDemo(t)
	m = resizeModel(t, m, 220, 40)
	g := m.nsGeometry()
	if g.cardOuter != g.cardStep-2 {
		t.Errorf("cardOuter %d debería ser step-2 (%d)", g.cardOuter, g.cardStep)
	}
	if g.perRow != 5 {
		t.Errorf("perRow=%d, quiero 5", g.perRow)
	}
}
