package weather

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

const validGeocodeResponse = `{"results":[{"latitude":12.34,"longitude":56.78}]}`
const validForecastResponse = `{"current":{"temperature_2m":21.5},"daily":{"temperature_2m_max":[25],"temperature_2m_min":[16]}}`

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func newTestWeather(t *testing.T, handler http.Handler) (*Weather, *httptest.Server) {
	t.Helper()

	srv := httptest.NewServer(handler)
	w, err := NewWeather(t.TempDir(), "test-city")
	if err != nil {
		srv.Close()
		t.Fatalf("NewWeather() error = %v", err)
	}
	w.client = srv.Client()
	w.geocodeBaseURL = srv.URL + "/geocode"
	w.forecastBaseURL = srv.URL + "/forecast"
	return w, srv
}

func TestNewWeather_DoesNotRequestOrInitializeCoordinates(t *testing.T) {
	requests := 0
	originalTransport := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		requests++
		t.Fatal("NewWeather() made an HTTP request")
		return nil, nil
	})
	defer func() { http.DefaultTransport = originalTransport }()

	w, err := NewWeather(t.TempDir(), "test-city")
	if err != nil {
		t.Fatalf("NewWeather() error = %v", err)
	}
	if w == nil {
		t.Fatal("NewWeather() = nil, want valid Weather")
	}
	if w.coordinates != nil {
		t.Errorf("coordinates = %#v, want nil", w.coordinates)
	}
	if w.client == nil {
		t.Error("client = nil, want initialized HTTP client")
	}
	if got, want := requests, 0; got != want {
		t.Errorf("HTTP requests = %d, want %d", got, want)
	}
}

func TestUpdate_GeocodesOnceCachesCoordinatesAndFetchesForecast(t *testing.T) {
	geocodeCalls := 0
	forecastCalls := 0
	w, srv := newTestWeather(t, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/geocode":
			geocodeCalls++
			if got, want := r.URL.Query().Get("name"), "test-city"; got != want {
				t.Errorf("geocode name = %q, want %q", got, want)
			}
			_, _ = rw.Write([]byte(validGeocodeResponse))
		case "/forecast":
			forecastCalls++
			query := r.URL.Query()
			if got, want := query.Get("latitude"), "12.34"; got != want {
				t.Errorf("forecast latitude = %q, want %q", got, want)
			}
			if got, want := query.Get("longitude"), "56.78"; got != want {
				t.Errorf("forecast longitude = %q, want %q", got, want)
			}
			_, _ = rw.Write([]byte(validForecastResponse))
		default:
			http.NotFound(rw, r)
		}
	}))
	defer srv.Close()

	if err := w.Update(t.Context()); err != nil {
		t.Fatalf("first Update() error = %v", err)
	}
	if w.coordinates == nil {
		t.Fatal("coordinates = nil after successful geocoding")
	}
	if err := w.Update(t.Context()); err != nil {
		t.Fatalf("second Update() error = %v", err)
	}
	if got, want := geocodeCalls, 1; got != want {
		t.Errorf("geocode requests = %d, want %d", got, want)
	}
	if got, want := forecastCalls, 2; got != want {
		t.Errorf("forecast requests = %d, want %d", got, want)
	}

	contents, err := os.ReadFile(w.cacheDir + "/weather.txt")
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got, want := string(contents), "21.5 25 16"; got != want {
		t.Errorf("weather.txt = %q, want %q", got, want)
	}
}

func TestUpdate_RetriesGeocodingAfterStartupFailure(t *testing.T) {
	geocodeAvailable := false
	geocodeCalls := 0
	w, srv := newTestWeather(t, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/geocode":
			geocodeCalls++
			if !geocodeAvailable {
				http.Error(rw, "upstream unavailable", http.StatusServiceUnavailable)
				return
			}
			_, _ = rw.Write([]byte(validGeocodeResponse))
		case "/forecast":
			_, _ = rw.Write([]byte(validForecastResponse))
		default:
			http.NotFound(rw, r)
		}
	}))
	defer srv.Close()

	if w.coordinates != nil {
		t.Fatal("NewWeather() initialized coordinates before Update()")
	}
	if err := w.Update(t.Context()); err == nil {
		t.Fatal("first Update() error = nil, want geocoding failure")
	}
	if w.coordinates != nil {
		t.Error("coordinates initialized after failed geocoding")
	}

	geocodeAvailable = true
	if err := w.Update(t.Context()); err != nil {
		t.Fatalf("second Update() error = %v", err)
	}
	if got, want := geocodeCalls, 2; got != want {
		t.Errorf("geocode requests = %d, want %d", got, want)
	}
	contents, err := os.ReadFile(w.cacheDir + "/weather.txt")
	if err != nil {
		t.Fatalf("ReadFile() after recovery error = %v", err)
	}
	if got, want := string(contents), "21.5 25 16"; got != want {
		t.Errorf("weather.txt after recovery = %q, want %q", got, want)
	}
}

