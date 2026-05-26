package output

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/rodowen/oc-go-monitor/internal/quota"
)

func TestJSONFormatter_Format_ValidJSON(t *testing.T) {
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
			UsagePercent: 10.0,
			LimitDollars: 60.00,
			UsedDollars:  6.00,
			ResetsIn:     5 * 24 * time.Hour,
		},
		FetchedAt: time.Now(),
	}

	f := &JSONFormatter{}
	got, err := f.Format(snapshot)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify it's valid JSON by unmarshaling.
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(got), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, got)
	}

	// Verify required top-level keys exist.
	for _, key := range []string{"rolling", "weekly", "monthly"} {
		if _, ok := parsed[key]; !ok {
			t.Errorf("output missing key %q", key)
		}
	}

	// Verify specific data values in the parsed JSON.
	rolling := parsed["rolling"].(map[string]interface{})
	if v := rolling["usage_percent"].(float64); v != 30.0 {
		t.Errorf("rolling.usage_percent = %f, want 30.0", v)
	}
	if v := rolling["limit_dollars"].(float64); v != 12.00 {
		t.Errorf("rolling.limit_dollars = %f, want 12.00", v)
	}
	if v := rolling["used_dollars"].(float64); v != 3.60 {
		t.Errorf("rolling.used_dollars = %f, want 3.60", v)
	}
}

func TestJSONFormatter_Format_ZeroValues(t *testing.T) {
	snapshot := quota.QuotaSnapshot{
		Rolling:  quota.QuotaWindow{UsagePercent: 0, LimitDollars: 12.00},
		Weekly:   quota.QuotaWindow{UsagePercent: 0, LimitDollars: 30.00},
		Monthly:  quota.QuotaWindow{UsagePercent: 0, LimitDollars: 60.00},
		FetchedAt: time.Now(),
	}

	f := &JSONFormatter{}
	got, err := f.Format(snapshot)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(got), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, got)
	}

	rolling := parsed["rolling"].(map[string]interface{})
	if v := rolling["usage_percent"].(float64); v != 0.0 {
		t.Errorf("zero rolling.usage_percent = %f, want 0.0", v)
	}
}
