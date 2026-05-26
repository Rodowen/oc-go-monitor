package quota

import (
	"testing"
	"time"
)

func TestQuotaWindow_Fields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	reset := time.Until(now.Add(2 * time.Hour))

	w := QuotaWindow{
		UsagePercent: 45.5,
		LimitDollars: 12.00,
		UsedDollars:  5.46,
		ResetsIn:     reset,
	}

	if w.UsagePercent != 45.5 {
		t.Errorf("UsagePercent = %f, want 45.5", w.UsagePercent)
	}
	if w.LimitDollars != 12.00 {
		t.Errorf("LimitDollars = %f, want 12.00", w.LimitDollars)
	}
	if w.UsedDollars != 5.46 {
		t.Errorf("UsedDollars = %f, want 5.46", w.UsedDollars)
	}
	if w.ResetsIn != reset {
		t.Errorf("ResetsIn = %v, want %v", w.ResetsIn, reset)
	}
}

func TestQuotaWindow_ZeroValue(t *testing.T) {
	t.Parallel()

	var w QuotaWindow

	if w.UsagePercent != 0 {
		t.Errorf("zero UsagePercent = %f, want 0", w.UsagePercent)
	}
	if w.LimitDollars != 0 {
		t.Errorf("zero LimitDollars = %f, want 0", w.LimitDollars)
	}
	if w.UsedDollars != 0 {
		t.Errorf("zero UsedDollars = %f, want 0", w.UsedDollars)
	}
	if w.ResetsIn != 0 {
		t.Errorf("zero ResetsIn = %v, want 0", w.ResetsIn)
	}
}

func TestQuotaSnapshot_Fields(t *testing.T) {
	t.Parallel()

	now := time.Now()

	s := QuotaSnapshot{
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
			UsagePercent: 75.0,
			LimitDollars: 60.00,
			UsedDollars:  45.00,
			ResetsIn:     5 * 24 * time.Hour,
		},
		FetchedAt: now,
	}

	if s.Rolling.UsagePercent != 30.0 {
		t.Errorf("Rolling.UsagePercent = %f, want 30.0", s.Rolling.UsagePercent)
	}
	if s.Weekly.UsagePercent != 60.0 {
		t.Errorf("Weekly.UsagePercent = %f, want 60.0", s.Weekly.UsagePercent)
	}
	if s.Monthly.UsagePercent != 75.0 {
		t.Errorf("Monthly.UsagePercent = %f, want 75.0", s.Monthly.UsagePercent)
	}
	if s.FetchedAt != now {
		t.Errorf("FetchedAt = %v, want %v", s.FetchedAt, now)
	}
}

func TestThreshold_Values(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		value   Threshold
		wantInt int
	}{
		{"OK", ThresholdOK, 0},
		{"Warning", ThresholdWarning, 1},
		{"Critical", ThresholdCritical, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if int(tt.value) != tt.wantInt {
				t.Errorf("Threshold(%d) = %d, want %d", tt.value, int(tt.value), tt.wantInt)
			}
		})
	}
}
