package output

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/rodowen/oc-go-monitor/internal/quota"
)

// TableFormatter formats QuotaSnapshot as an aligned ASCII table
// with progress bars, dollar amounts, and reset timers.
type TableFormatter struct{}

// Format returns a table representation of the quota snapshot.
func (f *TableFormatter) Format(snapshot quota.QuotaSnapshot) (string, error) {
	var b strings.Builder

	// Header.
	b.WriteString("Window     Usage      Used       Limit      Resets In\n")

	// Data rows.
	b.WriteString(formatWindow("Rolling", snapshot.Rolling))
	b.WriteString("\n")
	b.WriteString(formatWindow("Weekly", snapshot.Weekly))
	b.WriteString("\n")
	b.WriteString(formatWindow("Monthly", snapshot.Monthly))

	return b.String(), nil
}

// formatWindow formats a single QuotaWindow as a table row.
func formatWindow(name string, w quota.QuotaWindow) string {
	bar := progressBar(w.UsagePercent, 10)
	pct := fmt.Sprintf("%.1f%%", w.UsagePercent)
	used := fmt.Sprintf("$%.2f", w.UsedDollars)
	limit := fmt.Sprintf("$%.2f", w.LimitDollars)
	reset := formatDuration(w.ResetsIn)

	return fmt.Sprintf("%-8s %-12s %-8s %-10s %-5s %s",
		name, bar+" "+pct, used, limit, reset, "")
}

// progressBar returns a visual progress bar string.
// fullWidth is the total character width of the filled + empty segments.
// Uses Unicode full block (U+2588) and light shade (U+2591).
func progressBar(percent float64, fullWidth int) string {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	// Round to nearest integer block.
	filled := int(math.Round(percent * float64(fullWidth) / 100))
	if filled > fullWidth {
		filled = fullWidth
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", fullWidth-filled)
	return bar
}

// formatDuration converts a duration to a human-readable string.
// Examples: "30m", "2h", "5d", "1w".
func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "0s"
	}

	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	switch {
	case days >= 7:
		weeks := days / 7
		remDays := days % 7
		if remDays > 0 {
			return fmt.Sprintf("%dw%dd", weeks, remDays)
		}
		return fmt.Sprintf("%dw", weeks)
	case days > 0:
		if hours > 0 {
			return fmt.Sprintf("%dd%dh", days, hours)
		}
		return fmt.Sprintf("%dd", days)
	case hours > 0:
		if minutes > 0 {
			return fmt.Sprintf("%dh%dm", hours, minutes)
		}
		return fmt.Sprintf("%dh", hours)
	default:
		return fmt.Sprintf("%dm", minutes)
	}
}
