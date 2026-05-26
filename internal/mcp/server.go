//go:build mcp

package mcp

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/mark3labs/mcp-go/server"

	"github.com/rodowen/oc-go-monitor/internal/config"
	"github.com/rodowen/oc-go-monitor/internal/quota"
)

// DefaultAddr is the default listen address for the MCP HTTP SSE server.
const DefaultAddr = ":0"

// StartMCPServer starts the MCP HTTP SSE server and blocks until shutdown.
// creds provides the workspace credentials for quota fetching.
// addr is the listen address (e.g., ":8080" or ":0" for random port).
func StartMCPServer(creds config.Credentials, addr string) error {
	s := server.NewMCPServer(
		"oc-go-monitor",
		"1.0.0",
		server.WithToolCapabilities(true),
		server.WithInstructions(
			"OpenCode Go Expense Monitor MCP server. "+
				"Use the quota_fetch tool to retrieve quota usage data.",
		),
	)

	// Build the provider chain: Fetcher → Cache.
	provider := quota.NewCache(
		quota.NewFetcher(creds.AuthCookie),
		60*time.Second,
	)

	RegisterTools(s, provider)

	sseSrv := server.NewSSEServer(s)
	httpSrv := &http.Server{
		Addr:    addr,
		Handler: sseSrv,
	}

	fmt.Fprintf(os.Stderr, "MCP server starting on %s\n", addr)
	log.Printf("MCP server listening on %s", addr)
	return httpSrv.ListenAndServe()
}
