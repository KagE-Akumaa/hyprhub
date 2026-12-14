// Package weather contains weather information for the user's city from the config file
package weather

import (
	"encoding/json"
	"fmt"
	"hyprhub/internal/cache"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"time"
)

// NOTE: encoding/json can only set exported fields.

// Location struct used to get he latitude and longitude from json This means Lotitude and Longitude are fields of type float64 which corresponds to the json latitude and longitude
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
type GeoResponse struct {
	Results []Location `json:"results"`
}
type CurrentTemp struct {
	Temperature float64 `json:"temperature_2m"`
}
type MinMaxTemp struct {
	MaxTemp []float64 `json:"temperature_2m_max"`
	MinTemp []float64 `json:"temperature_2m_min"`
}
type WeatherResponse struct {
	Current      CurrentTemp `json:"current"`
	MinMaxResult MinMaxTemp  `json:"daily"`
}

type Weather struct {
	cacheDir string
	city     string

	coordinates *Location

	client *http.Client

	forecastBaseURL string
	geocodeBaseURL  string
}

func geocode(city string, client *http.Client, baseURL string) (*Location, error) {

	// Step 1 Make a base url url.Parse() will parse a raw url into a structured url
	base, _ := url.Parse(baseURL)

	// Step 2 Add the query parameters url.Values is a map of key value pairs
	params := url.Values{}
	params.Add("name", city)
	params.Add("count", "1")
	params.Add("language", "en")
	params.Add("format", "json")

	// Step 3 Attach parameters to the base url
	base.RawQuery = params.Encode()

	// Step 4 Extract the url
	url := base.String()

	// Step 5 Make a get request on the url
	res, err := client.Get(url)

	if err != nil {
		return nil, fmt.Errorf("failed to get latitude and longitude: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("geocoding request failed: status %d: %s", res.StatusCode, responseSnippet(res.Body))
	}
	var geo GeoResponse
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&geo)

	if err != nil {
		return nil, fmt.Errorf("failed to get latitude and longitude: %w", err)
	}

	if len(geo.Results) != 0 {
		return &geo.Results[0], nil
	}

	return nil, fmt.Errorf("city %q not found", city)

}
func NewWeather(cacheDir string, city string) (*Weather, error) {
	// Initialize the http client
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	return &Weather{
		cacheDir:        cacheDir,
		city:            city,
		client:          client,
		forecastBaseURL: "https://api.open-meteo.com/v1/forecast",
		geocodeBaseURL:  "https://geocoding-api.open-meteo.com/v1/search",
	}, nil
}

func (weather *Weather) Update() error {
	// Step 1 geocode if coordinates are unavailable
	if weather.coordinates == nil {
		// Get the latitude and longitude for the city
		location, err := geocode(weather.city, weather.client, weather.geocodeBaseURL)
		if err != nil {
			return fmt.Errorf("failed to get latitude and longitude: %w", err)
		}

		weather.coordinates = location

	}
	// Step 2 Build the base Url
	base, _ := url.Parse(weather.forecastBaseURL)
	// https://api.open-meteo.com/v1/forecast?latitude=31.1044&longitude=77.1666&daily=temperature_2m_max,temperature_2m_min&current=temperature_2m&timezone=auto&forecast_days=1

	// Step 2 Add the query parameters url.Values is a map of key value pairs
	params := url.Values{}
	params.Add("latitude", strconv.FormatFloat(weather.coordinates.Latitude, 'f', -1, 64))
	params.Add("longitude", strconv.FormatFloat(weather.coordinates.Longitude, 'f', -1, 64))
	params.Add("daily", "temperature_2m_max,temperature_2m_min")
	params.Add("current", "temperature_2m")
	params.Add("timezone", "auto")
	params.Add("forecast_days", "1")

	// Step 3 Attach parameters to the base url
	base.RawQuery = params.Encode()

	// Step 4 Extract the url
	url := base.String()

	// Step 5 Make a get request
	res, err := weather.client.Get(url)

	if err != nil {
		return fmt.Errorf("failed to get weather information: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("weather request failed: status %d: %s", res.StatusCode, responseSnippet(res.Body))
	}

	var weatherResult WeatherResponse
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&weatherResult)

	if err != nil {
		return fmt.Errorf("failed to load weather information: %w", err)
	}
	if len(weatherResult.MinMaxResult.MaxTemp) == 0 || len(weatherResult.MinMaxResult.MinTemp) == 0 {
		return fmt.Errorf("weather response missing daily temperature data")
	}

	// Step 6 Write this data in a file

	path := filepath.Join(weather.cacheDir, "weather.txt")

	// Using %g to print the numbers cleanly without trailing zeros
	text := fmt.Sprintf("%g %g %g",
		weatherResult.Current.Temperature,
		weatherResult.MinMaxResult.MaxTemp[0],
		weatherResult.MinMaxResult.MinTemp[0],
	)

	err = cache.WriteFile(path, []byte(text))

	if err != nil {
		return fmt.Errorf("failed to write data in weather.txt: %w", err)
	}

	return nil
}

func responseSnippet(body io.Reader) string {
	if body == nil {
		return ""
	}
	snippet, _ := io.ReadAll(io.LimitReader(body, 512))
	return string(snippet)
}
