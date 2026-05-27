# Tasks: oc-go-monitor Panel Plugin

## Review Workload Forecast

| Field | Value |
|-------|-------|
| Estimated changed lines | ~350–420 |
| 400-line budget risk | Medium |
| Chained PRs recommended | Yes |
| Suggested split | PR 1: Go demo-mode (demo.go + main.go wiring) → PR 2: TUI plugin (quota-panel.tsx) |
| Delivery strategy | force-chained |
| Chain strategy | stacked-to-main |

Decision needed before apply: No
Chained PRs recommended: Yes
Chain strategy: stacked-to-main
400-line budget risk: Medium

### Suggested Work Units

| Unit | Goal | Likely PR | Notes |
|------|------|-----------|-------|
| 1 | `demo-mode` capability in Go binary | PR 1 (base=main) | Standalone; binary gains `--demo` flag |
| 2 | `quota-panel` TUI plugin | PR 2 (base=PR 1) | Depends on binary supporting `--demo --json` |

---

## Phase 1: Go Demo Mode — Foundation

### PR 1: DemoProvider + flag wiring

- [x] **1.1** Create `internal/quota/demo_test.go` — TDD RED (write failing tests FIRST)
  - `TestDemoProvider_ImplementsQuotaProvider`: compile-time check `var _ QuotaProvider = (*DemoProvider)(nil)`
  - `TestDemoProvider_FetchUsage_ReturnsExpectedValues`: table test — Rolling 45%/12, Weekly 60%/30, Monthly 25%/60; verify UsedDollars == LimitDollars * UsagePercent / 100 and ResetsIn > 0
  - `TestDemoProvider_FetchUsage_ReturnsNilError`: `if err != nil { t.Fatalf(...) }`
  - All tests in `internal/quota/`; run with `go test ./internal/quota/...`

- [x] **1.2** Create `internal/quota/demo.go` — TDD GREEN (make tests pass)
  - Package `quota`, struct `DemoProvider{}`, `NewDemoProvider() *DemoProvider`
  - `FetchUsage(_ context.Context) (QuotaSnapshot, error)` returning static snapshot:
    - Rolling: UsagePercent=45, LimitDollars=12, UsedDollars=5.40, ResetsIn=30m
    - Weekly: UsagePercent=60, LimitDollars=30, UsedDollars=18.00, ResetsIn=2h
    - Monthly: UsagePercent=25, LimitDollars=60, UsedDollars=15.00, ResetsIn=5d
    - FetchedAt: `time.Now()`
  - `var _ QuotaProvider = (*DemoProvider)(nil)` compile-time check
  - Tests must pass: `go test ./internal/quota/...`

- [x] **1.3** Modify `cmd/oc-go-monitor/main.go` — wire `--demo` flag
  - Add `demoFlag := flag.Bool("demo", false, "Use demo data instead of live API")` alongside existing flags
  - After `flag.Parse()` and env-var base URL override, wrap credential + provider creation in `if !*demoFlag { ... }`
  - When `*demoFlag == true`: skip `config.LoadCredentials()` call entirely; set `provider = quota.NewDemoProvider()` directly; skip MCP mode (demo is CLI-only)
  - No changes to formatter or `computeExitCode` — demo uses same output path
  - File: `cmd/oc-go-monitor/main.go`

- [x] **1.4** Modify `cmd/oc-go-monitor/main_test.go` — add `--demo` flag tests
  - `TestDemoFlag_ExistsAndDefaultsFalse`: parse empty args, assert `*demoFlag == false`
  - `TestIntegration_DemoMode_SkipsCredentialError` (requires mock server or no creds): build binary, run `--demo` with no env vars, assert exit code 0 and non-empty output
  - `TestIntegration_DemoMode_JSONOutput`: build, run `--demo --json`, unmarshal JSON, verify keys `rolling`, `weekly`, `monthly`, `fetched_at`
  - `TestIntegration_DemoMode_TableOutput`: build, run `--demo`, assert stdout contains "Rolling" / "Weekly" / "Monthly"
  - All tests skip if `testing.Short()`
  - File: `cmd/oc-go-monitor/main_test.go`

---

## Phase 2: TUI Plugin — quota-panel

### PR 2: quota-panel.tsx (depends on PR 1)

- [x] **2.1** Create `plugin/quota-panel/quota-panel.tsx` — TUI plugin entry point
  - Export `id: "quota-panel"`
  - Export `tui: TuiPlugin` async function
  - Use `child_process` (standard import, no `node:` prefix per user decision) to `spawn('oc-go-monitor', ['--demo', '--json'], { shell: true })`
  - On success: parse `stdout` as JSON → `QuotaSnapshot`
  - On non-zero exit: reject with stderr or `exit {code}` error
  - On JSON parse error: reject with parse error
  - Graceful error handling: binary-not-found → error state, non-zero exit → error state, invalid JSON → error state — no crashes

- [x] **2.2** Register slot near title area (not `sidebar_content`) and toggle command
  - `api.slots.register(...)` — registered in `sidebar_title` slot (near title area per user decision)
  - Auto-size panel width
  - `api.keymap.registerLayer(...)` with `quota:toggle` command
  - Toggle persists visibility via `api.kv.set('quota-panel-visible', bool)`
  - Panel hidden by default on first load

- [x] **2.3** Render quota bars with error states
  - `<QuotaPanel>` component using SolidJS signals
  - `createResource(fetchQuota)` for async data fetching
  - Loading state: "Loading quota…"
  - Error state: "Quota error: {message}" in error color
  - Success state: three bar rows (Rolling / Weekly / Monthly) with usage_percent text + bar
  - Bars auto-scale to terminal width; no fixed pixel widths
  - Theme-aware colors via `ctx.theme.current`

- [x] **2.4** Update `README.md` with plugin installation/usage
  - Section: "TUI Plugin — quota-panel"
  - How to install plugin file to OpenCode Go plugin directory
  - How to invoke `/quota:toggle` or keybinding to show/hide panel
  - Prerequisites: `oc-go-monitor` binary in `$PATH`
  - File: `README.md`

---

## Phase 3: Verification

- [ ] **3.1** Run `go test ./...` — all 38 existing tests pass
- [ ] **3.2** Run `go test ./internal/quota/...` — DemoProvider tests pass
- [ ] **3.3** Build binary: `go build ./cmd/oc-go-monitor` — no errors
- [ ] **3.4** Smoke test `oc-go-monitor --demo --json` — outputs valid JSON
- [ ] **3.5** Smoke test `oc-go-monitor --demo` — outputs table with Rolling/Weekly/Monthly
- [ ] **3.6** Verify `--demo` works without env vars (no credential errors)
- [ ] **3.7** Visual inspection: plugin loads in OpenCode Go, toggle command works, error states render correctly

---

## Dependency Order

```
PR 1 (Go demo-mode):
  1.1 demo_test.go (RED)
  1.2 demo.go (GREEN)
  1.3 main.go wiring
  1.4 main_test.go flag + integration tests
  → Merge PR 1

PR 2 (TUI plugin):
  2.1 quota-panel.tsx
  2.2 slot + command registration
  2.3 render + error states
  2.4 README.md
  → Merge PR 2 (stacked on PR 1)

Phase 3 verification runs after each PR
```

## Key Constraints

- Strict TDD for Go: always write test (RED) before implementation (GREEN)
- DemoProvider is standalone — does NOT modify existing providers
- `config.LoadCredentials()` is skipped entirely when `--demo` is set — no credential errors in demo mode
- Plugin uses `child_process` (not `node:child_process`) per user decision
- No breaking changes to existing architecture (provider pattern, cache, fallback preserved)