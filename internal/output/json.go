package output

import (
	"encoding/json"
	"time"

	"github.com/rodowen/oc-go-monitor/internal/quota"
)

// JSONFormatter formats QuotaSnapshot as a JSON object.
type JSONFormatter struct{}

// quotaJSON is the JSON-serializable representation of QuotaSnapshot.
type quotaJSON struct {
	Rolling  windowJSON `json:"rolling"`
	Weekly   windowJSON `json:"weekly"`
	Monthly  windowJSON `json:"monthly"`
	FetchedAt string    `json:"fetched_at,omitempty"`
}

type windowJSON struct {
	UsagePercent float64 `json:"usage_percent"`
	LimitDollars float64 `json:"limit_dollars"`
	UsedDollars  float64 `json:"used_dollars"`
	ResetsInSec  float64 `json:"resets_in_seconds"`
}

// Format returns the quota snapshot as a JSON string.
func (f *JSONFormatter) Format(snapshot quota.QuotaSnapshot) (string, error) {
	j := quotaJSON{
		Rolling:  toWindowJSON(snapshot.Rolling),
		Weekly:   toWindowJSON(snapshot.Weekly),
		Monthly:  toWindowJSON(snapshot.Monthly),
		FetchedAt: snapshot.FetchedAt.Format(time.RFC3339),
	}

	data, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// toWindowJSON converts a QuotaWindow to its JSON representation.
func toWindowJSON(w quota.QuotaWindow) windowJSON {
	return windowJSON{
		UsagePercent: w.UsagePercent,
		LimitDollars: w.LimitDollars,
		UsedDollars:  w.UsedDollars,
		ResetsInSec:  w.ResetsIn.Seconds(),
	}
}
