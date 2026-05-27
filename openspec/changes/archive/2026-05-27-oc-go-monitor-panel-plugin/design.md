# Design: oc-go-monitor Panel Plugin

## Technical Approach

Two independent deliverables: (1) a `--demo` flag on the Go binary that bypasses all network/auth code and returns a hard-coded `QuotaSnapshot`, and (2) a SolidJS TUI plugin that spawns the binary, parses its JSON stdout, and renders a `sidebar_content` slot. The flags are orthogonal: `--demo` controls data source, `--json` controls output format.

## Architecture Decisions

| Decision | Choice | Alternatives | Rationale |
|----------|--------|--------------|-----------|
| Demo bypass | Skip credential load + entire provider chain when `--demo` | Wrap demo inside `FallbackProvider` | Clean separation; demo needs no auth, no HTTP, no cache |
| Demo data | Static hard-coded values in `DemoProvider` | Randomized / time-varying | Deterministic tests; realistic enough for demos |
| Plugin spawn | `child_process.spawn` from Node built-ins | `api.client` SDK spawn | No spawn API exposed to plugins; Node built-ins are available in TUI runtime |
| Plugin state | SolidJS signals + `api.kv` for toggle persistence | Global store / external state | Minimal, matches existing plugin patterns |
| Plugin refresh | Re-spawn binary on every panel mount/refresh | Long-lived process / WebSocket | Stateless, simpler, no process-leak risk |

## Data Flow

### Demo Mode (CLI)

```
user ──→ oc-go-monitor --demo --json
           │
           ▼
    flag.Parse() → demo=true
           │
           ▼
    SKIP: config.LoadCredentials()
    SKIP: getProvider() chain
           │
           ▼
    DemoProvider.FetchUsage()
    ──→ static QuotaSnapshot{...}
           │
           ▼
    getFormatter(true) → JSONFormatter
           │
           ▼
    stdout → JSON string
```

### TUI Plugin

```
OpenCode Go loads quota-panel.tsx
           │
           ▼
    api.slots.register({ sidebar_content })
    api.keymap.registerLayer({ quota:toggle })
           │
           ▼
    User toggles panel ON
           │
           ▼
    QuotaPanel component mounts
           │
           ▼
    spawn('oc-go-monitor', ['--demo', '--json'])
           │
           ▼
    stdout → JSON.parse() → QuotaSnapshot
           │
           ▼
    Render bars + labels in sidebar_content slot
```

## File Changes

| File | Action | Description |
|------|--------|-------------|
| `cmd/oc-go-monitor/main.go` | Modify | Add `--demo` flag; bypass credentials + provider chain when set |
| `internal/quota/demo.go` | Create | `DemoProvider` implementing `QuotaProvider` with static realistic data |
| `internal/quota/demo_test.go` | Create | TDD tests: interface compliance, exact snapshot values, error=nil |
| `cmd/oc-go-monitor/main_test.go` | Modify | Add `--demo` flag test; add `--demo --json` integration test |
| `plugin/quota-panel/quota-panel.tsx` | Create | SolidJS TUI plugin: spawn, parse, render, toggle |
| `README.md` | Modify | Plugin installation instructions |

## Interfaces / Contracts

### Go — DemoProvider

```go
package quota

// DemoProvider returns a static, realistic QuotaSnapshot for demos.
type DemoProvider struct{}

func NewDemoProvider() *DemoProvider
func (d *DemoProvider) FetchUsage(_ context.Context) (QuotaSnapshot, error)

// compile-time check
var _ QuotaProvider = (*DemoProvider)(nil)
```

**Static data** (matches proposal):
- Rolling: 45% of $12 → Used $5.40, ResetsIn 30m
- Weekly: 60% of $30 → Used $18.00, ResetsIn 2h
- Monthly: 25% of $60 → Used $15.00, ResetsIn 5d
- FetchedAt: `time.Now()` (dynamic)

### main.go — Demo wiring

```go
demoFlag := flag.Bool("demo", false, "Use demo data instead of live API")
// ...
if *demoFlag {
    provider = quota.NewDemoProvider()
} else {
    provider = getProvider(creds.AuthCookie, creds.WorkspaceID)
}
```

> **Critical**: Credential loading is skipped entirely when `--demo` is set. This avoids the "no credentials" error that would block plugin usage.

### TypeScript — Plugin Contract

