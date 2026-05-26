package quota

import (
	"context"
	"errors"
)

// Sentinel errors returned by QuotaProvider implementations.
var (
	ErrNoCredentials = errors.New("quota: no credentials provided")
)

// QuotaProvider defines the interface for fetching quota usage data.
// Implementations can use HTTP API calls, scraping, cache, or mocks.
type QuotaProvider interface {
	// FetchUsage retrieves the current quota usage snapshot.
	// Returns a fully populated QuotaSnapshot or an error.
	FetchUsage(ctx context.Context) (QuotaSnapshot, error)
}
