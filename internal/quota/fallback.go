package quota

import (
	"context"
	"fmt"
)

// FallbackProvider wraps two QuotaProviders: a primary and a fallback.
// It calls the primary first; if the primary returns an error, it falls
// back to the secondary provider.
type FallbackProvider struct {
	primary   QuotaProvider
	secondary QuotaProvider
}

// NewFallbackProvider creates a FallbackProvider that tries primary first,
// then secondary on error.
func NewFallbackProvider(primary, secondary QuotaProvider) *FallbackProvider {
	return &FallbackProvider{
		primary:   primary,
		secondary: secondary,
	}
}

// FetchUsage tries the primary provider first. If it succeeds, the result is
// returned directly. If the primary fails, the secondary is attempted.
// Returns the secondary's result on success, or a combined error if both fail.
func (f *FallbackProvider) FetchUsage(ctx context.Context) (QuotaSnapshot, error) {
	snapshot, err := f.primary.FetchUsage(ctx)
	if err == nil {
		return snapshot, nil
	}

	// Primary failed — attempt fallback.
	fallbackSnapshot, fallbackErr := f.secondary.FetchUsage(ctx)
	if fallbackErr == nil {
		return fallbackSnapshot, nil
	}

	// Both failed — return combined error.
	return QuotaSnapshot{}, fmt.Errorf(
		"fallback: primary error: %w; secondary error: %v",
		err,
		fallbackErr,
	)
}

// compile-time check: *FallbackProvider implements QuotaProvider.
var _ QuotaProvider = (*FallbackProvider)(nil)
