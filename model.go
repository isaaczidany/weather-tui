package main

import (
	"weather-tui/weather"
)

type appState int

const (
	stateInput appState = iota
	stateLoading
	stateResult
	stateError
)

type model struct {
	city    string
	weather weather.WeatherData
	state   appState
	err     error
}

func initialModel() model {
	return model{
		city:  "",
		state: stateInput,
		err:   nil,
	}
}
