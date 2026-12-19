// Package battery responsible for reading, updating the battery information
package battery

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type stats struct {
	capacity string
	status   string
}
type Battery struct {
	cacheDir        string
	powerSupplyPath string
}

func NewBattery(cacheDir string) *Battery {

	return &Battery{cacheDir: cacheDir,
		powerSupplyPath: "/sys/class/power_supply/",
	}
}
func batteryFileReader(powerSupplyPath string) (*os.File, error) {
	file, err := os.Open(powerSupplyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open the battery file: %w", err)
	}

	return file, nil

}
func batteryFileParser(file *os.File) (stats, error) {
	scanner := bufio.NewScanner(file)
	mpp := make(map[string]string)
	for scanner.Scan() {

		line := scanner.Text()
		idx := strings.Index(line, "=")

		if idx != -1 {
			key := strings.TrimSpace(line[:idx])
			value := strings.TrimSpace(line[idx+1:])
			mpp[key] = value
		}
	}

	if err := scanner.Err(); err != nil {
		return stats{}, fmt.Errorf("failed to scan the file: %w", err)
	}

	// Step 3 Extract the capacity and status from the map

	stat := stats{}

	if val, ok := mpp["POWER_SUPPLY_CAPACITY"]; ok {
		stat.capacity = val
	} else {
		return stats{}, errors.New("cannot get POWER_SUPPLY_CAPACITY")
	}

	if val, ok := mpp["POWER_SUPPLY_STATUS"]; ok {
		stat.status = val
	} else {
		return stats{}, errors.New("cannot get POWER_SUPPLY_STATUS")
	}

	return stat, nil

}
func batteryFileWriter(stats stats, cacheDir string) error {
	path := filepath.Join(cacheDir, "battery.txt")
	text := "🔋 " + stats.capacity + "% " + stats.status

	err := os.WriteFile(path, []byte(text), 0600)

	if err != nil {
		return fmt.Errorf("failed to write data in battery.txt: %w", err)
	}

	return nil
}

func findBatteryDirectory(batteryPath string) (string, bool, error) {

	// Goal: Find the directory where the type is battery

	// Step 1 get the directories inside batteryPath
	entries, err := os.ReadDir(batteryPath)

	if err != nil {
		return "", false, fmt.Errorf("failed to read the batteryPath: %q, %w", batteryPath, err)
	}

	for _, entry := range entries {
		// Step 2 Get the directory name
		dirName := filepath.Join(batteryPath, entry.Name())
		// Step 3 Make the path for the type file
		typeFilePath := filepath.Join(dirName, "type")

		// NOTE: Used os.ReadFile() because type is a small file
		typeFile, err := os.ReadFile(typeFilePath)
		if err != nil {
			// NOTE: Skip entries that don't expose a type attribute.
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return "", false, fmt.Errorf("failed to open the file: %q, %w", typeFilePath, err)
		}

		// Step 4 Compare the content of type file
		if strings.TrimSpace(string(typeFile)) == "Battery" {
			// NOTE: This API returns on the first "Battery" match
			return dirName, true, nil
		}
	}
	return "", false, nil
}

func (battery *Battery) Update(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	// Step 1 Discover available power supply devices.
	powerSupply, hasBattery, err := findBatteryDirectory(battery.powerSupplyPath)
	if err != nil {
		return err
	}
	// No battery was discovered. This is expected on desktops and some virtual machines.
	if !hasBattery {
		return nil
	}

	ueventPath := filepath.Join(powerSupply, "uevent")
	file, err := batteryFileReader(ueventPath)

	if err != nil {
		return err
	}

	defer file.Close()

	// Step 3 Parse the file
	stats, err := batteryFileParser(file)

	if err != nil {
		return err
	}

	// Step 4 Write the stats into the battery.txt
	if err := ctx.Err(); err != nil {
		return err
	}
	err = batteryFileWriter(stats, battery.cacheDir)

	if err != nil {
		return err
	}

	return nil
}
