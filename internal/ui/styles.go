package ui

import "github.com/charmbracelet/lipgloss"

// Paleta de la aplicación.
var (
	accent     = lipgloss.Color("#326CE5") // azul Kubernetes
	accentSoft = lipgloss.Color("#7DA6FF")
	glow       = lipgloss.Color("#7DF9FF")
	warn       = lipgloss.Color("#F5A524")
	danger     = lipgloss.Color("#F31260")
	okColor    = lipgloss.Color("#17C964")
	muted      = lipgloss.Color("#8E8EA9")
	fg         = lipgloss.Color("#EDEDEF")
	bgSubtle   = lipgloss.Color("#1C1C28")
)

// Colores del ciclo de animación del logotipo.
var logoCycle = []lipgloss.Color{
	lipgloss.Color("#326CE5"),
	lipgloss.Color("#7DA6FF"),
	lipgloss.Color("#7DF9FF"),
	lipgloss.Color("#B490FF"),
	lipgloss.Color("#FF8FAB"),
}

var (
	styleApp = lipgloss.NewStyle().Padding(1, 2)

	styleLogo = lipgloss.NewStyle().Bold(true)

	styleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(fg)

	styleMuted = lipgloss.NewStyle().
			Foreground(muted)

	styleContext = lipgloss.NewStyle().
			Foreground(glow).
			Bold(true)

	styleTabActive = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(accent).
			Padding(0, 2).
			MarginRight(1)

	styleTabInactive = lipgloss.NewStyle().
				Foreground(muted).
				Background(bgSubtle).
				Padding(0, 2).
				MarginRight(1)

	stylePanel = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(1, 2)

	styleStatusBar = lipgloss.NewStyle().
			Foreground(fg).
			Background(bgSubtle).
			Padding(0, 1)

	styleHelpKey = lipgloss.NewStyle().
			Foreground(glow).
			Bold(true)

	styleHelpDesc = lipgloss.NewStyle().
			Foreground(muted)

	styleError = lipgloss.NewStyle().
			Foreground(danger).
			Bold(true)

	styleOK = lipgloss.NewStyle().
		Foreground(okColor).
		Bold(true)

	styleDetailKey = lipgloss.NewStyle().
			Foreground(accentSoft).
			Bold(true).
			Width(18)

	styleDetailTitle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(accent).
				Padding(0, 1)

	styleDemo = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#1A1A1A")).
			Background(warn).
			Padding(0, 1)
)

// statusIcon devuelve un icono según el estado del recurso.
func statusIcon(status string) string {
	switch status {
	case "Running", "Active", "Ready", "Succeeded", "Available":
		return "●"
	case "Pending", "ContainerCreating", "Terminating", "NotReady":
		return "◐"
	default:
		return "✖"
	}
}
