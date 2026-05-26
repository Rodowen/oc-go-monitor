package quota

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestScraper_Success(t *testing.T) {
	t.Parallel()

	// Simulate the HTML page that opencode.ai/workspace/{id}/go returns.
	html := `<!DOCTYPE html>
<html>
<head><title>OpenCode Usage</title></head>
<body>
<div data-quota="rolling">
  <span data-field="usage_percent">30.0</span>
  <span data-field="limit_dollars">12.00</span>
  <span data-field="used_dollars">3.60</span>
  <span data-field="resets_in">30m</span>
</div>
<div data-quota="weekly">
  <span data-field="usage_percent">60.0</span>
  <span data-field="limit_dollars">30.00</span>
  <span data-field="used_dollars">18.00</span>
  <span data-field="resets_in">2h</span>
</div>
<div data-quota="monthly">
  <span data-field="usage_percent">75.0</span>
  <span data-field="limit_dollars">60.00</span>
  <span data-field="used_dollars">45.00</span>
  <span data-field="resets_in">5d</span>
</div>
</body>
</html>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/workspace/ws-abc/go" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(html))
	}))
	defer srv.Close()

	s := NewScraper("ws-abc", WithScraperBaseURL(srv.URL))
	got, err := s.FetchUsage(context.Background())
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
	if got.Weekly.LimitDollars != 30.00 {
		t.Errorf("Weekly.LimitDollars = %f, want 30.00", got.Weekly.LimitDollars)
	}
	if got.Monthly.UsagePercent != 75.0 {
		t.Errorf("Monthly.UsagePercent = %f, want 75.0", got.Monthly.UsagePercent)
	}
	if got.Monthly.LimitDollars != 60.00 {
		t.Errorf("Monthly.LimitDollars = %f, want 60.00", got.Monthly.LimitDollars)
	}
	if got.Monthly.UsedDollars != 45.00 {
		t.Errorf("Monthly.UsedDollars = %f, want 45.00", got.Monthly.UsedDollars)
	}
	// FetchedAt should be recent.
	if time.Since(got.FetchedAt) > 5*time.Second {
		t.Errorf("FetchedAt too old: %v", got.FetchedAt)
	}
	// ResetsIn should be positive.
	if got.Rolling.ResetsIn <= 0 {
		t.Errorf("Rolling.ResetsIn = %v, want > 0", got.Rolling.ResetsIn)
	}
	if got.Weekly.ResetsIn <= 0 {
		t.Errorf("Weekly.ResetsIn = %v, want > 0", got.Weekly.ResetsIn)
	}
	if got.Monthly.ResetsIn <= 0 {
		t.Errorf("Monthly.ResetsIn = %v, want > 0", got.Monthly.ResetsIn)
	}
}

func TestScraper_PartialData(t *testing.T) {
	t.Parallel()

	// HTML with missing monthly section.
	html := `<!DOCTYPE html>
<html>
<body>
<div data-quota="rolling">
  <span data-field="usage_percent">10.0</span>
  <span data-field="limit_dollars">12.00</span>
  <span data-field="used_dollars">1.20</span>
  <span data-field="resets_in">30m</span>
</div>
</body>
</html>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(html))
	}))
	defer srv.Close()

	s := NewScraper("ws-abc", WithScraperBaseURL(srv.URL))
	got, err := s.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Rolling.UsagePercent != 10.0 {
		t.Errorf("Rolling.UsagePercent = %f, want 10.0", got.Rolling.UsagePercent)
	}
	// Weekly and Monthly should have zero values (not found in HTML).
	if got.Weekly.UsagePercent != 0 {
		t.Errorf("Weekly.UsagePercent = %f, want 0", got.Weekly.UsagePercent)
	}
	if got.Monthly.UsagePercent != 0 {
		t.Errorf("Monthly.UsagePercent = %f, want 0", got.Monthly.UsagePercent)
	}
}

func TestScraper_ServerError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	s := NewScraper("ws-abc", WithScraperBaseURL(srv.URL))
	_, err := s.FetchUsage(context.Background())
	if err == nil {
		t.Fatal("expected error for HTTP 500, got nil")
	}
}

func TestScraper_InvalidHTML(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<not valid > html <<<`))
	}))
	defer srv.Close()

	s := NewScraper("ws-abc", WithScraperBaseURL(srv.URL))
	// Invalid HTML should not cause an error — the parser is lenient.
	// But the result should have zero values.
	got, err := s.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("unexpected error for garbled HTML: %v", err)
	}
	if got.Rolling.UsagePercent != 0 {
		t.Errorf("expected zero values for garbled HTML, got Rolling=%f", got.Rolling.UsagePercent)
	}
}
