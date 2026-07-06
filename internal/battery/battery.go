// Package battery responsible for reading, updating the battery information
package battery

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type stats struct {
	capacity string
	status   string
}
type Battery struct {
	cacheDir string
}

func NewBattery(cacheDir string) *Battery {

	return &Battery{cacheDir: cacheDir}
}
func batteryFileReader() (*os.File, error) {
	file, err := os.Open("/sys/class/power_supply/BAT1/uevent")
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
func (battery *Battery) Update() error {
	// Step 1 Read the /sys/class/power_supply/BAT1/uevent

	file, err := batteryFileReader()

	if err != nil {
		return err
	}

	defer file.Close()
	// Step 2 Parse the file

	stats, err := batteryFileParser(file)

	if err != nil {
		return err
	}

	// Step 4 Write the stats into the battery.txt
	err = batteryFileWriter(stats, battery.cacheDir)

	if err != nil {
		return err
	}

	return nil
}
