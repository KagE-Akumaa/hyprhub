// Package app responsible for initialzation and running the modules
package app

import (
	"fmt"
	"hyprhub/internal/battery"
	"hyprhub/internal/memory"
	"hyprhub/internal/weather"
	"os"
	"path/filepath"
	"sync"
)

type Module interface {
	Update() error
}

type Application struct {
	cacheDir string
	modules  []Module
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

	// Step 4 Create the modules for initialzation
	city := "Shimla"
	weather, err := weather.NewWeather(path, city)

	if err != nil {
		return nil, fmt.Errorf("failed to create weather object: %w", err)
	}
	var modules []Module
	modules = append(modules, memory.NewMemory(path), battery.NewBattery(path), weather)
	return &Application{
		cacheDir: path,
		modules:  modules,
	}, nil
}
func updateModule(wg *sync.WaitGroup, module Module) {
	// Step 3 use defer to decrement the counter
	defer wg.Done()

	if err := module.Update(); err != nil {
		fmt.Printf("module update failed: %v\n", err)
	}

}
func (app *Application) Run() {
	fmt.Println("hyprhub started")
	fmt.Println(app.cacheDir)

	var wg sync.WaitGroup

	for _, module := range app.modules {

		// Step 1 Increment the counter
		wg.Add(1)

		// Step 2 Define the function
		go updateModule(&wg, module)

	}
	// Step 4 Wait for the counter to reach 0
	wg.Wait()
}
