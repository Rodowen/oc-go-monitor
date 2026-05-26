package quota

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetcher_Success(t *testing.T) {
	t.Parallel()

	// Build a known API response using the production response types.
	body := apiResponse{
		Rolling: windowJSON{UsagePercent: 30.0, LimitDollars: 12.00, UsedDollars: 3.60, ResetsInSec: 1800},
		Weekly:  windowJSON{UsagePercent: 60.0, LimitDollars: 30.00, UsedDollars: 18.00, ResetsInSec: 7200},
		Monthly: windowJSON{UsagePercent: 10.0, LimitDollars: 60.00, UsedDollars: 6.00, ResetsInSec: 432000},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify auth header was sent.
		if r.Header.Get("Cookie") != "auth=cookie-abc" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		// Verify the expected path.
		if r.URL.Path != "/zen/go/v1/usage" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(body); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	f := NewFetcher("cookie-abc", WithBaseURL(srv.URL))
	got, err := f.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Rolling.UsagePercent != 30.0 {
		t.Errorf("Rolling.UsagePercent = %f, want 30.0", got.Rolling.UsagePercent)
	}
	if got.Rolling.LimitDollars != 12.00 {
		t.Errorf("Rolling.LimitDollars = %f, want 12.00", got.Rolling.LimitDollars)
	}
	if got.Rolling.UsedDollars != 3.60 {
		t.Errorf("Rolling.UsedDollars = %f, want 3.60", got.Rolling.UsedDollars)
	}
	if got.Weekly.UsagePercent != 60.0 {
		t.Errorf("Weekly.UsagePercent = %f, want 60.0", got.Weekly.UsagePercent)
	}
	if got.Monthly.UsagePercent != 10.0 {
		t.Errorf("Monthly.UsagePercent = %f, want 10.0", got.Monthly.UsagePercent)
	}
	if got.Monthly.LimitDollars != 60.00 {
		t.Errorf("Monthly.LimitDollars = %f, want 60.00", got.Monthly.LimitDollars)
	}
	if got.Monthly.UsedDollars != 6.00 {
		t.Errorf("Monthly.UsedDollars = %f, want 6.00", got.Monthly.UsedDollars)
	}
	// FetchedAt should be recent.
	if time.Since(got.FetchedAt) > 5*time.Second {
		t.Errorf("FetchedAt too old: %v", got.FetchedAt)
	}
	// ResetsIn should be positive and close to the API values (within a tolerance).
	if got.Rolling.ResetsIn < 1700*time.Second || got.Rolling.ResetsIn > 1900*time.Second {
		t.Errorf("Rolling.ResetsIn = %v, want ~30m", got.Rolling.ResetsIn)
	}
}

func TestFetcher_ServerError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	f := NewFetcher("cookie-abc", WithBaseURL(srv.URL))
	_, err := f.FetchUsage(context.Background())
	if err == nil {
		t.Fatal("expected error for HTTP 500, got nil")
	}
}

func TestFetcher_InvalidJSON(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{invalid json}`))
	}))
	defer srv.Close()

	f := NewFetcher("cookie-abc", WithBaseURL(srv.URL))
	_, err := f.FetchUsage(context.Background())
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestFetcher_ContextCancelled(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// Handler blocks — the context should cancel before response arrives.
		time.Sleep(5 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	f := NewFetcher("cookie-abc", WithBaseURL(srv.URL))
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := f.FetchUsage(ctx)
	if err == nil {
		t.Fatal("expected error for cancelled context, got nil")
	}
}
