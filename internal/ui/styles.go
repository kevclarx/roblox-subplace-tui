package ui

import "github.com/charmbracelet/lipgloss"

var (
	accentColor = lipgloss.Color("63")
	dimColor    = lipgloss.Color("244")
	errColor    = lipgloss.Color("203")

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Padding(0, 1).
			Background(accentColor).
			Foreground(lipgloss.Color("230"))

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accentColor).
			Padding(1, 2)

	panelTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentColor)

	hintStyle = lipgloss.NewStyle().
			Foreground(dimColor).
			Italic(true)

	errStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(errColor)

	quitConfirmStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(errColor).
				Padding(1, 3).
				Bold(true)
)
