package quota

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

var errTest = errors.New("test error")

// mockProviderFunc implements QuotaProvider using a function.
type mockProviderFunc struct {
	fn func(ctx context.Context) (QuotaSnapshot, error)
}

func (m *mockProviderFunc) FetchUsage(ctx context.Context) (QuotaSnapshot, error) {
	return m.fn(ctx)
}

func TestCache_HitWithinTTL(t *testing.T) {
	t.Parallel()

	base := &mockProvider{snapshot: QuotaSnapshot{
		Rolling: QuotaWindow{UsagePercent: 30.0, LimitDollars: 12.00, UsedDollars: 3.60, ResetsIn: 30 * time.Minute},
	}}

	c := NewCache(base, 5*time.Minute)

	// First call — should fetch from the underlying provider.
	got1, err := c.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("first call unexpected error: %v", err)
	}
	if got1.Rolling.UsagePercent != 30.0 {
		t.Errorf("first call Rolling.UsagePercent = %f, want 30.0", got1.Rolling.UsagePercent)
	}

	// Second call — should return cached data (within TTL).
	got2, err := c.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("second call unexpected error: %v", err)
	}
	if got2.Rolling.UsagePercent != 30.0 {
		t.Errorf("second call Rolling.UsagePercent = %f, want 30.0", got2.Rolling.UsagePercent)
	}
}

func TestCache_ExpiredTTL(t *testing.T) {
	t.Parallel()

	callCount := 0
	mu := sync.Mutex{}

	// A provider that returns increasing usage % on each call.
	countingProvider := &mockProviderFunc{
		fn: func(ctx context.Context) (QuotaSnapshot, error) {
			mu.Lock()
			callCount++
			count := callCount
			mu.Unlock()
			return QuotaSnapshot{
				Rolling: QuotaWindow{UsagePercent: float64(count) * 10.0},
			}, nil
		},
	}

	// Use a very short TTL so the cache expires quickly.
	c := NewCache(countingProvider, 50*time.Millisecond)

	// First call — returns 10%.
	got1, err := c.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("first call: %v", err)
	}
	if got1.Rolling.UsagePercent != 10.0 {
		t.Errorf("first call = %f, want 10.0", got1.Rolling.UsagePercent)
	}

	// Second call — still within TTL, should return 10% (cached).
	got2, err := c.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if got2.Rolling.UsagePercent != 10.0 {
		t.Errorf("second call (cached) = %f, want 10.0", got2.Rolling.UsagePercent)
	}

	// Wait for TTL to expire.
	time.Sleep(100 * time.Millisecond)

	// Third call — TTL expired, should fetch fresh data (20%).
	got3, err := c.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("third call: %v", err)
	}
	if got3.Rolling.UsagePercent != 20.0 {
		t.Errorf("third call (fresh) = %f, want 20.0", got3.Rolling.UsagePercent)
	}
}

func TestCache_ConcurrentAccess(t *testing.T) {
	t.Parallel()

	base := &mockProvider{snapshot: QuotaSnapshot{
		Rolling: QuotaWindow{UsagePercent: 50.0, LimitDollars: 12.00, UsedDollars: 6.00, ResetsIn: 30 * time.Minute},
	}}

	c := NewCache(base, 5*time.Minute)

	var wg sync.WaitGroup
	errs := make(chan error, 20)

	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := c.FetchUsage(context.Background())
			if err != nil {
				errs <- err
			}
		}()
	}

	wg.Wait()
	close(errs)

	if len(errs) > 0 {
		t.Errorf("concurrent access: %d errors", len(errs))
	}
}

func TestCache_CacheTTLDefault(t *testing.T) {
	t.Parallel()

	base := &mockProvider{snapshot: QuotaSnapshot{
		Rolling: QuotaWindow{UsagePercent: 10.0},
	}}

	// Use zero TTL — should default to 60s.
	c := NewCache(base, 0)

	got, err := c.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Rolling.UsagePercent != 10.0 {
		t.Errorf("Rolling.UsagePercent = %f, want 10.0", got.Rolling.UsagePercent)
	}
}

func TestCache_ProviderErrorPropagated(t *testing.T) {
	t.Parallel()

	base := &mockProvider{err: errTest}
	c := NewCache(base, 5*time.Minute)

	_, err := c.FetchUsage(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCache_ErrorNotCached(t *testing.T) {
	t.Parallel()

	callCount := 0
	mu := sync.Mutex{}

	provider := &mockProviderFunc{
		fn: func(ctx context.Context) (QuotaSnapshot, error) {
			mu.Lock()
			callCount++
			count := callCount
			mu.Unlock()
			if count == 1 {
				return QuotaSnapshot{}, errTest
			}
			return QuotaSnapshot{
				Rolling: QuotaWindow{UsagePercent: 80.0},
			}, nil
		},
	}

	c := NewCache(provider, 5*time.Minute)

	// First call — error from provider.
	_, err := c.FetchUsage(context.Background())
	if err == nil {
		t.Fatal("expected error on first call")
	}

	// Second call — should retry (error should NOT be cached).
	got, err := c.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("second call unexpected error: %v", err)
	}
	if got.Rolling.UsagePercent != 80.0 {
		t.Errorf("Rolling.UsagePercent = %f, want 80.0", got.Rolling.UsagePercent)
	}
}
