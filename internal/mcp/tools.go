//go:build mcp

package mcp

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/rodowen/oc-go-monitor/internal/quota"
)

// newQuotaFetchTool creates the quota_fetch tool definition.
func newQuotaFetchTool() mcp.Tool {
	return mcp.NewTool("quota_fetch",
		mcp.WithDescription("Fetch OpenCode Go plan quota usage. Returns quota data for rolling 5-hour, weekly, and monthly windows including usage percentage, limits, and reset timers."),
		mcp.WithString("workspace_id",
			mcp.Description("OpenCode workspace ID (override)"),
		),
		mcp.WithString("auth_cookie",
			mcp.Description("Auth cookie for authenticated requests (override)"),
		),
	)
}

// RegisterTools registers all MCP tools on the given server.
func RegisterTools(s *server.MCPServer, provider quota.QuotaProvider) {
	tool := newQuotaFetchTool()
	s.AddTool(tool, handleQuotaFetch(provider))
}

// handleQuotaFetch returns a ToolHandlerFunc that fetches quota via the
// given provider and returns the result as a JSON text response.
func handleQuotaFetch(provider quota.QuotaProvider) server.ToolHandlerFunc {
	return func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		snapshot, err := provider.FetchUsage(ctx)
		if err != nil {
			return mcp.NewToolResultError(
				fmt.Sprintf("Failed to fetch quota: %v", err),
			), nil
		}
		return mcp.NewToolResultJSON(snapshot)
	}
}
