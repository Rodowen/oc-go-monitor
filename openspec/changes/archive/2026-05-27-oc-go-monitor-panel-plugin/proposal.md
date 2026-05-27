# Proposal: oc-go-monitor Panel Plugin

## Intent

Enable `oc-go-monitor` to appear as a toggleable panel in OpenCode Go's right sidebar. Users cannot test the tool today because it requires live credentials — adding a `--demo` flag solves the bootstrapping problem. The plugin then spawns the binary to render live quota data without needing MCP.

## Scope

### In Scope
- `--demo` flag + `DemoProvider` implementation generating realistic mock `QuotaSnapshot` data
- TUI plugin (`quota-panel.tsx`) registering in `sidebar_content` slot with a toggle command
- Strict TDD: demo provider tests written before implementation
- Plugin installation docs (user-facing README additions)

### Out of Scope
- MCP server changes (stays build-tagged, untouched by this change)
- Real credential-based fetch integration in the plugin (uses `--demo` today, real fetch later)
- Webview/LSP-based approaches — only TUI sidebar slot target
- Changes to core `Fetcher`/`Scraper`/`Cache` provider chain

## Capabilities

### New Capabilities
- `demo-mode`: Binary generates realistic mock quota data when `--demo` flag is set, enabling plugin development and user demos without credentials
- `quota-panel`: TypeScript/SolidJS TUI plugin that spawns `oc-go-monitor --demo --json`, parses stdout, and renders panel view

### Modified Capabilities
- None

## Approach

### Go Binary Changes
1. Add `--demo` bool flag in `main()` alongside existing flags
2. Create `internal/quota/demo.go` implementing `QuotaProvider` — static `QuotaSnapshot` with realistic hardcoded values:
   - Rolling: ~45% used of $12
   - Weekly: ~60% used of $30
   - Monthly: ~25% used of $60
   - `FetchedAt` set to `time.Now()`
3. Wire `DemoProvider` into provider chain when `--demo` is set (replaces Fetcher → Scraper → Cache chain entirely for demo mode)
4. TDD: `internal/quota/demo_test.go` before implementation

### TUI Plugin
1. Location: `plugin/quota-panel/quota-panel.tsx` (or user's OpenCode Go plugin dir)
2. Uses `@opencode-ai/plugin/tui` (check actual package name at runtime)
3. On init + refresh: spawn `oc-go-monitor --demo --json` as child process via `window.spawnCommand()` or equivalent
4. Parse stdout as JSON → render display component
5. Register command `quota:toggle` / `/quota-toggle` — show/hide panel
6. No external runtime deps beyond Go binary and OpenCode plugin API

> **Risk**: OpenCode Go plugin API for TUI slots may differ from webview APIs. If `sidebar_content` slot doesn't exist or uses different props, we'll need to adapt. Mitigation: start with a minimal working plugin and iterate.

## Affected Areas

| Area | Impact | Description |
|------|--------|-------------|
| `cmd/oc-go-monitor/main.go` | Modified | Add `--demo` flag and demo provider wiring |
| `internal/quota/demo.go` | New | `DemoProvider` implementation |
| `internal/quota/demo_test.go` | New | Tests for demo provider |
| `plugin/quota-panel/quota-panel.tsx` | New | TUI sidebar plugin |

## Risks

| Risk | Likelihood | Mitigation |
|------|------------|------------|
| OpenCode Go TUI sidebar plugin API differs from webview | Medium | Verify plugin API in OpenCode Go docs/source; minimal viable plugin first |
| Demo data format diverges from real `QuotaSnapshot` | Low | Match `types.go` exactly; add integration test later |
| Plugin path/loading mechanism unclear | Medium | Document both project-root and user plugin dir install options |

## Rollback Plan

- Go changes: `git checkout` removes demo flag and demo provider; no schema changes
- Plugin: delete `plugin/quota-panel/` directory
- No persistent state to clean up

## Dependencies

- OpenCode Go TUI plugin SDK (`@opencode-ai/plugin/tui`) — verify package name and slot API before implementation
- Go 1.26.1 (already in use)

## Success Criteria

- [ ] `oc-go-monitor --demo --json` outputs valid JSON matching `QuotaSnapshot` schema
- [ ] All 38 existing tests pass (no regression)
- [ ] New `demo_test.go` passes with TDD (RED → GREEN)
- [ ] TUI plugin renders panel when loaded in OpenCode Go
- [ ] `quota:toggle` command shows/hides the panel
- [ ] Installation docs explain how to install and use the plugin
