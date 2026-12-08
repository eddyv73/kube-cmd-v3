package ui

import (
	"strings"
	"testing"
	"time"

	"kube-cmd-v3/internal/k8s"
)

func TestLogOpenFromExplorer(t *testing.T) {
	m := openExplorer(t)
	updated, _ := m.Update(keyMsg("l"))
	m = updated.(Model)
	if m.log == nil {
		t.Fatal("l debería abrir el visor de logs")
	}
	view := m.View()
	for _, want := range []string{"Logs", "FOLLOWING", "listening on :8080"} {
		if !strings.Contains(view, want) {
			t.Errorf("el visor debería contener %q", want)
		}
	}
}

func TestLogFollowPauseAndTick(t *testing.T) {
	m := openExplorer(t)
	updated, _ := m.Update(keyMsg("l"))
	m = updated.(Model)

	m = update(m, logChunkMsg{lines: []string{"linea-test-1"}})
	if !strings.Contains(m.View(), "linea-test-1") {
		t.Fatal("el chunk debería agregarse a la vista")
	}

	m = update(m, keyMsg("f"))
	if m.log.follow {
		t.Fatal("f debería pausar el seguimiento")
	}
	n := len(m.log.lines)
	m = update(m, tickMsg(time.Now()))
	if len(m.log.lines) != n {
		t.Error("pausado: el tick no debería agregar líneas demo")
	}

	m = update(m, keyMsg("f"))
	m = update(m, tickMsg(time.Now()))
	if len(m.log.lines) != n+1 {
		t.Error("siguiendo: el tick debería agregar una línea demo")
	}

	m = update(m, keyMsg("esc"))
	if m.log != nil {
		t.Fatal("esc debería cerrar el visor")
	}
	if m.podExp == nil {
		t.Error("al cerrar logs debería volver al explorador")
	}
}

func TestLogContainerCycle(t *testing.T) {
	m := openExplorer(t)
	updated, _ := m.Update(keyMsg("l"))
	m = updated.(Model)
	if len(m.log.containers) != 2 {
		t.Fatalf("el pod demo debería tener 2 contenedores, tiene %d", len(m.log.containers))
	}
	m = update(m, keyMsg("c"))
	if m.log.contIdx != 1 {
		t.Fatalf("c debería cambiar de contenedor, idx=%d", m.log.contIdx)
	}
	if !strings.Contains(m.View(), "sidecar") {
		t.Error("la vista debería mostrar el contenedor sidecar")
	}
}

func TestLogFromDeploy(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	m = update(m, keyMsg("2"))
	rows := toRows(k8s.DemoRows(k8s.KindDeployments), k8s.KindDeployments)
	m = update(m, dataMsg{tab: tabDeployments, rows: rows})

	updated, cmd := m.Update(keyMsg("l"))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("l en un deployment debería buscar sus pods")
	}
	dpm, ok := cmd().(deployPodsMsg)
	if !ok {
		t.Fatalf("debería devolver deployPodsMsg, devolvió %T", dpm)
	}
	updated, cmd2 := m.Update(dpm)
	m = updated.(Model)
	pm, ok := cmd2().(podMsg)
	if !ok || !pm.openLogs {
		t.Fatalf("debería encadenar podMsg de logs, devolvió %T", pm)
	}
	m = update(m, pm)
	if m.log == nil || m.log.deploy == "" {
		t.Fatal("debería abrirse el visor con el deployment")
	}
	if len(m.log.pods) < 2 {
		t.Fatalf("debería haber varios pods para ciclar, hay %d", len(m.log.pods))
	}
	first := m.log.pod
	m = update(m, keyMsg("n"))
	if m.log.pod == first {
		t.Error("n debería ciclar al siguiente pod")
	}
	if !strings.Contains(m.View(), "deploy/") {
		t.Error("la vista debería indicar el deployment")
	}
}

func TestLogIgnoredOnServiceTab(t *testing.T) {
	m := sizedModel(New(nil, nil, true))
	m = update(m, keyMsg("t"))
	m = update(m, keyMsg("3"))
	rows := toRows(k8s.DemoRows(k8s.KindServices), k8s.KindServices)
	m = update(m, dataMsg{tab: tabServices, rows: rows})
	m = update(m, keyMsg("l"))
	if m.log != nil {
		t.Error("l en services no debería abrir logs")
	}
}
