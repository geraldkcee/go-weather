package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type WeatherResponse struct {
	Name string `json:"name"`
	Main struct {
		Temp     float64 `json:"temp"`
		Humidity int     `json:"humidity"`
	} `json:"main"`
	Weather []struct {
		Description string `json:"description"`
	} `json:"weather"`
}

func main() {
	err := godotenv.Load()
	apiKey := os.Getenv("WEATHER_API_KEY")
	
	cityPtr := flag.String("city", "Lagos", "The city to check weather for")
	flag.Parse()


	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s", *cityPtr, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf(" Network Error: Unable to connect to the server: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close() 

	if resp.StatusCode == http.StatusUnauthorized {
		fmt.Println(" API Error: Your API key is invalid or unauthorized!")
		os.Exit(1)
	}
	
	if resp.StatusCode == http.StatusNotFound {
		fmt.Printf(" Input Error: The city '%s' could not be found.\n", *cityPtr)
		os.Exit(1)
	}

	var data WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		fmt.Printf(" Data Error: Failed to parse incoming JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n📡 LIVE WEATHER REPORT")
	fmt.Println("---------------------------------")
	fmt.Printf(" Location:    %s\n", data.Name)
	fmt.Printf(" Temperature: %.1f°C\n", data.Main.Temp)
	fmt.Printf(" Humidity:    %d%%\n", data.Main.Humidity)
	fmt.Printf(" Condition:   %s\n", data.Weather[0].Description)
	fmt.Println("---------------------------------")
}