```typescript
// Data shape from --demo --json stdout
interface QuotaWindow {
  usage_percent: number
  limit_dollars: number
  used_dollars: number
  resets_in_seconds: number
}

interface QuotaSnapshot {
  rolling: QuotaWindow
  weekly: QuotaWindow
  monthly: QuotaWindow
  fetched_at: string
}
```

**Plugin exports**:
- `id: "quota-panel"`
- `tui: TuiPlugin` — registers `sidebar_content` slot + `quota:toggle` command
- Binary path resolution: `oc-go-monitor` in `$PATH`, or `which/where` fallback

## Testing Strategy

| Layer | What to Test | Approach |
|-------|-------------|----------|
| Unit | `DemoProvider` implements `QuotaProvider` | `var _ QuotaProvider = (*DemoProvider)(nil)` compile check |
| Unit | `DemoProvider.FetchUsage` returns expected values | Table test: exact `UsagePercent`, `LimitDollars`, `UsedDollars` per window |
| Unit | `DemoProvider.FetchUsage` returns nil error | `if err != nil { t.Fatalf(...) }` |
| Unit | `--demo` flag exists and defaults false | Parse empty args, assert `*demoFlag == false` |
| Integration | `--demo --json` outputs valid JSON | Build binary, run with flags, `json.Unmarshal` stdout |
| Integration | `--demo` without `--json` outputs table | Build binary, run `--demo`, assert contains "Rolling" |
| Integration | `--demo` skips credential error | Run without env vars, assert exit code 0 |
| E2E (manual) | Plugin renders in OpenCode Go sidebar | Load plugin, toggle panel, visual inspection |

## Migration / Rollout

No migration required. This is purely additive:
1. Merge Go changes → binary supports `--demo`
2. Build/release binary → plugin can spawn it
3. Install plugin file to OpenCode Go plugin dir
4. Toggle panel via command palette or keybinding

Rollback: `git checkout` pre-change commit; delete `plugin/quota-panel/`.

## Open Questions

- [ ] Does OpenCode Go TUI `sidebar_content` slot accept a fixed-width panel or does it auto-size? (Affects bar-chart layout)
- [ ] Is `node:child_process` available without explicit import path in the TUI runtime? (Plugin uses `child_process` — may need `node:child_process` prefix)
- [ ] Should the plugin binary path be configurable via `api.kv` or hard-coded to `oc-go-monitor` in `$PATH`?

## Sequence Diagrams

### 1. Demo Mode CLI Flow

```
┌─────────┐     ┌──────────────┐     ┌─────────────┐     ┌─────────────┐     ┌────────┐
│  User   │     │   main.go    │     │ DemoProvider │     │JSONFormatter│     │ stdout │
└────┬────┘     └──────┬───────┘     └──────┬──────┘     └──────┬──────┘     └───┬────┘
     │                 │                    │                   │                │
     │ oc-go-monitor   │                    │                   │                │
     │ --demo --json   │                    │                   │                │
     │────────────────>│                    │                   │                │
     │                 │ flag.Parse()       │                   │                │
     │                 │ demo=true          │                   │                │
     │                 │ json=true          │                   │                │
     │                 │                    │                   │                │
     │                 │ SKIP LoadCreds     │                   │                │
     │                 │ SKIP getProvider() │                   │                │
     │                 │                    │                   │                │
     │                 │ NewDemoProvider()  │                   │                │
     │                 │ FetchUsage()       │                   │                │
     │                 │───────────────────>│                   │                │
     │                 │                    │ return snapshot   │                │
     │                 │<───────────────────│                   │                │
     │                 │                    │                   │                │
     │                 │ getFormatter(true) │                   │                │
     │                 │ Format(snapshot)   │                   │                │
     │                 │────────────────────────────────────────>│                │
     │                 │                    │                   │ return JSON    │
     │                 │<────────────────────────────────────────│                │
     │                 │                    │                   │                │
     │                 │ fmt.Print(output)  │                   │                │
     │                 │──────────────────────────────────────────────────────────>│
     │                 │                    │                   │                │
     │  {"rolling":...}│                    │                   │                │
     │<────────────────│                    │                   │                │
```

### 2. TUI Plugin Flow

