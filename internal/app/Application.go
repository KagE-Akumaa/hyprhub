// Package app responsible for initialzation and running the modules
package app

import (
	"fmt"
	"hyprhub/internal/battery"
	"hyprhub/internal/memory"
	"hyprhub/internal/weather"
	"os"
	"path/filepath"
)

type Application struct {
	cacheDir string
	memory   *memory.Memory
	battery  *battery.Battery
	weather  *weather.Weather
}

func NewApplication() (*Application, error) {

	// NOTE: os.UserCacheDir() will give us the location for cache directory or error if occured
	dirr, err := os.UserCacheDir()

	if err != nil {
		return nil, fmt.Errorf("failed to get cache directory: %w", err)
	}

	// NOTE: Now join the directory path with our directory so that we can create a new one later also filepath.Join() will consider the underlying operating system and accordingly joins the path

	// NOTE: filepath.Join() will join from left to right
	path := filepath.Join(dirr, "hyprhub")

	// Step 3 Now create the directory using MkdirAll

	err = os.MkdirAll(path, 0700)

	if err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	city := "Shimla"
	weather, err := weather.NewWeather(path, city)

	if err != nil {
		return nil, fmt.Errorf("failed to create weather object: %w", err)
	}

	// Step 4 Create the modules for initialzation
	return &Application{
		cacheDir: path,
		memory:   memory.NewMemory(path),
		battery:  battery.NewBattery(path),
		weather:  weather,
	}, nil
}

func (app *Application) Run() {
	fmt.Println("hyprhub started")
	fmt.Println(app.cacheDir)

	err := app.memory.Update()

	if err != nil {
		fmt.Println(err)
		return
	}

	err = app.battery.Update()

	if err != nil {
		fmt.Println(err)
		return
	}

	err = app.weather.Update()

	if err != nil {
		fmt.Println(err)
		return
	}

}
