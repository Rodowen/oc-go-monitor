package quota

import (
	"context"
	"testing"
	"time"
)

// compile-time check: DemoProvider implements QuotaProvider.
var _ QuotaProvider = (*DemoProvider)(nil)

func TestDemoProvider_ImplementsQuotaProvider(t *testing.T) {
	t.Parallel()
	// The compile-time check above proves this at build time.
	// This test exists as a named, discoverable test case.
	dp := NewDemoProvider()
	var _ QuotaProvider = dp
}

func TestDemoProvider_FetchUsage_ReturnsExpectedValues(t *testing.T) {
	t.Parallel()

	dp := NewDemoProvider()
	snap, err := dp.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tests := []struct {
		name         string
		window       QuotaWindow
		wantPct      float64
		wantLimit    float64
		wantUsed     float64
		wantResetsIn time.Duration
	}{
		{
			name:         "Rolling",
			window:       snap.Rolling,
			wantPct:      45,
			wantLimit:    12,
			wantUsed:     5.40,
			wantResetsIn: 30 * time.Minute,
		},
		{
			name:         "Weekly",
			window:       snap.Weekly,
			wantPct:      60,
			wantLimit:    30,
			wantUsed:     18.00,
			wantResetsIn: 2 * time.Hour,
		},
		{
			name:         "Monthly",
			window:       snap.Monthly,
			wantPct:      25,
			wantLimit:    60,
			wantUsed:     15.00,
			wantResetsIn: 5 * 24 * time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.window.UsagePercent != tt.wantPct {
				t.Errorf("%s.UsagePercent = %f, want %f", tt.name, tt.window.UsagePercent, tt.wantPct)
			}
			if tt.window.LimitDollars != tt.wantLimit {
				t.Errorf("%s.LimitDollars = %f, want %f", tt.name, tt.window.LimitDollars, tt.wantLimit)
			}
			if tt.window.UsedDollars != tt.wantUsed {
				t.Errorf("%s.UsedDollars = %f, want %f", tt.name, tt.window.UsedDollars, tt.wantUsed)
			}
			if tt.window.ResetsIn != tt.wantResetsIn {
				t.Errorf("%s.ResetsIn = %v, want %v", tt.name, tt.window.ResetsIn, tt.wantResetsIn)
			}
			// Verify internal consistency: UsedDollars == LimitDollars * UsagePercent / 100
			expectedUsed := tt.window.LimitDollars * tt.window.UsagePercent / 100
			if tt.window.UsedDollars != expectedUsed {
				t.Errorf("%s.UsedDollars = %f, expected %f (LimitDollars * UsagePercent / 100)",
					tt.name, tt.window.UsedDollars, expectedUsed)
			}
		})
	}

	// FetchedAt must be within the last second.
	if time.Since(snap.FetchedAt) > time.Second {
		t.Errorf("FetchedAt is too old: %v", snap.FetchedAt)
	}
}

func TestDemoProvider_FetchUsage_ReturnsNilError(t *testing.T) {
	t.Parallel()

	dp := NewDemoProvider()
	_, err := dp.FetchUsage(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
}
