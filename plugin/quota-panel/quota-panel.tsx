// @ts-nocheck
/** @jsxImportSource @opentui/solid */
import type { TuiPlugin, TuiThemeCurrent } from "@opencode-ai/plugin/tui"
import { useTerminalDimensions } from "@opentui/solid"
import { createSignal, createResource, createMemo, Show } from "solid-js"
import { spawn } from "child_process"

const id = "quota-panel"
const BINARY = "oc-go-monitor"

// ── Data types (match QuotaSnapshot from Go binary) ──────────────────────────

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

// ── Fetch function with full error handling ──────────────────────────────────

const fetchQuota = async (): Promise<QuotaSnapshot> => {
  return new Promise((resolve, reject) => {
    const proc = spawn(BINARY, ["--demo", "--json"], { shell: true })
    let stdout = ""
    let stderr = ""

    proc.stdout.on("data", (d: Buffer) => { stdout += d.toString() })
    proc.stderr.on("data", (d: Buffer) => { stderr += d.toString() })

    proc.on("error", (err: Error) => {
      if (err.message.includes("ENOENT") || err.message.includes("not found")) {
        reject(new Error(`Binary '${BINARY}' not found in $PATH. Install oc-go-monitor first.`))
      } else {
        reject(new Error(`Failed to spawn ${BINARY}: ${err.message}`))
      }
    })

    proc.on("close", (code: number | null) => {
      if (code !== 0) {
        return reject(new Error(stderr.trim() || `${BINARY} exited with code ${code}`))
      }
      const trimmed = stdout.trim()
      if (!trimmed) {
        return reject(new Error(`${BINARY} returned empty output`))
      }
      try {
        const parsed = JSON.parse(trimmed)
        if (!parsed.rolling || !parsed.weekly || !parsed.monthly) {
          return reject(new Error("Invalid quota data: missing rolling/weekly/monthly keys"))
        }
        resolve(parsed)
      } catch (e) {
        reject(new Error(`Invalid JSON from ${BINARY}: ${(e as Error).message}`))
      }
    })
  })
}

// ── Bar component with theme-aware colors ────────────────────────────────────

const formatReset = (seconds: number): string => {
  if (seconds < 3600) return `${Math.round(seconds / 60)}m`
  if (seconds < 86400) return `${Math.round(seconds / 3600)}h`
  return `${Math.round(seconds / 86400)}d`
}

const Bar = (props: { label: string; window: QuotaWindow; theme: TuiThemeCurrent; terminalWidth: number }) => {
  const barWidth = createMemo(() => {
    // Reserve ~20 chars for label + text, use rest for bar
    const available = props.terminalWidth - 24
    return Math.max(1, Math.round((props.window.usage_percent / 100) * available))
  })

  const color = createMemo(() => {
    const pct = props.window.usage_percent
    if (pct >= 90) return props.theme.error ?? "#ff6b6b"
    if (pct >= 70) return props.theme.warning ?? "#ffa94d"
    return props.theme.accent ?? "#69db7c"
  })

  return (
    <box flexDirection="column" marginY={0}>
      <box>
        <text bold>{props.label}</text>
        <text>  </text>
        <text fg={color()}>
          ${props.window.used_dollars.toFixed(2)} / ${props.window.limit_dollars.toFixed(2)}
          ({props.window.usage_percent.toFixed(1)}%)
        </text>
      </box>
      <box>
        <box width={barWidth()} height={1} bg={color()} />
      </box>
      <text dim>Resets in {formatReset(props.window.resets_in_seconds)}</text>
    </box>
  )
}

// ── Main panel component ─────────────────────────────────────────────────────

const QuotaPanel = (props: { theme: TuiThemeCurrent }) => {
  const dim = useTerminalDimensions()
  const terminalWidth = createMemo(() => dim().width)

  const [data, { refetch }] = createResource<QuotaSnapshot, Error>(fetchQuota)

  return (
    <box flexDirection="column" paddingX={1} paddingY={0}>
      <Show when={!data.loading} fallback={<text>Loading quota…</text>}>
        <Show when={!data.error} fallback={<text fg={props.theme.error}>Quota error: {String(data.error)}</text>}>
          <box flexDirection="column">
            <text bold fg={props.theme.accent}>Quota Usage</text>
            <Bar label="Rolling" window={data()!.rolling} theme={props.theme} terminalWidth={terminalWidth()} />
            <Bar label="Weekly"  window={data()!.weekly}  theme={props.theme} terminalWidth={terminalWidth()} />
            <Bar label="Monthly" window={data()!.monthly} theme={props.theme} terminalWidth={terminalWidth()} />
            <text dim>Fetched: {new Date(data()!.fetched_at).toLocaleTimeString()}</text>
          </box>
        </Show>
      </Show>
    </box>
  )
}

// ── Plugin registration ──────────────────────────────────────────────────────

const tui: TuiPlugin = async (api) => {
  // Visibility state — hidden by default on first load
  const savedVisible = api.kv.get<boolean>("quota-panel-visible", false)
  const [show, setShow] = createSignal(savedVisible)

  // Register slot near the title area (sidebar_title)
  api.slots.register({
    id,
    order: 10,
    slots: {
      sidebar_title(ctx) {
        if (!show()) return null
        return <QuotaPanel theme={ctx.theme.current} />
      },
    },
  })

  // Register toggle command
  api.keymap.registerLayer({
    id: "quota-panel",
    commands: [{
      id: "quota:toggle",
      title: "Toggle Quota Panel",
      description: "Show or hide the quota usage panel",
      onSelect: () => {
        const next = !show()
        setShow(next)
        api.kv.set("quota-panel-visible", next)
      },
    }],
    bindings: [],
  })
}

const plugin = { id: "quota-panel", tui }
export default plugin
