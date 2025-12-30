# Weather CLI

A simple command-line weather application that fetches and displays current weather and forecast data using the WeatherAPI.

## Features

- Current weather conditions (temperature, feels like, wind, humidity, precipitation)
- Today's forecast (high/low temperatures)
- Support for any city worldwide via command-line arguments
- Clean, formatted output

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env`:
   ```bash
   cp .env.example .env
   ```
3. Get a free API key from [WeatherAPI.com](https://www.weatherapi.com/)
4. Add your API key to the `.env` file:
   ```
   API_KEY=your_actual_api_key_here
   ```
5. Install dependencies:
   ```bash
   go mod download
   ```

## Usage

### Default city (Milan):
```bash
go run main.go
```

### Specific city:
```bash
go run main.go London
go run main.go "New York"
go run main.go Paris
```

### Build and run:
```bash
go build -o weather
./weather Tokyo
```

## Example Output

```
========================================
Weather for London, United Kingdom
========================================

Current Weather:
  Temperature: 12.0°C (Feels like: 10.5°C)
  Condition: Partly cloudy
  Wind: 15.0 kph W
  Humidity: 72%
  Precipitation: 0.0 mm

Today's Forecast:
  Date: 2025-12-30
  High: 14.0°C
  Low: 9.0°C
  Condition: Partly cloudy
========================================
```

## API

This app uses [WeatherAPI.com](https://www.weatherapi.com/) for weather data.
