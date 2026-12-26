# System Architecture — 小瑞综合时钟桌面 (EGM Phase 3)

> **Governance Mode**: EGM Mode B — Phase 3 Formal Technical Architecture  
> **Snapshot Date**: 2026-12-26  
> **Status**: `Accepted Baseline` (Converged in Phase 5; code hardening tracked in [`docs/audits/review-resolution.md`](../audits/review-resolution.md))  
> **Approved Baselines**: [`docs/SITEMAP.md`](../SITEMAP.md), [`docs/requirements/requirements-analysis.md`](../requirements/requirements-analysis.md), [`docs/requirements/open-questions.md`](../requirements/open-questions.md), [`docs/research/technical-risks.md`](../research/technical-risks.md)

---

## 1. Architectural Overview

**小瑞综合时钟桌面** is a single-binary, local-first, GPU-native Windows desktop application built in Go (`1.26`) on top of `github.com/vivaui/viva v0.2.4` (Direct3D 11 + DirectWrite).

```mermaid
flowchart TD
    Entry["cmd/worldclock (main.go, singleinstance, Tray)"] --> UI["pkg/ui (Viva Paint, AppState, ProcessPendingWake)"]
    UI --> Win32["Win32 Adapter (window_windows.go, autostart_windows.go)"]
    UI --> Storage["pkg/storage (JSON Store, lastSaved, .bak DR)"]
    UI --> Core["Pure Domain Packages (clock, world, alarm, timer, tracker, sleep, i18n, license, wallpaper)"]
    UI --> Audio["pkg/audio (PCM WAV Synth + winmm.dll)"]
    UI --> Net["Optional Read-Only Network Clients (iploc, weather, rss)"]
    Storage --> Disk["%APPDATA%/XiaoruIntegratedClockDesktop/settings.json"]
    Net --> Ext["Optional External APIs (Target: HTTPS-Only per ADR-002)"]
```

---

## 2. Threading, Event Loop & Zero-Idle-Redraw Model

1. **Single-Threaded UI State Machine**:
   - All mutations to `ui.AppState` and all `flex.View.Draw` layout passes execute exclusively on Viva's locked OS window thread (`runtime.LockOSThread`).
   - Background goroutines (async file dialogs, single-instance IPC, 6h IP/weather/history HTTP fetches, `SchedulePreciseWake` one-shot alarm timer) **never** touch UI state directly; they publish via mutex-guarded fields and call `AppState.Invalidate()` (`PostMessage(wmRedraw)`).
2. **Strict `OnWake` Boundary for Win32 Window Mutations ([`ADR-001`](../adr/ADR-001-deferred-win32-window-mutations.md))**:
   - Calling Win32 `SetWindowPos` or `ShowWindow` synchronously inside `Paint` triggers synchronous `WM_SIZE` → `OnResize` → `Paint` reentrancy, corrupting `flex.Frame` node buffers.
   - All native window geometry, Z-order (`SetTopmost`), and `Show()` mutations triggered from `Paint`, `flex.View.Draw`, or background goroutines are marshaled into `wakeMu`-protected pending slots (last-write-wins coalescing) and executed inside `cfg.OnWake` (`AppState.ProcessPendingWake()`), strictly outside `Paint`. Direct `win.Show()` inside UI-thread `OnReopen` / tray menu callbacks is safe because those run outside `Paint`.
   - The one-shot 45ms drag-end verification timer (`pkg/ui/state.go`) never calls Win32 from the timer goroutine; it writes `pendingEdgeVerifyShrink` under `wakeMu` and calls `Invalidate()` to marshal back onto the UI thread, and must be cancelled on `ExitEdgeBar`/`OnClosed` (Phase 8: `GF-013`).
3. **Zero Idle Redraw Discipline**:
   - No polling goroutines or heartbeat timers exist while idle.
   - `Paint` schedules the next wakeup solely via `canvas.RequestFrameIn(delay)` aligned to the next second/minute boundary (target Phase 8: `40ms` restricted strictly to an actively running centisecond stopwatch; countdown & Pomodoro aligned to `1s` per `GF-013`) and wallpaper slide deadline.
   - When minimized to the system tray, a deduplicated single-shot `time.AfterFunc` (`SchedulePreciseWake`) wakes the window at the earliest upcoming deadline across alarms, active countdown timers, Pomodoro phases, and sleep sessions (Phase 8: `GF-003`), cancelled cleanly on `OnClosed`.

---

## 3. Data Persistence & Disaster Recovery Architecture