func TestUpdate_ForecastFailureAfterSuccessfulGeocoding(t *testing.T) {
	w, srv := newTestWeather(t, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/geocode" {
			_, _ = rw.Write([]byte(validGeocodeResponse))
			return
		}
		http.Error(rw, "upstream unavailable", http.StatusInternalServerError)
	}))
	defer srv.Close()

	err := w.Update(t.Context())
	if err == nil {
		t.Fatal("Update() error = nil, want forecast failure")
	}
	if !strings.Contains(err.Error(), "status 500") {
		t.Errorf("Update() error = %q, want status 500", err)
	}
	if w.coordinates == nil {
		t.Error("coordinates = nil, want successful geocoding to be cached")
	}
}

func TestUpdate_MalformedGeocodingResponse(t *testing.T) {
	w, srv := newTestWeather(t, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/geocode" {
			_, _ = rw.Write([]byte("{not json"))
			return
		}
		http.NotFound(rw, r)
	}))
	defer srv.Close()

	if err := w.Update(t.Context()); err == nil {
		t.Fatal("Update() error = nil, want malformed geocoding response error")
	}
	if w.coordinates != nil {
		t.Error("coordinates initialized from malformed geocoding response")
	}
}

func TestUpdate_MalformedForecastResponse(t *testing.T) {
	w, srv := newTestWeather(t, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/geocode" {
			_, _ = rw.Write([]byte(validGeocodeResponse))
			return
		}
		_, _ = rw.Write([]byte("{not json"))
	}))
	defer srv.Close()

	if err := w.Update(t.Context()); err == nil {
		t.Fatal("Update() error = nil, want malformed forecast response error")
	}
}

func TestUpdate_EmptyDailyData(t *testing.T) {
	w, srv := newTestWeather(t, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/geocode" {
			_, _ = rw.Write([]byte(validGeocodeResponse))
			return
		}
		_, _ = rw.Write([]byte(`{"current":{"temperature_2m":21.5},"daily":{"temperature_2m_max":[],"temperature_2m_min":[]}}`))
	}))
	defer srv.Close()

	err := w.Update(t.Context())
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

	_, err := geocode(t.Context(), "x", srv.Client(), srv.URL)
	if err == nil {
		t.Fatal("geocode() error = nil, want non-nil")
	}
	if !strings.Contains(err.Error(), "status 500") {
		t.Errorf("geocode() error = %q, want status", err)
	}
}

func TestUpdateCancelsInFlightRequest(t *testing.T) {
	for _, endpoint := range []string{"geocode", "forecast"} {
		t.Run(endpoint, func(t *testing.T) {
			started := make(chan struct{})
			canceled := make(chan struct{})
			w, srv := newTestWeather(t, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/"+endpoint {
					t.Errorf("unexpected request to %s", r.URL.Path)
					http.NotFound(rw, r)
					return
				}
				close(started)
				select {
				case <-r.Context().Done():
					close(canceled)
				case <-time.After(5 * time.Second):
					t.Error("server timed out waiting for request cancellation")
				}
			}))
			defer srv.Close()
			if endpoint == "forecast" {
				w.coordinates = &Location{Latitude: 12.34, Longitude: 56.78}
			}

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			result := make(chan error, 1)
			go func() { result <- w.Update(ctx) }()
			select {
			case <-started:
				cancel()
			case <-time.After(2 * time.Second):
				t.Fatal("request did not reach server")
			}
			select {
			case err := <-result:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("Update() error = %v, want context.Canceled", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("Update did not return after cancellation")
			}
			select {
			case <-canceled:
			case <-time.After(2 * time.Second):
				t.Fatal("server did not observe cancellation")
			}
			if _, err := os.Stat(w.cacheDir + "/weather.txt"); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("expected no weather cache, stat error = %v", err)
			}
		})
	}
}
