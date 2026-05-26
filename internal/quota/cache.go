package quota

import (
	"context"
	"sync"
	"time"
)

// defaultCacheTTL is the default time-to-live for cached quota data.
const defaultCacheTTL = 60 * time.Second

// Cache wraps a QuotaProvider and caches results in memory for a TTL.
type Cache struct {
	provider QuotaProvider
	ttl      time.Duration

	mu      sync.RWMutex
	cached  *QuotaSnapshot
	cachedAt time.Time
}

// NewCache creates a new Cache wrapping the given provider.
// If ttl is zero or negative, defaultCacheTTL (60s) is used.
func NewCache(provider QuotaProvider, ttl time.Duration) *Cache {
	if ttl <= 0 {
		ttl = defaultCacheTTL
	}
	return &Cache{
		provider: provider,
		ttl:      ttl,
	}
}

// FetchUsage returns cached data if fresh, or fetches from the underlying provider.
// Errors are never cached — a failed fetch always retries on the next call.
func (c *Cache) FetchUsage(ctx context.Context) (QuotaSnapshot, error) {
	// Fast path: read lock check.
	c.mu.RLock()
	if c.cached != nil && time.Since(c.cachedAt) < c.ttl {
		snapshot := *c.cached
		c.mu.RUnlock()
		return snapshot, nil
	}
	c.mu.RUnlock()

	// Cache miss or expired — fetch from provider under write lock.
	c.mu.Lock()
	defer c.mu.Unlock()

	// Double-check after acquiring write lock (another goroutine may have filled cache).
	if c.cached != nil && time.Since(c.cachedAt) < c.ttl {
		return *c.cached, nil
	}

	snapshot, err := c.provider.FetchUsage(ctx)
	if err != nil {
		return QuotaSnapshot{}, err
	}

	c.cached = &snapshot
	c.cachedAt = time.Now()
	return snapshot, nil
}

// compile-time check: *Cache implements QuotaProvider.
var _ QuotaProvider = (*Cache)(nil)
