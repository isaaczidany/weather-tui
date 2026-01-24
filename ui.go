package main

import (
	"fmt"

	"weather-tui/weather"

	tea "github.com/charmbracelet/bubbletea"
)

type weatherMsg struct {
	data weather.WeatherData
	err  error
}

func (m model) Init() tea.Cmd {
	return nil
}

func fetchWeather(city string) tea.Cmd {
	return func() tea.Msg {
		data, err := weather.FetchCurrentWeather(city)
		return weatherMsg{
			data: data,
			err:  err,
		}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "enter":
			if m.state == stateInput && m.city != "" {
				m.state = stateLoading
				return m, fetchWeather(m.city)
			}
			if m.state == stateResult || m.state == stateError {
				m.city = ""
				m.err = nil
				m.state = stateInput
				return m, nil
			}
		case "backspace":
			if m.state == stateInput && len(m.city) > 0 {
				m.city = m.city[:len(m.city)-1]
			}
		default:
			if m.state == stateInput {
				m.city += msg.String()
			}
		}
	case weatherMsg:
		if msg.err != nil {
			m.err = msg.err
			m.state = stateError
			return m, nil
		}
		m.weather = msg.data
		m.state = stateResult
		return m, nil
	}
	return m, nil
}

func (m model) View() string {
	switch m.state {
	case stateInput:
		return fmt.Sprintf(
			"Weather TUI\n\nType the city: \n> %s\n\n[Enter] Search | [q] Exit \n",
			m.city,
		)
	case stateLoading:
		return fmt.Sprintf("Searching weather for %s... \n\nPlease wait.", m.city)
	case stateResult:
		return fmt.Sprintf(
			"%s, %s\n %.1f°C\n%s\n\n[Enter] New Search | [q] Exit\n",
			m.weather.City,
			m.weather.Country,
			m.weather.Temperature,
			m.weather.Condition,
		)
	case stateError:
		return fmt.Sprintf(
			"Error when fetching Weather \n %s\n\n [Enter] Try Again | [q] Exit\n",
			m.err.Error(),
		)

	}
	return ""
}
