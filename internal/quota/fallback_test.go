package quota

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestFallbackProvider_PrimarySucceeds(t *testing.T) {
	t.Parallel()

	primary := &mockProvider{snapshot: QuotaSnapshot{
		Rolling: QuotaWindow{UsagePercent: 30.0, LimitDollars: 12.00, UsedDollars: 3.60, ResetsIn: 30 * time.Minute},
	}}
	fallback := &mockProvider{snapshot: QuotaSnapshot{
		Rolling: QuotaWindow{UsagePercent: 60.0, LimitDollars: 12.00, UsedDollars: 7.20, ResetsIn: 30 * time.Minute},
	}}

	fb := NewFallbackProvider(primary, fallback)
	got, err := fb.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Must return primary result, not fallback.
	if got.Rolling.UsagePercent != 30.0 {
		t.Errorf("Rolling.UsagePercent = %f, want 30.0 (primary)", got.Rolling.UsagePercent)
	}
}

func TestFallbackProvider_PrimaryFails_FallbackSucceeds(t *testing.T) {
	t.Parallel()

	errPrimary := errors.New("primary network error")
	primary := &mockProvider{err: errPrimary}
	fallback := &mockProvider{snapshot: QuotaSnapshot{
		Rolling: QuotaWindow{UsagePercent: 75.0, LimitDollars: 12.00, UsedDollars: 9.00, ResetsIn: 30 * time.Minute},
	}}

	fb := NewFallbackProvider(primary, fallback)
	got, err := fb.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("expected fallback to succeed, got error: %v", err)
	}

	if got.Rolling.UsagePercent != 75.0 {
		t.Errorf("Rolling.UsagePercent = %f, want 75.0 (fallback)", got.Rolling.UsagePercent)
	}
}

func TestFallbackProvider_BothFail(t *testing.T) {
	t.Parallel()

	errPrimary := errors.New("primary network error")
	errFallback := errors.New("scraper error")
	primary := &mockProvider{err: errPrimary}
	fallback := &mockProvider{err: errFallback}

	fb := NewFallbackProvider(primary, fallback)
	_, err := fb.FetchUsage(context.Background())
	if err == nil {
		t.Fatal("expected error when both providers fail, got nil")
	}

	// The combined error must wrap the primary error for errors.Is compatibility.
	if !errors.Is(err, errPrimary) {
		t.Errorf("combined error should wrap primary error, got: %v", err)
	}
}

func TestFallbackProvider_FallbackNotCalledOnPrimarySuccess(t *testing.T) {
	t.Parallel()

	callCount := 0
	mu := sync.Mutex{}

	primary := &mockProviderFunc{
		fn: func(_ context.Context) (QuotaSnapshot, error) {
			return QuotaSnapshot{
				Rolling: QuotaWindow{UsagePercent: 30.0},
			}, nil
		},
	}

	fallback := &mockProviderFunc{
		fn: func(_ context.Context) (QuotaSnapshot, error) {
			mu.Lock()
			callCount++
			mu.Unlock()
			return QuotaSnapshot{}, errors.New("should not be called")
		},
	}

	fb := NewFallbackProvider(primary, fallback)
	_, err := fb.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mu.Lock()
	count := callCount
	mu.Unlock()
	if count != 0 {
		t.Errorf("fallback was called %d times, want 0 (should only be called on primary failure)", count)
	}
}

func TestFallbackProvider_ImplementsQuotaProvider(t *testing.T) {
	t.Parallel()

	var _ QuotaProvider = (*FallbackProvider)(nil)
}
