# Apply Progress: oc-go-monitor-panel-plugin

## PR 1: Go Demo Mode — Foundation (Completed)

- [x] **1.1** Create `internal/quota/demo_test.go` — TDD RED
- [x] **1.2** Create `internal/quota/demo.go` — TDD GREEN
- [x] **1.3** Modify `cmd/oc-go-monitor/main.go` — wire `--demo` flag
- [x] **1.4** Modify `cmd/oc-go-monitor/main_test.go` — add `--demo` flag tests

### TDD Cycle Evidence (PR 1)
| Task | RED (test first) | GREEN (implementation) | REFACTOR |
|------|-------------------|------------------------|----------|
| 1.1 | demo_test.go written with failing tests | N/A (test-only task) | N/A |
| 1.2 | N/A | demo.go written, all 1.1 tests pass | N/A |
| 1.3 | N/A | main.go wired with --demo flag | N/A |
| 1.4 | main_test.go tests written | Integration tests pass | N/A |

### Verification (PR 1)
- `go test ./...` — all 38 tests pass
- `go build ./cmd/oc-go-monitor` — no errors
- `oc-go-monitor --demo --json` — valid JSON output confirmed

---

## PR 2: TUI Plugin — quota-panel (Completed)

- [x] **2.1** Create `plugin/quota-panel/quota-panel.tsx` — TUI plugin entry point
  - `child_process.spawn('oc-go-monitor', ['--demo', '--json'], { shell: true })`
  - Full error handling: ENOENT, non-zero exit, invalid JSON, empty output
- [x] **2.2** Register slot + toggle command
  - Slot: `sidebar_title` (near title area, per user decision — NOT sidebar_content)
  - Command: `quota:toggle` with `api.kv` persistence
  - Hidden by default on first load
- [x] **2.3** Render quota bars with loading/error states
  - `createResource` for async fetch
  - Theme-aware colors (green <70%, orange ≥70%, red ≥90%)
  - Auto-scale to terminal width via `useTerminalDimensions`
- [x] **2.4** Update `README.md` with plugin installation/usage

### Verification (PR 2)
- `go test ./...` — all tests pass (no regressions)
- `go build ./cmd/oc-go-monitor` — no errors
- `oc-go-monitor --demo --json` — valid JSON output confirmed
- Plugin file syntactically valid TypeScript/TSX
- README updated with clear installation instructions

---

## Chain Strategy
- Mode: stacked-to-main
- PR 1: base=main (merged)
- PR 2: base=PR 1 branch (ready for review)

## Files Changed (PR 2)
| File | Action | Description |
|------|--------|-------------|
| `plugin/quota-panel/quota-panel.tsx` | Created | SolidJS TUI plugin (~150 lines) |
| `README.md` | Modified | Added "TUI Plugin — quota-panel" section |
| `openspec/changes/.../tasks.md` | Modified | Tasks 2.1-2.4 marked [x] |

## Status
8/8 tasks complete (PR 1: 4/4, PR 2: 4/4). Ready for verify phase.
