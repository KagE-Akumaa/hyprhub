package weather

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestUpdate_ValidResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"current":{"temperature_2m":21.5},"daily":{"temperature_2m_max":[25],"temperature_2m_min":[16]}}`))
	}))
	defer srv.Close()

	w := &Weather{cacheDir: t.TempDir(), forecastBaseURL: srv.URL, client: srv.Client()}
	if err := w.Update(); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	contents, err := os.ReadFile(w.cacheDir + "/weather.txt")
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got, want := string(contents), "21.5 25 16"; got != want {
		t.Errorf("weather.txt = %q, want %q", got, want)
	}
}

func TestUpdate_Non2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream unavailable", http.StatusInternalServerError)
	}))
	defer srv.Close()

	w := &Weather{cacheDir: t.TempDir(), forecastBaseURL: srv.URL, client: srv.Client()}
	err := w.Update()
	if err == nil {
		t.Fatal("Update() error = nil, want non-nil")
	}
	if !strings.Contains(err.Error(), "status 500") {
		t.Errorf("Update() error = %q, want status", err)
	}
}

func TestUpdate_MalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{not json"))
	}))
	defer srv.Close()

	w := &Weather{cacheDir: t.TempDir(), forecastBaseURL: srv.URL, client: srv.Client()}
	if err := w.Update(); err == nil {
		t.Fatal("Update() error = nil, want non-nil")
	}
}

func TestUpdate_EmptyDailyData(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"current":{"temperature_2m":21.5},"daily":{"temperature_2m_max":[],"temperature_2m_min":[]}}`))
	}))
	defer srv.Close()

	w := &Weather{cacheDir: t.TempDir(), forecastBaseURL: srv.URL, client: srv.Client()}
	err := w.Update()
	if err == nil {
		t.Fatal("Update() error = nil, want non-nil")
	}
	if !strings.Contains(err.Error(), "missing daily temperature data") {
		t.Errorf("Update() error = %q, want missing daily temperature data", err)
	}
}

func TestGeocode_Non2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream unavailable", http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, _, err := geocode("x", srv.Client(), srv.URL)
	if err == nil {
		t.Fatal("geocode() error = nil, want non-nil")
	}
	if !strings.Contains(err.Error(), "status 500") {
		t.Errorf("geocode() error = %q, want status", err)
	}
}