- **Storage Path**: `%APPDATA%\XiaoruIntegratedClockDesktop\settings.json` (plus `settings.json.bak`).
- **Read Paths**:
  - `Store.Get()` returns a deep-copied `Settings` struct (isolating `WorldCities`, `Alarms`, `Timers`, `Wallpaper.ImagePaths`).
  - `Store.GetPrefs()` returns scalar preferences with zero slice allocation for hot `Paint` paths.
- **Write Path (Target Hardened Spec — `GF-001`)**:
  - Serializes JSON in memory and compares against `lastSaved` bytes; identical payloads skip disk I/O (`0 B` written).
  - Writes previous valid snapshot to `.bak` via temp-file + `Sync()` + `Close()` + `os.Rename`, then atomically replaces `settings.json` via `settings.json.tmp` + `Sync()` + `Close()` + `os.Rename`.
  - On any disk write error (e.g., AV lock or permission error), `lastSaved` MUST NOT advance and the error is returned/logged (`GF-014`).
  - During `.bak` recovery in `Load()`, the valid `.bak` payload MUST NOT be overwritten with the corrupted primary file (`GF-001`).
  - Automatic wallpaper slideshow rotation advances an in-memory cursor only (zero periodic disk wear).
- **Recovery**: On startup, if `settings.json` is missing/corrupt/empty, `Store` automatically restores from `settings.json.bak` or falls back to `DefaultSettings()` if both files are unreadable.

---

## 4. External Network & Security Architecture ([`ADR-002`](../adr/ADR-002-https-bounded-external-apis.md))

- **Core Offline Guarantee**: Clocks, dual calendar, world clocks, alarms, timers, stopwatch, Pomodoro, sleep mode, and wallpaper carousel require zero network access.
- **Optional Read-Only Outbound Calls (Target Hardened Spec)**:
  - Dedicated `*http.Client` per service with HTTPS-only `CheckRedirect` (blocking HTTPS→HTTP downgrades) and exponential failure backoff (`5m → 15m → 60m`) to eliminate offline retry storms (`GF-002`, `GF-005`).
  - **IP Geolocation (`pkg/iploc`)**: Single verified HTTPS endpoint, `4s` timeout, `io.LimitReader(resp.Body, 64*1024)`, ISO `CountryCode` localization fallback, 6-hour memory cache, OS-region offline fallback (`GF-006`).
  - **Live Weather (`pkg/weather`)**: HTTPS `api.open-meteo.com`, `5s` timeout, `1 MiB` response cap, 6-hour cache, offline city fallback.
  - **On This Day in History (`pkg/rss`)**: HTTPS Baidu Baike & Wikipedia APIs with independent `3.5s` per-provider sub-timeouts, `2 MiB` response cap, daily cache, curated offline archive (`GF-005`).
- **Zero Telemetry**: No developer-operated backend servers, no analytics SDKs, no user accounts, no PII upload.

---

## 5. Explicitly N/A Architecture Sections

Per EGM Phase 3 honesty rules, the following standard enterprise sections are **Not Applicable (N/A)** to this local-first native desktop application:
- **Containerization / Docker / Kubernetes**: N/A — ships as a native Windows PE executable, MSI, and Setup installer.
- **Server-Side Microservices / REST API Gateway**: N/A — zero developer-hosted backend infrastructure.
- **Relational Database & Schema Migrations**: N/A — single local JSON configuration file with backward-compatible field defaults.
- **Web Frontend / Bundler / SSR / CDN**: N/A — GPU-native Viva rendering with zero WebView/HTML/JS.

---

## 6. Glossary (`GF-012`)

| Term | Definition |
| :--- | :--- |
| **EGM Mode B** | Full 13-phase Engineering Governance Methodology lifecycle (Phase 0 Bootstrap → Phase 13 Next-Version Plan) with mandatory stop gates. |
| **Goldfish Review** | Phase 4/10 independent audit performed by fresh-context read-only subagents with zero prior conversation bias. |
| **`vivahead`** | Optional Go build tag (`cmd/worldclock/main_headless.go`) enabling Viva's headless stdin line-protocol harness; excluded from release builds. |
| **`full-test` License Mode** | Local development/QA license state in `pkg/license` that unlocks all features without payment; gated before Microsoft Store submission (`ADR-004`). |
| **`StartupApproved`** | Windows 10/11 Registry binary key (`HKCU\...\Explorer\StartupApproved\Run`) synced alongside `Run` so Task Manager recognizes autostart as enabled. |
| **Themida** | Optional third-party Windows PE obfuscator/packer (`packaging/themida/`); excluded from automated releases due to high AV heuristic false positives. |
