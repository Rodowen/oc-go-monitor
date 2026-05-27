package quota

import (
	"context"
	"time"
)

// DemoProvider returns a static, realistic QuotaSnapshot for demos and testing.
type DemoProvider struct{}

// NewDemoProvider creates a new DemoProvider instance.
func NewDemoProvider() *DemoProvider {
	return &DemoProvider{}
}

// FetchUsage returns a static QuotaSnapshot with realistic demo values.
// The data is internally consistent: UsedDollars = LimitDollars * UsagePercent / 100.
func (d *DemoProvider) FetchUsage(_ context.Context) (QuotaSnapshot, error) {
	return QuotaSnapshot{
		Rolling: QuotaWindow{
			UsagePercent: 45,
			LimitDollars: 12,
			UsedDollars:  5.40,
			ResetsIn:     30 * time.Minute,
		},
		Weekly: QuotaWindow{
			UsagePercent: 60,
			LimitDollars: 30,
			UsedDollars:  18.00,
			ResetsIn:     2 * time.Hour,
		},
		Monthly: QuotaWindow{
			UsagePercent: 25,
			LimitDollars: 60,
			UsedDollars:  15.00,
			ResetsIn:     5 * 24 * time.Hour,
		},
		FetchedAt: time.Now(),
	}, nil
}

// compile-time check: DemoProvider implements QuotaProvider.
var _ QuotaProvider = (*DemoProvider)(nil)
