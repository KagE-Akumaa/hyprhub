// Package cache publishes widget files for readers.
package cache

import (
	"os"
	"path/filepath"
)

// WriteFile atomically replaces path with an owner-only file containing data.
func WriteFile(path string, data []byte) error {
	return writeFile(path, func(file *os.File) error {
		_, err := file.Write(data)
		return err
	})
}

func writeFile(path string, write func(*os.File) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".hyprhub-*")
	if err != nil {
		return err
	}

	err = write(tmp)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}
