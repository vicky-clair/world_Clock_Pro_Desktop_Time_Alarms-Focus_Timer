package iploc

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMaskIP(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"45.129.228.101", "45.129.***.101"},
		{"192.168.1.1", "192.168.***.1"},
		{"10.0.0.1", "10.0.***.1"},
		{"2001:0db8:85a3:0000:0000:8a2e:0370:7334", "2001:0db8:****:7334"},
		{"invalid", "invalid"},
		{"", ""},
	}

	for _, tt := range tests {
		got := MaskIP(tt.input)
		if got != tt.expected {
			t.Errorf("MaskIP(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestFormatBadge(t *testing.T) {
	info := Info{
		IP:          "45.129.228.101",
		Country:     "新加坡",
		CountryCode: "SG",
		City:        "新加坡",
		IsSuccess:   true,
	}

	badgeZH := info.FormatBadge("zh")
	if !strings.Contains(badgeZH, "新加坡") || !strings.Contains(badgeZH, "45.129.228.101") {
		t.Errorf("unexpected badgeZH: %s", badgeZH)
	}

	badgeEN := info.FormatBadge("en")
	if !strings.Contains(badgeEN, "IP Country") {
		t.Errorf("unexpected badgeEN: %s", badgeEN)
	}

	badgeJA := info.FormatBadge("ja")
	if !strings.Contains(badgeJA, "IP の国") {
		t.Errorf("unexpected badgeJA: %s", badgeJA)
	}

	// Unsuccessful info returns empty string
	infoFail := Info{IsSuccess: false}
	if infoFail.FormatBadge("zh") != "" {
		t.Errorf("expected empty badge for failed info")
	}
}

func TestServiceMockFetch(t *testing.T) {
	svc := NewService()
	svc.SetMockFetcher(func(lang string) (Info, error) {
		country := "中国"
		if lang == "en" {
			country = "China"
		}
		return Info{
			IP:          "120.244.11.22",
			Country:     country,
			CountryCode: "CN",
			City:        "上海",
			Latitude:    31.2304,
			Longitude:   121.4737,
			IsSuccess:   true,
		}, nil
	})

	var updated bool
	notifyChan := make(chan struct{})
	info := svc.EnsureFresh("zh", func() {
		updated = true
		close(notifyChan)
	})

	// First synchronous call returns empty before background completes
	if info.IsSuccess {
		t.Errorf("expected initial call to return zero info before completion")
	}

	select {
	case <-notifyChan:
	case <-time.After(2 * time.Second):
		t.Fatal("mock fetch timed out")
	}

	fresh := svc.Info()
	if !fresh.IsSuccess {
		t.Fatal("expected fresh info to be marked success")
	}
	if fresh.Country != "中国" || fresh.City != "上海" {
		t.Fatalf("expected country 中国 city 上海, got %s %s", fresh.Country, fresh.City)
	}
	if !updated {
		t.Fatal("expected onUpdate callback to be invoked")
	}
}

func TestIPLocHTTPSDowngradeBlocked(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://example.com/downgraded", http.StatusFound)
	}))
	defer srv.Close()

	svc := NewService()
	client := srv.Client()
	client.CheckRedirect = blockHTTPSDowngrade
	svc.httpClient = client
	svc.endpointURL = srv.URL

	_, err := svc.doFetch("en")
	if err == nil {
		t.Fatal("expected HTTPS->HTTP redirect to be blocked")
	}
	if !strings.Contains(err.Error(), "blocked insecure redirect") {
		t.Fatalf("expected blocked insecure redirect error, got: %v", err)
	}
}

func TestIPLocOversizedResponseRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(strings.Repeat("a", maxIPResponseBytes+128)))
	}))
	defer srv.Close()

	svc := NewService()
	svc.endpointURL = srv.URL

	_, err := svc.doFetch("en")
	if err == nil {
		t.Fatal("expected oversized response to be rejected")
	}
	if !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("expected size limit error, got: %v", err)
	}
}

func TestIPLocFailureBackoff(t *testing.T) {
	svc := NewService()
	var calls atomic.Int32
	svc.SetMockFetcher(func(lang string) (Info, error) {
		calls.Add(1)
		return Info{}, errors.New("network unreachable")
	})

	svc.EnsureFresh("zh", nil)

	// Wait for the background goroutine to finish and record backoff
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		svc.mu.RLock()
		inFlight := svc.inFlight
		failCount := svc.failCount
		retryAt := svc.nextRetryAt
		svc.mu.RUnlock()
		if !inFlight && failCount > 0 && !retryAt.IsZero() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected exactly 1 initial fetch attempt, got %d", got)
	}

	// Subsequent calls during backoff window must NOT fire another fetch
	svc.EnsureFresh("zh", nil)
	svc.TriggerFetchAsync("zh", nil)
	time.Sleep(25 * time.Millisecond)

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected backoff to suppress retries, got %d total calls", got)
	}
}

func TestLocalizeCountryName(t *testing.T) {
	if got := localizeCountryName("CN", "China", "zh"); got != "中国" {
		t.Fatalf("expected 中国, got %q", got)
	}
	if got := localizeCountryName("US", "United States", "ja"); got != "アメリカ" {
		t.Fatalf("expected アメリカ, got %q", got)
	}
	if got := localizeCountryName("JP", "Japan", "en"); got != "Japan" {
		t.Fatalf("expected Japan, got %q", got)
	}
	if got := localizeCountryName("ZZ", "Unknownland", "zh"); got != "Unknownland" {
		t.Fatalf("expected fallback Unknownland, got %q", got)
	}
}
