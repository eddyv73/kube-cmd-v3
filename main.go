// kube-cmd es una interfaz de terminal bella para trabajar con Kubernetes.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"kube-cmd-v3/internal/k8s"
	"kube-cmd-v3/internal/ui"
)

// Version se inyecta en el build de release (-X main.Version=vX.Y.Z).
var Version = "dev"

func main() {
	demo := flag.Bool("demo", false, "start in demo mode with sample data (no cluster)")
	prom := flag.String("prom", "", "Prometheus base URL for pod network rates (or PROMETHEUS_URL)")
	version := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *version {
		fmt.Println("kube-cmd", Version)
		return
	}

	var client *k8s.Client
	var err error
	if !*demo {
		client, err = k8s.NewClient()
	}

	m := ui.New(client, err, *demo)
	promURL := *prom
	if promURL == "" {
		promURL = os.Getenv("PROMETHEUS_URL")
	}
	m.SetPromURL(promURL)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, runErr := p.Run(); runErr != nil {
		fmt.Println("Error:", runErr)
		os.Exit(1)
	}
}
