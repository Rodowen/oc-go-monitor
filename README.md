# oc-go-monitor

OpenCode Go Expense Monitor — CLI tool to fetch and display OpenCode Go plan quota usage.

## Install

```bash
go install github.com/rodowen/oc-go-monitor/cmd/oc-go-monitor@latest
```

## Usage

### CLI mode (default)

```bash
# Set credentials
export OPENCODE_GO_WORKSPACE_ID="your-workspace-id"
export OPENCODE_GO_AUTH_COOKIE="your-auth-cookie"

# Run with table output (default)
oc-go-monitor

# Run with JSON output
oc-go-monitor --json
```

Exit codes: `0` (usage <70%), `1` (≥70%, <90%), `2` (≥90%).

### MCP server mode

Build with the MCP build tag:

```bash
go build -tags=mcp -o oc-go-monitor ./cmd/oc-go-monitor
oc-go-monitor --mcp
```

The MCP server starts on `:8080` and exposes a `quota_fetch` tool via Server-Sent Events (SSE) transport. Connect any MCP-compatible client (e.g., LLM agents supporting the Model Context Protocol) to `http://localhost:8080/sse`.

## Configuration

Credentials are loaded from environment variables or a JSON config file:

| Env var | Config file key | Description |
|---------|----------------|-------------|
| `OPENCODE_GO_WORKSPACE_ID` | `workspace_id` | OpenCode workspace ID |
| `OPENCODE_GO_AUTH_COOKIE` | `auth_cookie` | Auth cookie for API access |

Config file path: `~/.config/opencode-go-expense-monitor/config.json`

## Build tags

| Tag | Effect |
|-----|--------|
| `mcp` | Enables MCP server mode (adds MCP library dependency) |

Without the `mcp` tag, the binary has zero external dependencies beyond `golang.org/x/net`.
