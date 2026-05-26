package quota

import (
	"context"
	"errors"
	"testing"
	"time"
)

// mockProvider is a test implementation of QuotaProvider.
type mockProvider struct {
	snapshot QuotaSnapshot
	err      error
}

func (m *mockProvider) FetchUsage(_ context.Context) (QuotaSnapshot, error) {
	return m.snapshot, m.err
}

// compile-time check: mockProvider implements QuotaProvider.
var _ QuotaProvider = (*mockProvider)(nil)

func TestQuotaProviderInterface(t *testing.T) {
	t.Parallel()

	now := time.Now()
	expected := QuotaSnapshot{
		Rolling: QuotaWindow{
			UsagePercent: 30.0,
			LimitDollars: 12.00,
			UsedDollars:  3.60,
			ResetsIn:     30 * time.Minute,
		},
		Weekly: QuotaWindow{
			UsagePercent: 60.0,
			LimitDollars: 30.00,
			UsedDollars:  18.00,
			ResetsIn:     2 * time.Hour,
		},
		Monthly: QuotaWindow{
			UsagePercent: 10.0,
			LimitDollars: 60.00,
			UsedDollars:  6.00,
			ResetsIn:     5 * 24 * time.Hour,
		},
		FetchedAt: now,
	}

	p := &mockProvider{snapshot: expected}
	got, err := p.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Rolling.UsagePercent != 30.0 {
		t.Errorf("Rolling.UsagePercent = %f, want 30.0", got.Rolling.UsagePercent)
	}
	if got.Weekly.UsagePercent != 60.0 {
		t.Errorf("Weekly.UsagePercent = %f, want 60.0", got.Weekly.UsagePercent)
	}
	if got.Monthly.UsagePercent != 10.0 {
		t.Errorf("Monthly.UsagePercent = %f, want 10.0", got.Monthly.UsagePercent)
	}
}

func TestQuotaProviderInterface_Error(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("network error")
	p := &mockProvider{err: wantErr}

	_, err := p.FetchUsage(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want %v", err, wantErr)
	}
}
