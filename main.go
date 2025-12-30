package main

import (
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"weather_cli/models"
)

func loadEnv() string {
	path, rerr := os.Getwd()
	if rerr != nil {
		panic(rerr)
	}
	err := godotenv.Load(path + "/.env")
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
	return os.Getenv("API_KEY")

}

func getData(myWeatherAPIKEY string, city string) ([]byte, error) {
	requestSlice := []string{"http://api.weatherapi.com/v1/forecast.json?key=", myWeatherAPIKEY, "&q=", url.QueryEscape(city), "&days=1&aqi=no&alerts=no"}
	requestURL := strings.Join(requestSlice, "")

	res, errRequest := http.Get(requestURL)
	if errRequest != nil {
		return nil, errRequest
	}
	defer res.Body.Close()

	body, errBody := io.ReadAll(res.Body)
	if errBody != nil {
		return nil, errBody
	}

	if res.StatusCode > 299 {
		return nil, fmt.Errorf("response failed with status code: %d and body: %s", res.StatusCode, body)
	}

	return body, nil
}

func main() {
	city := "Milan"
	if len(os.Args) > 1 {
		city = strings.Join(os.Args[1:], " ")
	}

	apiKey := loadEnv()
	body, errBody := getData(apiKey, city)
	if errBody != nil {
		log.Fatalf("error reading response: %v", errBody)
	}
	var wdata models.WeatherData
	if json_err := json.Unmarshal([]byte(body), &wdata); json_err != nil {
		log.Fatal(json_err)
	}

	fmt.Println("========================================")
	fmt.Printf("Weather for %s, %s\n", wdata.Location.Name, wdata.Location.Country)
	fmt.Println("========================================")
	fmt.Println("\nCurrent Weather:")
	fmt.Printf("  Temperature: %.1f°C (Feels like: %.1f°C)\n", wdata.Current.TempC, wdata.Current.FeelslikeC)
	fmt.Printf("  Condition: %s\n", wdata.Current.Condition.Text)
	fmt.Printf("  Wind: %.1f kph %s\n", wdata.Current.WindKph, wdata.Current.WindDir)
	fmt.Printf("  Humidity: %d%%\n", wdata.Current.Humidity)
	fmt.Printf("  Precipitation: %.1f mm\n", wdata.Current.PrecipMm)

	if len(wdata.Forecast.Forecastday) > 0 {
		forecast := wdata.Forecast.Forecastday[0]
		fmt.Println("\nToday's Forecast:")
		fmt.Printf("  Date: %s\n", forecast.Date)
		fmt.Printf("  High: %.1f°C\n", forecast.Day.MaxtempC)
		fmt.Printf("  Low: %.1f°C\n", forecast.Day.MintempC)
		fmt.Printf("  Condition: %s\n", forecast.Day.Condition.Text)
	}
	fmt.Println("========================================")
}
