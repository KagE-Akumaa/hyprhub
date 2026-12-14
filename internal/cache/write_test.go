package cache

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileReplacesAtomically(t *testing.T) {
	path := filepath.Join(t.TempDir(), "widget.txt")
	const original = "complete original value\n"
	const replacement = "new"
	if err := WriteFile(path, []byte(original)); err != nil {
		t.Fatal(err)
	}
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	if err := WriteFile(path, []byte(replacement)); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Errorf("open reader got %q, want %q", got, original)
	}
	checkContents(t, path, replacement)
	info := onlyEntry(t, path)
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("permissions = %o, want 0600", perm)
	}
}

func TestWriteFilePartialWriteFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "widget.txt")
	const original = "original"
	if err := WriteFile(path, []byte(original)); err != nil {
		t.Fatal(err)
	}

	writeErr := errors.New("write interrupted")
	err := writeFile(path, func(file *os.File) error {
		if _, err := file.Write([]byte("prefix")); err != nil {
			return err
		}
		checkContents(t, path, original)
		return writeErr
	})
	if !errors.Is(err, writeErr) {
		t.Errorf("writeFile() error = %v, want %v", err, writeErr)
	}
	checkContents(t, path, original)
	onlyEntry(t, path)
}

func TestWriteFileMissingParent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing", "widget.txt")
	if err := WriteFile(path, []byte("new")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("WriteFile() error = %v, want missing parent", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("unexpected entries: %v", entries)
	}
}

func TestWriteFileRenameFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "widget.txt")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, []byte("new")); err == nil {
		t.Error("WriteFile() succeeded over a directory")
	}
	if !onlyEntry(t, path).IsDir() {
		t.Error("destination directory was replaced")
	}
}

func checkContents(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s = %q, want %q", path, got, want)
	}
}

func onlyEntry(t *testing.T, path string) os.FileInfo {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Fatalf("entries = %v, want only %s", entries, filepath.Base(path))
	}
	info, err := entries[0].Info()
	if err != nil {
		t.Fatal(err)
	}
	return info
}
