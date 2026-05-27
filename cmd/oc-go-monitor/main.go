package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/rodowen/oc-go-monitor/internal/config"
	"github.com/rodowen/oc-go-monitor/internal/mcp"
	"github.com/rodowen/oc-go-monitor/internal/output"
	"github.com/rodowen/oc-go-monitor/internal/quota"
)

// fetcherBaseURL overrides the default API base URL for testing.
// Set via OPENCODE_GO_API_BASE_URL env var.
var fetcherBaseURL string

func main() {
	jsonFlag := flag.Bool("json", false, "Output quota data as JSON instead of a table")
	mcpFlag := flag.Bool("mcp", false, "Start in MCP server mode instead of CLI output")
	demoFlag := flag.Bool("demo", false, "Use demo data instead of live API")
	flag.Parse()

	// Allow override of API base URL for testing.
	if baseURL := os.Getenv("OPENCODE_GO_API_BASE_URL"); baseURL != "" {
		fetcherBaseURL = baseURL
	}

	// Demo mode: skip credential loading and MCP, use DemoProvider directly.
	var provider quota.QuotaProvider
	if *demoFlag {
		provider = quota.NewDemoProvider()
	} else {
		// Load credentials from env vars or config file.
		creds, err := config.LoadCredentials()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		// MCP server mode — start HTTP SSE server.
		if *mcpFlag {
			// Default listen address for the MCP server.
			const mcpAddr = ":8080"
			if err := mcp.StartMCPServer(creds, mcpAddr); err != nil {
				fmt.Fprintf(os.Stderr, "MCP server error: %v\n", err)
				os.Exit(1)
			}
			os.Exit(0)
		}

		provider = getProvider(creds.AuthCookie, creds.WorkspaceID)
	}

	// Create provider, fetch usage, format output, exit with threshold code.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	snapshot, err := provider.FetchUsage(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching quota: %v\n", err)
		os.Exit(1)
	}

	formatter := getFormatter(*jsonFlag)
	outputStr, err := formatter.Format(snapshot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting output: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(outputStr)
	os.Exit(computeExitCode(snapshot))
}

// getFormatter returns the appropriate Formatter based on the --json flag.
func getFormatter(useJSON bool) output.Formatter {
	if useJSON {
		return &output.JSONFormatter{}
	}
	return &output.TableFormatter{}
}

// getProvider creates a QuotaProvider chain: Fetcher → Scraper fallback → Cache.
// If the API (Fetcher) returns a 5xx or times out, the Scraper fallback is
// automatically attempted before giving up.
func getProvider(authCookie, workspaceID string) quota.QuotaProvider {
	var f *quota.Fetcher
	if fetcherBaseURL != "" {
		f = quota.NewFetcher(authCookie, quota.WithBaseURL(fetcherBaseURL))
	} else {
		f = quota.NewFetcher(authCookie)
	}

	s := quota.NewScraper(workspaceID)
	fb := quota.NewFallbackProvider(f, s)
	return quota.NewCache(fb, 60*time.Second)
}

// computeExitCode determines the exit code based on the maximum usage
// percentage across all three quota windows.
//
//	0 = OK:        max usage < 70%
//	1 = Warning:   70% <= max usage < 90%
//	2 = Critical:  max usage >= 90%
func computeExitCode(snapshot quota.QuotaSnapshot) int {
	maxUsage := max(
		snapshot.Rolling.UsagePercent,
		snapshot.Weekly.UsagePercent,
		snapshot.Monthly.UsagePercent,
	)

	switch {
	case maxUsage >= 90:
		return 2 // Critical — exceeds threshold
	case maxUsage >= 70:
		return 1 // Warning — approaching limit
	default:
		return 0 // OK — within safe range
	}
}
