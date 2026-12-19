package battery

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindBatteryDirectory(t *testing.T) {
	tests := []struct {
		name          string
		devices       map[string]string
		wantName      string
		wantBattery   bool
		missingType   string
		directoryType string
	}{
		{
			name:        "BAT0",
			devices:     map[string]string{"BAT0": "Battery\n"},
			wantName:    "BAT0",
			wantBattery: true,
		},
		{
			name:        "BAT1",
			devices:     map[string]string{"BAT1": "Battery\n"},
			wantName:    "BAT1",
			wantBattery: true,
		},
		{
			name:        "no battery",
			devices:     map[string]string{"AC": "Mains\n", "USB": "USB\n"},
			wantBattery: false,
		},
		{
			name:        "ignores AC adapter",
			devices:     map[string]string{"AC": "Mains\n", "BAT0": "Battery\n"},
			wantName:    "BAT0",
			wantBattery: true,
		},
		{
			name:        "ignores USB power supply",
			devices:     map[string]string{"USB": "USB\n", "BAT0": "Battery\n"},
			wantName:    "BAT0",
			wantBattery: true,
		},
		{
			name:        "skips entry without type file",
			devices:     map[string]string{"BAT0": "Battery\n"},
			missingType: "AC",
			wantName:    "BAT0",
			wantBattery: true,
		},
		{
			name:        "first battery",
			devices:     map[string]string{"BAT0": "Battery\n", "BAT1": "Battery\n"},
			wantName:    "BAT0",
			wantBattery: true,
		},
		{
			name:          "type file read error",
			directoryType: "BAT0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			powerSupplyPath := createPowerSupply(t, tt.devices)
			if tt.missingType != "" {
				if err := os.Mkdir(filepath.Join(powerSupplyPath, tt.missingType), 0755); err != nil {
					t.Fatalf("Mkdir() error = %v", err)
				}
			}
			if tt.directoryType != "" {
				if err := os.MkdirAll(filepath.Join(powerSupplyPath, tt.directoryType, "type"), 0755); err != nil {
					t.Fatalf("MkdirAll() error = %v", err)
				}
			}

			path, gotBattery, err := findBatteryDirectory(powerSupplyPath)
			if tt.directoryType != "" {
				if err == nil {
					t.Fatal("findBatteryDirectory() error = nil, want non-nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("findBatteryDirectory() error = %v", err)
			}
			if gotBattery != tt.wantBattery {
				t.Errorf("findBatteryDirectory() hasBattery = %t, want %t", gotBattery, tt.wantBattery)
			}
			if tt.wantName == "" {
				if path != "" {
					t.Errorf("findBatteryDirectory() path = %q, want empty path", path)
				}
			} else if got, want := filepath.Base(path), tt.wantName; got != want {
				t.Errorf("findBatteryDirectory() path = %q, want directory %q", path, want)
			}
		})
	}
}

func TestFindBatteryDirectory_MissingDirectory(t *testing.T) {
	_, _, err := findBatteryDirectory(filepath.Join(t.TempDir(), "power_supply"))
	if err == nil {
		t.Fatal("findBatteryDirectory() error = nil, want non-nil")
	}
}

func TestBatteryFileParser_ValidFile(t *testing.T) {
	file := createUevent(t, "POWER_SUPPLY_NAME=BAT0\nPOWER_SUPPLY_STATUS=Charging\nPOWER_SUPPLY_CAPACITY=85\nPOWER_SUPPLY_TECHNOLOGY=Li-ion\n")
	defer file.Close()

	got, err := batteryFileParser(file)
	if err != nil {
		t.Fatalf("batteryFileParser() error = %v", err)
	}
	if got.capacity != "85" {
		t.Errorf("batteryFileParser() capacity = %q, want %q", got.capacity, "85")
	}
	if got.status != "Charging" {
		t.Errorf("batteryFileParser() status = %q, want %q", got.status, "Charging")
	}
}

func TestBatteryFileParser_IgnoresMalformedAndUnknownLines(t *testing.T) {
	file := createUevent(t, "malformed line\nPOWER_SUPPLY_NAME=BAT0\nPOWER_SUPPLY_STATUS=Discharging\nPOWER_SUPPLY_CAPACITY=42\nPOWER_SUPPLY_UNKNOWN=value\n")
	defer file.Close()

	got, err := batteryFileParser(file)
	if err != nil {
		t.Fatalf("batteryFileParser() error = %v", err)
	}
	if got, want := got, (stats{capacity: "42", status: "Discharging"}); got != want {
		t.Errorf("batteryFileParser() = %+v, want %+v", got, want)
	}
}

func TestBatteryFileParser_MissingRequiredValue(t *testing.T) {
	tests := []struct {
		name     string
		contents string
		wantErr  string
	}{
		{
			name:     "capacity",
			contents: "POWER_SUPPLY_STATUS=Charging\n",
			wantErr:  "POWER_SUPPLY_CAPACITY",
		},
		{
			name:     "status",
			contents: "POWER_SUPPLY_CAPACITY=85\n",
			wantErr:  "POWER_SUPPLY_STATUS",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := createUevent(t, tt.contents)
			defer file.Close()

			_, err := batteryFileParser(file)
			if err == nil {
				t.Fatal("batteryFileParser() error = nil, want non-nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("batteryFileParser() error = %q, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestBatteryFileWriter_ValidStats(t *testing.T) {
	cacheDir := t.TempDir()
	if err := batteryFileWriter(stats{capacity: "85", status: "Charging"}, cacheDir); err != nil {
		t.Fatalf("batteryFileWriter() error = %v", err)
	}

	contents, err := os.ReadFile(filepath.Join(cacheDir, "battery.txt"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got, want := string(contents), "🔋 85% Charging"; got != want {
		t.Errorf("battery.txt = %q, want %q", got, want)
	}
}

func TestBatteryFileWriter_InvalidDirectory(t *testing.T) {
	cacheDir := filepath.Join(t.TempDir(), "cache")
	writeFile(t, cacheDir, "not a directory")

	if err := batteryFileWriter(stats{}, cacheDir); err == nil {
		t.Fatal("batteryFileWriter() error = nil, want non-nil")
	}
}

func TestBatteryUpdate_ValidBattery(t *testing.T) {
	powerSupplyPath := createPowerSupply(t, map[string]string{"BAT0": "Battery\n"})
	writeFile(t, filepath.Join(powerSupplyPath, "BAT0", "uevent"), "POWER_SUPPLY_STATUS=Charging\nPOWER_SUPPLY_CAPACITY=85\n")

	b := &Battery{cacheDir: t.TempDir(), powerSupplyPath: powerSupplyPath}
	if err := b.Update(t.Context()); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	contents, err := os.ReadFile(filepath.Join(b.cacheDir, "battery.txt"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got, want := string(contents), "🔋 85% Charging"; got != want {
		t.Errorf("battery.txt = %q, want %q", got, want)
	}
}

func TestBatteryUpdate_NoBattery(t *testing.T) {
	b := &Battery{cacheDir: t.TempDir(), powerSupplyPath: createPowerSupply(t, map[string]string{"AC": "Mains\n"})}
	if err := b.Update(t.Context()); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(b.cacheDir, "battery.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("battery.txt exists or Stat() error = %v, want not exist", err)
	}
}

func TestBatteryUpdate_Errors(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T, powerSupplyPath, cacheDir string)
		wantErr string
	}{
		{
			name:    "cannot open uevent",
			wantErr: "failed to open the battery file",
			setup: func(t *testing.T, powerSupplyPath, _ string) {
				if err := os.Symlink("missing-uevent", filepath.Join(powerSupplyPath, "BAT0", "uevent")); err != nil {
					t.Fatalf("Symlink() error = %v", err)
				}
			},
		},
		{
			name:    "malformed uevent",
			wantErr: "POWER_SUPPLY_CAPACITY",
			setup: func(t *testing.T, powerSupplyPath, _ string) {
				writeFile(t, filepath.Join(powerSupplyPath, "BAT0", "uevent"), "POWER_SUPPLY_STATUS=Charging\n")
			},
		},
		{
			name:    "cannot write battery file",
			wantErr: "failed to write data in battery.txt",
			setup: func(t *testing.T, powerSupplyPath, cacheDir string) {
				writeFile(t, filepath.Join(powerSupplyPath, "BAT0", "uevent"), "POWER_SUPPLY_STATUS=Charging\nPOWER_SUPPLY_CAPACITY=85\n")
				writeFile(t, cacheDir, "not a directory")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			powerSupplyPath := createPowerSupply(t, map[string]string{"BAT0": "Battery\n"})
			cacheDir := filepath.Join(t.TempDir(), "cache")
			tt.setup(t, powerSupplyPath, cacheDir)

			b := &Battery{cacheDir: cacheDir, powerSupplyPath: powerSupplyPath}
			err := b.Update(t.Context())
			if err == nil {
				t.Fatal("Update() error = nil, want non-nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Update() error = %q, want %q", err, tt.wantErr)
			}
		})
	}
}

func createPowerSupply(t *testing.T, devices map[string]string) string {
	t.Helper()

	powerSupplyPath := filepath.Join(t.TempDir(), "power_supply")
	for name, deviceType := range devices {
		writeFile(t, filepath.Join(powerSupplyPath, name, "type"), deviceType)
	}
	return powerSupplyPath
}

func createUevent(t *testing.T, contents string) *os.File {
	t.Helper()

	path := filepath.Join(t.TempDir(), "uevent")
	writeFile(t, path, contents)
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	return file
}

func writeFile(t *testing.T, path, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
