// Package app responsible for initialzation and running the modules
package app

import (
	"fmt"
	"hyprhub/internal/battery"
	"hyprhub/internal/memory"
	"hyprhub/internal/module"
	"hyprhub/internal/scheduler"
	"hyprhub/internal/wallpaper"
	"hyprhub/internal/weather"
	"os"
	"path/filepath"
	"time"
)

type Application struct {
	cacheDir string
	modules  []module.Module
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
	// NOTE: This is temporary
	wallPath := "/home/akumaa/Wallpapers"
	wallpaper, err := wallpaper.NewWallpaper(path, wallPath)

	if err != nil {
		return nil, fmt.Errorf("failed to create wallpaper object: %w", err)
	}
	var modules []module.Module
	modules = append(modules, memory.NewMemory(path), battery.NewBattery(path), weather, wallpaper)
	return &Application{
		cacheDir: path,
		modules:  modules,
	}, nil
}

func (app *Application) Run() error {
	fmt.Println("hyprhub started")
	fmt.Println(app.cacheDir)

	// create a scheduler
	// NOTE: time.Interval is initially in nanosecods
	sched, err := scheduler.NewScheduler(app.modules, 3*time.Second)
	if err != nil {
		return fmt.Errorf("failed to create scheduler: %w", err)
	}

	if err := sched.Run(); err != nil {
		return fmt.Errorf("failed to run scheduler: %w", err)
	}

	return nil
}
