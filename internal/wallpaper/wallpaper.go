// Package wallpaper responsible for getting wallpaper and updating the wallpaper cache file
package wallpaper

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
)

type Wallpaper struct {
	cacheDir         string
	wallpaperDirPath string
	lastWallpaper    string
	wallArray        []string
}

func getWallpaper(wallpaperDirPath string) ([]string, error) {

	var wallArray []string

	// read it and put in etries
	entries, err := os.ReadDir(wallpaperDirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read the wallpaper directory: %w", err)
	}

	for _, entry := range entries {

		if entry.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(entry.Name()))

		if ext == ".jpg" || ext == ".png" || ext == ".jpeg" {
			fullPath := filepath.Join(wallpaperDirPath, entry.Name())

			wallArray = append(wallArray, fullPath)
		}

	}
	return wallArray, nil
}
func NewWallpaper(cacheDir string, wallpaperDirPath string) (*Wallpaper, error) {
	// Step 1 to verify the wallpaperDirPath is valid

	// Step 1 get info about the path
	info, err := os.Stat(wallpaperDirPath)

	// Step 2 check if it does not exists or have permission issues
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("wallpaper directory %q does not exist: %w", wallpaperDirPath, err)
		}
		fmt.Printf("Path is invalid or inaccessible: %v\n", err)
		return nil, err
	}
	//Step 3 Verify if it's a directory or a regular file
	if !info.IsDir() {
		return nil, fmt.Errorf("path %q is not a directory", wallpaperDirPath)
	}
	wallArray, err := getWallpaper(wallpaperDirPath)
	if err != nil {
		return nil, err
	}
	if len(wallArray) == 0 {
		return nil, errors.New("no wallpapers found")
	}
	return &Wallpaper{
		cacheDir:         cacheDir,
		wallpaperDirPath: wallpaperDirPath,
		wallArray:        wallArray,
	}, nil

}

// helper function to choose a random wallpaper
func chooseWallpaper(wallArray []string) string {
	min := 0
	max := len(wallArray)

	result := min + rand.IntN(max-min)

	wallpaper := wallArray[result]
	return wallpaper

}

// helper function to write in .cache/wallpaper.txt
func fileWriter(cacheDir string, data string) error {
	path := filepath.Join(cacheDir, "wallpaper.txt")

	err := os.WriteFile(path, []byte(data), 0600)

	if err != nil {
		return fmt.Errorf("failed to write data in wallpaper.txt: %w", err)
	}
	return nil
}
func (wall *Wallpaper) Update(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	wallpaper := chooseWallpaper(wall.wallArray)
	if len(wall.wallArray) > 1 {
		for wall.lastWallpaper == wallpaper {
			wallpaper = chooseWallpaper(wall.wallArray)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	err := fileWriter(wall.cacheDir, wallpaper)

	if err != nil {
		return err
	}
	wall.lastWallpaper = wallpaper
	return nil
}
