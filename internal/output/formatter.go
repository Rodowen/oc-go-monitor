// Package output provides formatters for QuotaSnapshot data.
// Supported formats: table (default) and JSON.
package output

import "github.com/rodowen/oc-go-monitor/internal/quota"

// Formatter defines the interface for formatting quota data.
// Implementations must produce a string representation of the snapshot
// suitable for stdout output.
type Formatter interface {
	// Format converts a QuotaSnapshot into a formatted string.
	Format(snapshot quota.QuotaSnapshot) (string, error)
}
