# Module Boundaries & Dependency Rules — 小瑞综合时钟桌面 (EGM Phase 3)

> **Governance Mode**: EGM Mode B — Phase 3 Module Boundaries  
> **Snapshot Date**: 2026-12-26  
> **Status**: `Accepted Baseline` (Converged in Phase 5; see [`review-resolution.md`](../audits/review-resolution.md))

---

## 1. Layering & Dependency Matrix (`GF-010` Reconciled)

| Layer | Packages | Allowed Dependencies | Forbidden Dependencies |
| :--- | :--- | :--- | :--- |
| **L0: Entrypoint** | `cmd/worldclock` | `pkg/ui`, `pkg/storage`, `viva/app`, `viva/ui`, Viva process-lifecycle wrappers (`singleinstance`, system tray) | Raw Win32 window-geometry syscalls (delegate to `pkg/ui`), UI layout logic |
| **L1: Presentation & OS Adapter** | `pkg/ui` | `pkg/*` domain packages, `viva/*`, Win32 syscalls (isolated in `*_windows.go`) | Reflection / `map[string]any` in paint/layout; synchronous `SetWindowPos` inside `Paint` |
| **L2: Persistence** | `pkg/storage` | Domain data models (`alarm`, `license`, `timer`, `wallpaper`, `world`; note: transitive `viva/ui` via `wallpaper` is acknowledged) | `pkg/ui`, direct `viva/*` imports, network packages |
| **L3: Pure Domain & Services** | `alarm`, `audio`, `clock`, `i18n`, `iploc`, `license`, `rss`, `sleep`, `timer`, `tracker`, `wallpaper`, `weather`, `world` *(plus `action`, scheduled for removal)* | Go stdlib; isolated OS syscalls in `*_windows.go` (`audio` `winmm.dll`, `clock` `kernel32.dll`); `viva/ui` in `wallpaper` for bitmap upload | `pkg/ui`, `pkg/storage`, `testing` in non-`_test.go` files |

---

## 2. Target Boundary Cleanups (Aligned with Approved Phase 1–5 Decisions)

| Target | Current Violation / Drift | Target State (Phase 8 Execution) | Governing ADR / Finding |
| :--- | :--- | :--- | :--- |
| `pkg/action` | Unwired standalone package | Remove package cleanly (`OQ-002` Option B) | [`ADR-003`](../adr/ADR-003-dead-code-and-production-hygiene.md) |
| `pkg/clock`, `pkg/i18n`, `pkg/storage` | Residual `StyleAnalog`, `ComputeAnalogGeometry`, `Settings.ClockStyle`, `clock.style_analog` | Remove dead analog code/i18n & `Settings.ClockStyle` field (Go `json.Unmarshal` ignores legacy keys) | [`ADR-003`](../adr/ADR-003-dead-code-and-production-hygiene.md), `GF-010` |
| `pkg/rss/rss.go` & `pkg/audio/player_windows.go` | Production files import `"testing"` (`rss.go:13`, `player_windows.go:7`) | Remove `"testing"` from both; inject offline/mute hooks in tests | [`ADR-003`](../adr/ADR-003-dead-code-and-production-hygiene.md), `GF-004` |
| `pkg/iploc`, `pkg/weather`, `pkg/rss` | Plaintext HTTP + unbounded read (`iploc`), `http.DefaultClient` + malformed JSON tag (`rss`), offline retry storm (`iploc`/`weather`), no HTTPS `CheckRedirect` | Dedicated `*http.Client`, HTTPS-only + `CheckRedirect`, `io.LimitReader`, exponential backoff, fix `rss.go:257` tag | [`ADR-002`](../adr/ADR-002-https-bounded-external-apis.md), `GF-002`, `GF-005`, `GF-006` |
| `pkg/storage/settings.go` | Non-atomic `os.WriteFile` + `.bak` overwritten with corrupt primary on recovery | True temp+`Sync()`+`os.Rename` atomic write; preserve valid `.bak` during recovery | `GF-001` |
| `pkg/ui/app.go`, `pkg/ui/state.go`, `cmd/worldclock/main.go` | Per-frame `SchedulePreciseWake` alloc + missing timer/sleep wake, 40ms cadence on 1s timers, tray toggle missing `Invalidate()` | Deduplicated earliest-deadline wake + `CancelPreciseWake()`, 40ms stopwatch-only, tray `Invalidate()` | [`ADR-001`](../adr/ADR-001-deferred-win32-window-mutations.md), `GF-003`, `GF-008`, `GF-013` |
| `docs/PRIVACY_POLICY.md`, `docs/MICROSOFT_STORE_LISTING.md`, `docs/DEVELOPER_GUIDE_*.md`, root legacy docs | Privacy disclosure gap, duplicate/outdated store copy, binary size drift, root legacy specs | Align privacy/store/guide docs (re-measure binary size post-cleanup across ZH/EN/JA) and archive legacy root specs under `docs/archive/` | [`ADR-004`](../adr/ADR-004-windows-first-distribution-and-compliance.md), `GF-014` |

---

## 3. Verification Boundaries

- Every package under `cmd/` and `pkg/` MUST maintain unit tests passing under `go test -race ./... -count=1`.
- UI interaction & reentrancy invariants MUST be verified headlessly via `app.Driver` in `pkg/ui/app_test.go`.
- Rendering performance regressions MUST be monitored via `go test -run '^$' -bench . -benchmem ./pkg/ui ./pkg/wallpaper`.
