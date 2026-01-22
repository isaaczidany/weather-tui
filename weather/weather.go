package weather

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
)

type WeatherData struct {
	City        string
	Country     string
	Temperature float64
	FeelsLike   float64
	Condition   string
	IsDay       bool
}

type apiResponse struct {
	Location struct {
		Name    string `json:"name"`
		Country string `json:"country"`
	} `json:"location"`
	Current struct {
		TempC     float64 `json:"temp_c"`
		FeelsLike float64 `json:"feelslike_c"`
		IsDay     int     `json:"is_day"`
		Condition struct {
			Text string `json:"text"`
		} `json:"condition"`
	} `json:"current"`
}

func FetchCurrentWeather(city string) (WeatherData, error) {
	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		return WeatherData{}, errors.New("WEATHER_API_KEY not set")
	}
	baseURL := "https://api.weatherapi.com/v1/current.json"
	params := url.Values{}
	params.Add("key", apiKey)
	params.Add("q", city)
	params.Add("aqi", "no")
	requestURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())
	client := http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Get(requestURL)
	if err != nil {
		return WeatherData{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return WeatherData{}, errors.New("Failed to fetch weather data")
	}
	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return WeatherData{}, err
	}
	data := WeatherData{
		City:        apiResp.Location.Name,
		Country:     apiResp.Location.Country,
		Temperature: apiResp.Current.TempC,
		FeelsLike:   apiResp.Current.FeelsLike,
		Condition:   apiResp.Current.Condition.Text,
		IsDay:       apiResp.Current.IsDay == 1,
	}
	return data, nil
}
