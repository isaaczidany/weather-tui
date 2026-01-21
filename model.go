package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	city        string
	country     string
	temperature float64
	feelsLike   float64
	condition   string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tea.KeyMsg:
		return m, tea.Quit
	}
	return m, nil
}

func (m model) View() string {
	return fmt.Sprintf("------------ Weather TUI ------------ \n\n"+
		"City:  %s, %s \n \n"+
		"Temperature: %.2f°C\n"+
		"Feels like: %.2f°C\n"+
		"Condition: %s\n\n"+
		"Press any key to quit \n",
		m.city,
		m.country,
		m.temperature,
		m.feelsLike,
		m.condition,
	)
}
