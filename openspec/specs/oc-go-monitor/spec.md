# Delta Spec: oc-go-monitor Panel Plugin

## Capability: demo-mode

### Requirements

| ID | Requirement | Type |
|---|---|---|
| D1 | `cmd/oc-go-monitor/main.go` MUST accept a `--demo` boolean flag alongside existing `--json` and `--mcp` flags. | ADDED |
| D2 | When `--demo` is set, the binary MUST skip credential loading and use `DemoProvider` directly, bypassing `Fetcher`, `Scraper`, and `Cache`. | ADDED |
| D3 | `internal/quota/demo.go` MUST expose `DemoProvider` that implements `quota.QuotaProvider`. | ADDED |
| D4 | `DemoProvider.FetchUsage` MUST return a `QuotaSnapshot` with: Rolling `UsagePercent` ~45% of `$12`, Weekly ~60% of `$30`, Monthly ~25% of `$60`; `FetchedAt` set to `time.Now()`. | ADDED |
| D5 | Demo mode MUST reuse existing formatter and `computeExitCode` logic — no special-casing in output or exit behaviour. | ADDED |

### Scenarios

#### Scenario: D1 — Demo with JSON output
- GIVEN the binary is built
- WHEN invoked with `--demo --json`
- THEN stdout MUST contain valid JSON with keys `rolling`, `weekly`, `monthly`, `fetched_at`
- AND the process MUST exit with code `1` (warning, max usage ≥70%)

#### Scenario: D2 — Demo with table output
- GIVEN the binary is built
- WHEN invoked with `--demo` without `--json`
- THEN stdout MUST contain a human-readable table with the three windows
- AND the process MUST exit with code `1`

#### Scenario: D3 — Demo bypasses missing credentials
- GIVEN no `OPENCODE_GO_*` env vars or config file exist
- WHEN the binary is invoked with `--demo`
- THEN the process MUST NOT fail with credential errors
- AND MUST output the demo snapshot successfully

#### Scenario: D4 — Demo data is internally consistent
- GIVEN `DemoProvider.FetchUsage` is called
- THEN `UsedDollars` for each window MUST equal `LimitDollars * UsagePercent / 100`
- AND `ResetsIn` MUST be a positive `time.Duration`
- AND `FetchedAt` MUST be within the last second of the call

## Capability: quota-panel

### Requirements

| ID | Requirement | Type |
|---|---|---|
| P1 | The TypeScript/SolidJS plugin MUST register in the OpenCode Go `sidebar_content` TUI slot. | ADDED |
| P2 | The plugin MUST spawn `oc-go-monitor --demo --json` as a child process on initial load and on each refresh cycle. | ADDED |
| P3 | The plugin MUST parse the spawned process stdout as JSON conforming to the `QuotaSnapshot` shape (`rolling`, `weekly`, `monthly`, `fetched_at`). | ADDED |
| P4 | The plugin MUST register a `quota:toggle` command that shows or hides the panel from the sidebar slot. | ADDED |
| P5 | The plugin MUST render an error state when the binary is not found, exits non-zero, or returns non-JSON output. | ADDED |

### Scenarios

#### Scenario: P1 — Panel renders on load
- GIVEN OpenCode Go has loaded the plugin
- WHEN the sidebar slot is active
- THEN the panel MUST display the three quota windows with `usage_percent` and `limit_dollars`

#### Scenario: P2 — Toggle hides and restores
- GIVEN the panel is visible in the sidebar
- WHEN the user invokes `quota:toggle`
- THEN the panel MUST be hidden
- AND a second invocation MUST render it again

#### Scenario: P3 — Binary missing
- GIVEN `oc-go-monitor` is absent from `PATH`
- WHEN the plugin attempts to spawn it
- THEN the panel MUST show an error indicating the binary is missing
- AND MUST NOT crash the host application

#### Scenario: P4 — Invalid JSON from binary
- GIVEN the spawned process prints non-JSON text to stdout
- WHEN the plugin parses the output
- THEN the panel MUST show an error about invalid JSON
- AND MUST NOT crash the host application
