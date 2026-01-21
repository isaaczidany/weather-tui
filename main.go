package main

import (
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	p := tea.NewProgram(
		model{city: "Teresina", country: "BR", temperature: 31, feelsLike: 34, condition: "Cloudy"},
	)
	p.Run()
}
