# Weather TUI

Terminal User Interface (TUI) application built in Go using Bubble Tea to fetch and display weather data from WeatherAPI.

---

## Requirements

- Go 1.20 or higher  
- WeatherAPI key (https://www.weatherapi.com/)  
- Internet connection  

---

## Installation

Clone the repository:

```bash
git clone https://github.com/SEU_USUARIO/weather-tui.git
cd weather-tui
```
Download Dependencies:
```bash
go mod tidy
```
---
### Environment Variables

This application requires an API key from WeatherAPI.

Linux / macOS
```bash
export WEATHER_API_KEY="your_api_key_here"
```
Windows (PowerShell)
```bash
$env:WEATHER_API_KEY="your_api_key_here"
```

Make sure the variable is set before running the program.
---
### Running the Application

Run directly with Go:
```bash
go run .
```

Or build the binary:

```bash
go build -o weather-tui
```
Then execute:  
Linux / macOS
```bash
./weather-tui
```
Windows
```bash
weather-tui.exe
```
###Controls

- Type the city name and press Enter to search
- Press Enter again to perform a new search
- Press q or Ctrl+C to exit the application

---
### Project Structure
```bash
├── main.go        # Application entry point
├── model.go       # Application state and data model
├── ui.go          # Bubble Tea update and view logic
├── weather/
│   └── weather.go # Weather API integration
└── go.mod
```
### Dependencies

- Bubble Tea
