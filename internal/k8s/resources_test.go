package k8s

import (
	"strings"
	"testing"
)

func TestSecretVal(t *testing.T) {
	if got := secretVal([]byte("hola")); got != "hola" {
		t.Errorf("valor simple: %q", got)
	}
	if got := secretVal([]byte{0x00, 0xff, 0x10}); !strings.HasPrefix(got, "<binary") {
		t.Errorf("valor binario debería marcarse: %q", got)
	}
	long := strings.Repeat("a", 500)
	if got := secretVal([]byte(long)); !strings.Contains(got, "more bytes") {
		t.Error("valor largo debería truncarse")
	}
	// Multilínea (certificados) se conserva.
	pem := "-----BEGIN-----\nabc\n-----END-----"
	if got := secretVal([]byte(pem)); got != pem {
		t.Errorf("multilínea debería conservarse: %q", got)
	}
}

func TestPrintable(t *testing.T) {
	if !printable("hola 123 -_.") {
		t.Error("texto normal debería ser imprimible")
	}
	if printable("a\x00b") {
		t.Error("nulos no son imprimibles")
	}
}
