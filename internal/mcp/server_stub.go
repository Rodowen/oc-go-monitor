//go:build !mcp

package mcp

import (
	"errors"

	"github.com/rodowen/oc-go-monitor/internal/config"
)

// ErrMCPUnavailable is returned when the MCP server is not compiled in.
var ErrMCPUnavailable = errors.New("MCP server not available — build with -tags=mcp")

// StartMCPServer returns ErrMCPUnavailable when built without the mcp build tag.
// This ensures the base binary does not depend on MCP library code.
func StartMCPServer(_ config.Credentials, _ string) error {
	return ErrMCPUnavailable
}
