package quota

import "time"

// Threshold represents the severity level of quota usage.
// Higher values indicate more critical usage levels.
type Threshold int

const (
	ThresholdOK       Threshold = 0 // Usage below warning threshold (<70%)
	ThresholdWarning  Threshold = 1 // Usage between warning and critical (>=70% and <90%)
	ThresholdCritical Threshold = 2 // Usage above critical threshold (>=90%)
)

// QuotaWindow represents a single quota window (rolling, weekly, or monthly).
type QuotaWindow struct {
	UsagePercent float64       `json:"usage_percent"` // 0–100
	LimitDollars float64       `json:"limit_dollars"` // e.g. 12.00
	UsedDollars  float64       `json:"used_dollars"`  // LimitDollars * UsagePercent / 100
	ResetsIn     time.Duration `json:"resets_in"`     // time until reset
}

// QuotaSnapshot contains all three quota windows fetched at a point in time.
type QuotaSnapshot struct {
	Rolling   QuotaWindow `json:"rolling"`   // 5h rolling, $12 limit
	Weekly    QuotaWindow `json:"weekly"`    // weekly, $30 limit
	Monthly   QuotaWindow `json:"monthly"`   // monthly, $60 limit
	FetchedAt time.Time   `json:"fetched_at"`
}
