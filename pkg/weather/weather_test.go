package weather

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFormatTemperature(t *testing.T) {
	c := float32(20.0)
	cStr := FormatTemperature(c, false)
	if cStr != "20°C" {
		t.Errorf("expected 20°C, got %s", cStr)
	}

	fStr := FormatTemperature(c, true)
	if fStr != "68°F" {
		t.Errorf("expected 68°F, got %s", fStr)
	}

	cZero := float32(0.0)
	fZero := FormatTemperature(cZero, true)
	if fZero != "32°F" {
		t.Errorf("expected 32°F for 0C, got %s", fZero)
	}
}

func TestWeatherService(t *testing.T) {
	svc := NewService()
	snap := svc.GetWeather("beijing")
	if snap.CityID != "beijing" || snap.TempCelsius <= 0 {
		t.Errorf("unexpected weather snapshot: %+v", snap)
	}

	// Test fallback generation for non-preset city
	snapCustom := svc.GetWeather("custom-city-xyz")
	if snapCustom.CityID != "custom-city-xyz" || snapCustom.Icon == "" {
		t.Errorf("unexpected custom snapshot: %+v", snapCustom)
	}

	// Test WMO code parser
	cond, icon := parseWMOCode(0)
	if cond != ConditionSunny || icon != "☀️" {
		t.Errorf("expected Sunny for WMO code 0, got %v %s", cond, icon)
	}
	condRain, iconRain := parseWMOCode(63)
	if condRain != ConditionRainy || iconRain != "🌧️" {
		t.Errorf("expected Rainy for WMO code 63, got %v %s", condRain, iconRain)
	}

	// Test CoordResolver injection and EnsureFresh (isolated via local httptest server)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"current":{"temperature_2m":21.5,"relative_humidity_2m":48,"weather_code":0,"wind_speed_10m":11.2}}`))
	}))
	defer srv.Close()
	svc.baseURL = srv.URL

	svc.SetCoordResolver(func(cityID string) (float64, float64, bool) {
		if cityID == "beijing" {
			return 39.9042, 116.4074, true
		}
		return 0, 0, false
	})
	done := make(chan struct{}, 1)
	snapBeijing := svc.EnsureFresh("beijing", func() {
		select {
		case done <- struct{}{}:
		default:
		}
	})
	if snapBeijing.CityID != "beijing" {
		t.Fatalf("expected beijing snapshot, got %+v", snapBeijing)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for mock weather fetch")
	}
}

func TestWeatherFailureBackoff(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	svc := NewService()
	svc.baseURL = srv.URL

	svc.EnsureFreshCoords("backoff-city", 39.9042, 116.4074, nil)

	// Wait until background fetch finishes and records backoff
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		svc.mu.RLock()
		inFlight := svc.inFlight["backoff-city"]
		retryAt := svc.nextRetryAt["backoff-city"]
		svc.mu.RUnlock()
		if !inFlight && !retryAt.IsZero() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 failed attempt, got %d", got)
	}

	// Immediate follow-up calls must be suppressed by backoff
	svc.EnsureFreshCoords("backoff-city", 39.9042, 116.4074, nil)
	svc.TriggerFetchCoordsAsync("backoff-city", 39.9042, 116.4074, nil)
	time.Sleep(25 * time.Millisecond)

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected backoff to suppress retries, got %d calls", got)
	}
}

func TestWeatherHTTPSDowngradeBlocked(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://example.com/downgraded", http.StatusFound)
	}))
	defer srv.Close()

	svc := NewService()
	client := srv.Client()
	client.CheckRedirect = blockHTTPSDowngrade
	svc.httpClient = client
	svc.baseURL = srv.URL

	_, err := svc.fetchOpenMeteo("beijing", 39.9042, 116.4074)
	if err == nil {
		t.Fatal("expected HTTPS->HTTP redirect to be blocked")
	}
	if !strings.Contains(err.Error(), "blocked insecure redirect") {
		t.Fatalf("expected blocked insecure redirect error, got: %v", err)
	}
}
