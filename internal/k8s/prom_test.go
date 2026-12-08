package k8s

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeProm sirve vectores distintos según la métrica pedida.
func fakeProm(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("query")
		if strings.Contains(q, "transmit") {
			fmt.Fprint(w, `{"status":"success","data":{"result":[
				{"metric":{"namespace":"default","pod":"api-x"},"value":[1720000000,"800"]}
			]}}`)
			return
		}
		fmt.Fprint(w, `{"status":"success","data":{"result":[
			{"metric":{"namespace":"default","pod":"api-x"},"value":[1720000000,"12000"]},
			{"metric":{"namespace":"default","pod":"sin-tx"},"value":[1720000000,"5"]}
		]}}`)
	}))
}

func TestPodNetRates(t *testing.T) {
	srv := fakeProm(t)
	defer srv.Close()
	rates, err := PodNetRates(srv.URL)
	if err != nil {
		t.Fatalf("rates: %v", err)
	}
	r := rates["default/api-x"]
	if r.Rx != 12000 || r.Tx != 800 {
		t.Errorf("api-x mal: %+v", r)
	}
	// Con una sola serie en una métrica, la otra queda en 0.
	solo := rates["default/sin-tx"]
	if solo.Rx != 5 || solo.Tx != 0 {
		t.Errorf("sin-tx mal: %+v", solo)
	}
}

func TestPodNetRatesError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()
	if _, err := PodNetRates(srv.URL); err == nil {
		t.Error("gateway 502 debería fallar")
	}
	if _, err := PodNetRates("http://127.0.0.1:9"); err == nil {
		t.Error("puerto cerrado debería fallar")
	}
}

func TestFormatRate(t *testing.T) {
	for in, want := range map[float64]string{
		0: "0", 12: "12", 999: "999",
		1200: "1.2K", 12000: "12K", 99900: "100K", 999000: "999K", 999960: "1M",
		2500000: "2.5M", 3e9: "3G", -1: "—",
	} {
		if got := FormatRate(in); got != want {
			t.Errorf("FormatRate(%v)=%q, quiero %q", in, got, want)
		}
	}
}
