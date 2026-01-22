package main

import (
	"weather-tui/weather"
)

type model struct {
	city    string
	weather weather.WeatherData
	loading bool
	err     error
}

func initialModel() model {
	return model{
		city:    "",
		loading: false,
		err:     nil,
	}
}
