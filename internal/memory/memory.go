// Package memory responsible for reading, updating the memory information
package memory

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Memory struct {
	cacheDir string
}

func NewMemory(cacheDir string) *Memory {

	return &Memory{cacheDir: cacheDir}

}

func fileReader() (*os.File, error) {
	file, err := os.Open("/proc/meminfo")

	if err != nil {
		return nil, fmt.Errorf("failed to open /proc/meminfo: %w", err)
	}

	return file, nil
}

func fileParser(file *os.File) (map[string]string, error) {
	scanner := bufio.NewScanner(file)
	mpp := make(map[string]string)
	for scanner.Scan() {

		line := scanner.Text()
		idx := strings.Index(line, ":")

		if idx != -1 {
			key := strings.TrimSpace(line[:idx])
			value := strings.TrimSpace(line[idx+1:])
			mpp[key] = value

		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan the file: %w", err)
	}

	return mpp, nil

}
func fileWriter(mpp map[string]string, cacheDir string) error {
	memTotal, ok := mpp["MemTotal"]
	if !ok {
		return errors.New("cannot get memTotal from /proc/meminfo")
	}
	memAvailable, ok := mpp["MemAvailable"]
	if !ok {

		return errors.New("cannot get MemAvailable from /proc/meminfo")
	}

	// NOTE: Now memTotal and memAvailable will have kb at the end need to strip it

	idx := strings.Index(memTotal, " ")

	newMemTotal, err := strconv.Atoi(memTotal[:idx])

	if err != nil {
		return fmt.Errorf("failed to convert string to int: %w", err)
	}

	idx = strings.Index(memAvailable, " ")

	newMemAvailable, err := strconv.Atoi(memAvailable[:idx])
	if err != nil {
		return fmt.Errorf("failed to convert string to int: %w", err)
	}

	usedKb := newMemTotal - newMemAvailable
	usedGB := float64(usedKb) / float64(1024.0*1024.0)
	totalGB := float64(newMemTotal) / float64(1024.0*1024.0)

	// Step 3 Now write the usedGb and totalGb to the memory.txt on the cacheDir
	path := filepath.Join(cacheDir, "memory.txt")

	text := fmt.Appendf(nil, "🧠 %.2f / %.2f\n", usedGB, totalGB)
	err = os.WriteFile(path, text, 0600)

	if err != nil {
		return fmt.Errorf("failed to write data in memory.txt: %w", err)
	}

	return nil

}
func (mem *Memory) Update(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// Step 1 Read the /proc/meminfo

	file, err := fileReader()

	if err != nil {
		return err
	}

	// Automatic release of resource once the function ends
	defer file.Close()

	// Step 2 Parse the file
	mpp, err := fileParser(file)

	if err != nil {
		return err
	}

	// Step 3 Write the data to memory.txt
	if err := ctx.Err(); err != nil {
		return err
	}
	err = fileWriter(mpp, mem.cacheDir)

	if err != nil {
		return err
	}
	return nil
}
