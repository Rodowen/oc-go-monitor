package output

import (
	"strings"
	"testing"
	"time"

	"github.com/rodowen/oc-go-monitor/internal/quota"
)

func TestTableFormatter_Format_FullSnapshot(t *testing.T) {
	snapshot := quota.QuotaSnapshot{
		Rolling: quota.QuotaWindow{
			UsagePercent: 30.0,
			LimitDollars: 12.00,
			UsedDollars:  3.60,
			ResetsIn:     30 * time.Minute,
		},
		Weekly: quota.QuotaWindow{
			UsagePercent: 60.0,
			LimitDollars: 30.00,
			UsedDollars:  18.00,
			ResetsIn:     2 * time.Hour,
		},
		Monthly: quota.QuotaWindow{
			UsagePercent: 75.0,
			LimitDollars: 60.00,
			UsedDollars:  45.00,
			ResetsIn:     5 * 24 * time.Hour,
		},
		FetchedAt: time.Now(),
	}

	f := &TableFormatter{}
	got, err := f.Format(snapshot)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check header
	if !strings.Contains(got, "Window") {
		t.Errorf("output missing header 'Window':\n%s", got)
	}
	if !strings.Contains(got, "Usage") {
		t.Errorf("output missing header 'Usage':\n%s", got)
	}
	if !strings.Contains(got, "Used") {
		t.Errorf("output missing header 'Used':\n%s", got)
	}
	if !strings.Contains(got, "Limit") {
		t.Errorf("output missing header 'Limit':\n%s", got)
	}

	// Check all three window types appear
	if !strings.Contains(got, "Rolling") {
		t.Errorf("output missing 'Rolling':\n%s", got)
	}
	if !strings.Contains(got, "Weekly") {
		t.Errorf("output missing 'Weekly':\n%s", got)
	}
	if !strings.Contains(got, "Monthly") {
		t.Errorf("output missing 'Monthly':\n%s", got)
	}

	// Check progress bars exist (Unicode block characters)
	if !strings.Contains(got, "█") {
		t.Errorf("output missing progress bar characters (█):\n%s", got)
	}

	// Check dollar amounts
	if !strings.Contains(got, "$3.60") {
		t.Errorf("output missing '$3.60':\n%s", got)
	}
	if !strings.Contains(got, "$12.00") {
		t.Errorf("output missing '$12.00':\n%s", got)
	}
	if !strings.Contains(got, "$18.00") {
		t.Errorf("output missing '$18.00':\n%s", got)
	}
	if !strings.Contains(got, "$45.00") {
		t.Errorf("output missing '$45.00':\n%s", got)
	}

	// Check percentages
	if !strings.Contains(got, "30.0%") {
		t.Errorf("output missing '30.0%%':\n%s", got)
	}
	if !strings.Contains(got, "60.0%") {
		t.Errorf("output missing '60.0%%':\n%s", got)
	}
	if !strings.Contains(got, "75.0%") {
		t.Errorf("output missing '75.0%%':\n%s", got)
	}

	// Check reset timers
	if !strings.Contains(got, "30m") {
		t.Errorf("output missing '30m':\n%s", got)
	}
	if !strings.Contains(got, "2h") {
		t.Errorf("output missing '2h':\n%s", got)
	}
}

func TestTableFormatter_Format_ZeroUsage(t *testing.T) {
	snapshot := quota.QuotaSnapshot{
		Rolling: quota.QuotaWindow{
			UsagePercent: 0,
			LimitDollars: 12.00,
			UsedDollars:  0,
			ResetsIn:     5 * time.Hour,
		},
		Weekly: quota.QuotaWindow{
			UsagePercent: 0,
			LimitDollars: 30.00,
			UsedDollars:  0,
			ResetsIn:     24 * time.Hour,
		},
		Monthly: quota.QuotaWindow{
			UsagePercent: 0,
			LimitDollars: 60.00,
			UsedDollars:  0,
			ResetsIn:     7 * 24 * time.Hour,
		},
	}

	f := &TableFormatter{}
	got, err := f.Format(snapshot)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// At 0%, the progress bar should have no filled blocks
	if !strings.Contains(got, "$0.00") {
		t.Errorf("output should contain '$0.00' for zero usage:\n%s", got)
	}

	// Check line count (header + 3 data rows)
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 4 {
		t.Errorf("expected 4 lines (header + 3 windows), got %d:\n%s", len(lines), got)
	}
}

func TestTableFormatter_Format_FullUsage(t *testing.T) {
	snapshot := quota.QuotaSnapshot{
		Rolling: quota.QuotaWindow{
			UsagePercent: 100.0,
			LimitDollars: 12.00,
			UsedDollars:  12.00,
			ResetsIn:     30 * time.Minute,
		},
		Weekly: quota.QuotaWindow{
			UsagePercent: 85.0,
			LimitDollars: 30.00,
			UsedDollars:  25.50,
			ResetsIn:     2 * time.Hour,
		},
		Monthly: quota.QuotaWindow{
			UsagePercent: 100.0,
			LimitDollars: 60.00,
			UsedDollars:  60.00,
			ResetsIn:     5 * 24 * time.Hour,
		},
	}

	f := &TableFormatter{}
	got, err := f.Format(snapshot)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(got, "100.0%") {
		t.Errorf("output missing '100.0%%':\n%s", got)
	}
	if !strings.Contains(got, "85.0%") {
		t.Errorf("output missing '85.0%%':\n%s", got)
	}
}