```
┌─────────────┐     ┌──────────────┐     ┌─────────────────┐     ┌──────────────┐
│ OpenCode Go │     │ quota-panel  │     │ oc-go-monitor   │     │   Sidebar    │
│   (Host)    │     │   (Plugin)   │     │   (Binary)      │     │  (Render)    │
└──────┬──────┘     └──────┬───────┘     └────────┬────────┘     └──────┬───────┘
       │                   │                      │                     │
       │ load plugin       │                      │                     │
       │──────────────────>│                      │                     │
       │                   │                      │                     │
       │                   │ slots.register()     │                     │
       │                   │ keymap.register()    │                      │
       │<──────────────────│                      │                     │
       │                   │                      │                     │
       │ user: /quota-toggle│                     │                     │
       │──────────────────>│                      │                     │
       │                   │                      │                     │
       │                   │ spawn(binary,        │                     │
       │                   │   ['--demo','--json'])│                    │
       │                   │─────────────────────>│                     │
       │                   │                      │                     │
       │                   │                      │ --demo --json       │
       │                   │                      │ generate snapshot   │
       │                   │                      │                     │
       │                   │ stdout (JSON)        │                     │
       │                   │<─────────────────────│                     │
       │                   │                      │                     │
       │                   │ JSON.parse()         │                     │
       │                   │ create signals       │                     │
       │                   │                      │                     │
       │                   │ render JSX → slot    │                     │
       │                   │────────────────────────────────────────────>│
       │                   │                      │                     │
       │                   │                      │           [bars+labels]
       │                   │                      │                     │
       │ user: /quota-toggle│                     │                     │
       │──────────────────>│                      │                     │
       │                   │ hide panel           │                     │
       │                   │ (kv.set visible=false)│                    │
       │                   │                      │                     │
```

## Plugin Implementation Sketch

```typescript
// @ts-nocheck
/** @jsxImportSource @opentui/solid */
import type { TuiPlugin, TuiThemeCurrent } from "@opencode-ai/plugin/tui"
import { createSignal, createResource, Show } from "solid-js"
import { spawn } from "node:child_process"

const id = "quota-panel"
const BINARY = "oc-go-monitor"

interface QuotaWindow {
  usage_percent: number
  limit_dollars: number
  used_dollars: number
  resets_in_seconds: number
}

interface QuotaSnapshot {
  rolling: QuotaWindow
  weekly: QuotaWindow
  monthly: QuotaWindow
  fetched_at: string
}

const fetchQuota = async (): Promise<QuotaSnapshot> => {
  return new Promise((resolve, reject) => {
    const proc = spawn(BINARY, ["--demo", "--json"], { shell: true })
    let stdout = ""
    let stderr = ""
    proc.stdout.on("data", (d) => { stdout += d })
    proc.stderr.on("data", (d) => { stderr += d })
    proc.on("close", (code) => {
      if (code !== 0) return reject(new Error(stderr || `exit ${code}`))
      try { resolve(JSON.parse(stdout)) } catch (e) { reject(e) }
    })
  })
}

const Bar = (props: { label: string; pct: number; theme: TuiThemeCurrent }) => (
  <box flexDirection="column">
    <text>{props.label}: {props.pct.toFixed(1)}%</text>
    <box width={Math.round(props.pct / 2)} height={1} bg={props.theme.accent} />
  </box>
)

const QuotaPanel = (props: { theme: TuiThemeCurrent }) => {
  const [data] = createResource(fetchQuota)
  return (
    <Show when={!data.loading} fallback={<text>Loading quota…</text>}>
      <Show when={!data.error} fallback={<text fg={props.theme.error}>Quota error: {String(data.error)}</text>}>
        <box flexDirection="column" padding={1}>
          <Bar label="Rolling" pct={data()!.rolling.usage_percent} theme={props.theme} />
          <Bar label="Weekly"  pct={data()!.weekly.usage_percent}  theme={props.theme} />
          <Bar label="Monthly" pct={data()!.monthly.usage_percent} theme={props.theme} />
        </box>
      </Show>
    </Show>
  )
}

const tui: TuiPlugin = async (api) => {
  const visible = api.kv.get("quota-panel-visible", true)
  const [show, setShow] = createSignal(visible)

  api.slots.register({
    id,
    order: 50,
    slots: {
      sidebar_content(ctx) {
        if (!show()) return null
        return <QuotaPanel theme={ctx.theme.current} />
      }
    }
  })

  api.keymap.registerLayer({
    commands: [{
      id: "quota:toggle",
      title: "Toggle Quota Panel",
      onSelect: () => {
        const next = !show()
        setShow(next)
        api.kv.set("quota-panel-visible", next)
      }
    }],
    bindings: []
  })
}

const plugin = { id: "quota-panel", tui }
export default plugin
```

> **Note**: The plugin uses `node:child_process` import. If the runtime does not resolve `node:` prefix, fall back to `child_process`. The `shell: true` option ensures `oc-go-monitor` is found via `$PATH` on all platforms.
