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

## TUI Plugin — quota-panel

A SolidJS TUI plugin that renders your OpenCode Go quota usage as a toggleable panel in the sidebar title area.

### Prerequisites

- `oc-go-monitor` binary must be in your `$PATH`
- OpenCode Go with TUI plugin support

### Installation

1. Copy the plugin file to your OpenCode Go plugins directory:

   ```bash
   # Windows
   copy plugin\quota-panel\quota-panel.tsx %USERPROFILE%\.config\opencode\tui-plugins\

   # macOS / Linux
   cp plugin/quota-panel/quota-panel.tsx ~/.config/opencode/tui-plugins/
   ```

2. Add the plugin to your `tui.json` config (`~/.config/opencode/tui.json`):

   ```json
   {
     "$schema": "https://opencode.ai/tui.json",
     "plugin": [
       "C:\\Users\\rodri\\.config\\opencode\\tui-plugins\\quota-panel.tsx"
     ]
   }
   ```

   Adjust the path to match your OS and home directory.

### Usage

- Run `/quota:toggle` from the command palette to show or hide the panel
- The panel is **hidden by default** on first load
- Visibility state is persisted across sessions via `api.kv`

### What it shows

The panel displays three quota windows with usage bars:

| Window | Description |
|--------|-------------|
| Rolling | Recent rolling quota window |
| Weekly | Weekly quota allocation |
| Monthly | Monthly quota allocation |

Each bar shows: used amount, limit, percentage, and time until reset. Colors are theme-aware (green <70%, orange ≥70%, red ≥90%).

### Error states

The plugin handles these gracefully without crashing OpenCode Go:

- **Binary not found**: Shows error with installation hint
- **Non-zero exit**: Shows stderr or exit code
- **Invalid JSON**: Shows parse error message
- **Empty output**: Shows "empty output" error
