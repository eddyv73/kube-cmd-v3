package k8s

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// NetRate son bytes/s de red recibidos y transmitidos por un pod.
type NetRate struct {
	Rx float64
	Tx float64
}

var promHTTP = &http.Client{Timeout: 5 * time.Second}

// promResult es una serie de una respuesta vectorial de Prometheus.
type promResult struct {
	Metric map[string]string `json:"metric"`
	Value  [2]any            `json:"value"`
}

type promResp struct {
	Status string `json:"status"`
	Data   struct {
		Result []promResult `json:"result"`
	} `json:"data"`
}

// promVector ejecuta una query instantánea y devuelve mapa "ns/pod"→valor.
func promVector(baseURL, query string) (map[string]float64, error) {
	u := strings.TrimRight(baseURL, "/") + "/api/v1/query?query=" + url.QueryEscape(query)
	resp, err := promHTTP.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("prometheus %s: %s", baseURL, resp.Status)
	}
	var qr promResp
	if err := json.NewDecoder(resp.Body).Decode(&qr); err != nil {
		return nil, err
	}
	if qr.Status != "success" {
		return nil, fmt.Errorf("prometheus %s: estado %q", baseURL, qr.Status)
	}
	out := map[string]float64{}
	for _, r := range qr.Data.Result {
		ns, pod := r.Metric["namespace"], r.Metric["pod"]
		if ns == "" || pod == "" || len(r.Value) != 2 {
			continue
		}
		s, _ := r.Value[1].(string)
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			continue
		}
		out[ns+"/"+pod] = v
	}
	return out, nil
}

// PodNetRates devuelve bytes/s por pod (suma interfaces, ventana 2m).
func PodNetRates(baseURL string) (map[string]NetRate, error) {
	rx, err := promVector(baseURL, `sum by (namespace, pod) (rate(container_network_receive_bytes_total[2m]))`)
	if err != nil {
		return nil, err
	}
	tx, err := promVector(baseURL, `sum by (namespace, pod) (rate(container_network_transmit_bytes_total[2m]))`)
	if err != nil {
		return nil, err
	}
	out := map[string]NetRate{}
	for k, v := range rx {
		r := out[k]
		r.Rx = v
		out[k] = r
	}
	for k, v := range tx {
		r := out[k]
		r.Tx = v
		out[k] = r
	}
	return out, nil
}

// FormatRate formatea bytes/s en ≤4 caracteres ("12", "3.4K", "99M").
func FormatRate(v float64) string {
	if v < 0 {
		return "—"
	}
	switch {
	case v < 1000:
		return fmt.Sprintf("%.0f", v)
	case v < 1e6:
		if s := trimOne(v / 1e3); s != "1000" {
			return s + "K"
		}
		return "1M"
	case v < 1e9:
		if s := trimOne(v / 1e6); s != "1000" {
			return s + "M"
		}
		return "1G"
	case v < 1e12:
		if s := trimOne(v / 1e9); s != "1000" {
			return s + "G"
		}
		return "1T"
	default:
		return trimOne(v/1e12) + "T"
	}
}

// trimOne formatea con un decimal salvo valores ≥10 ("3.4", "12").
func trimOne(v float64) string {
	if v >= 10 {
		return fmt.Sprintf("%.0f", v)
	}
	s := fmt.Sprintf("%.1f", v)
	return strings.TrimSuffix(s, ".0")
}
