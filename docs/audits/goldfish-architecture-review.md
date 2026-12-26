# Independent Goldfish Architecture Review (EGM Phase 4)

> **Governance Mode**: EGM Mode B — Phase 4 Independent Goldfish Architecture Review (Read-Only)  
> **Review Date**: 2026-12-26  
> **Reviewers (4 Fresh-Context Read-Only Subagents)**:
> - `egm-design` (Hostile Design Critic)
> - `egm-codebase-details` (Pedantic Codebase Auditor)
> - `egm-zoom-out` (Skeptical Minimalist Architect)
> - `egm-comprehension` (Naive Reader)  
> **Policy**: Zero code edits and zero edits to Phase 1–3 docs during Phase 4. All findings below are deduplicated, severity-ranked, and awaiting Phase 5 Resolution.

---

## Executive Summary

| Severity | Count | Finding IDs |
| :---: | :---: | :--- |
| **Critical** | **1** | `GF-001` |
| **High** | **6** | `GF-002`, `GF-003`, `GF-004`, `GF-005`, `GF-006`, `GF-007` |
| **Medium** | **5** | `GF-008`, `GF-009`, `GF-010`, `GF-011`, `GF-012` |
| **Low** | **2** | `GF-013`, `GF-014` |
| **Total** | **14** | Deduplicated across 4 independent reviewers |

---

## Critical Findings

### `GF-001` [Critical] Non-Atomic Persistence & `.bak` Destruction Bug During Recovery (`pkg/storage/settings.go`)
- **Raised By**: `egm-codebase-details`, `egm-design`, `egm-comprehension`
- **Evidence**: `pkg/storage/settings.go:246-256, 288-296` vs. `docs/architecture/system-architecture.md:45-47`
- **Root Cause & Impact**:
  1. `system-architecture.md` §3 claims `Store` *"atomically replaces `settings.json`"*, but `saveLocked()` (`settings.go:294`) calls `os.WriteFile` directly (in-place truncate + write, no temp file, no `Sync()`, no `os.Rename`), and discards `.bak` write errors (`_ =`).
  2. **Data-Loss Bug on Recovery**: When `settings.json` is corrupt on startup, `Load()` recovers from `.bak`, sets `s.lastSaved = nil`, and calls `saveLocked()`. Inside `saveLocked()` (`settings.go:291-292`), because `len(s.lastSaved) == 0`, it reads the **corrupted `settings.json`** and **overwrites the valid `settings.json.bak`** immediately before non-atomically rewriting `settings.json`. A crash or AV file lock mid-write destroys both files.
- **Recommended Action**:
  - Implement true atomic replacement (`os.CreateTemp` in same dir → write → `Sync()` → `Close()` → `os.Rename`) for both `settings.json` and `.bak`; never discard write errors.
  - During `.bak` recovery in `Load()`, preserve `bakData` as `s.lastSaved` (or skip overwriting `.bak` with the corrupt primary file). Document write-failure invariants in `system-architecture.md`.

---

## High Findings

### `GF-002` [High] Offline / Error HTTP Retry Storm in `pkg/iploc` & `pkg/weather`
- **Raised By**: `egm-design`, `egm-codebase-details`
- **Evidence**: `pkg/iploc/iploc.go:135-196`, `pkg/weather/weather.go:108-198`, `pkg/ui/view_main.go:38,50-52`
- **Root Cause & Impact**: `DrawMainClock` calls `EnsureFresh` on every `Paint` frame. When an HTTP fetch fails (offline, DNS failure, firewall, 429/5xx), neither `iploc` nor `weather` records a failure timestamp/cooldown before clearing `inFlight`. On an offline PC or during upstream outages, the app spawns new goroutines and outbound HTTP attempts indefinitely (up to every 1s or 40ms under `fastTick`), violating `REQ-NFR-001` (zero idle polling) and risking upstream rate-limit bans.
- **Recommended Action**: Add per-key `lastAttempt time.Time` with exponential backoff (e.g., 5m → 15m → 60m) in both `pkg/iploc` and `pkg/weather`, and codify mandatory backoff + failure semantics in `ADR-002`.

### `GF-003` [High] Per-Frame `SchedulePreciseWake` Timer Allocation Churn, Leaks & Missing Timer/Sleep Tray Wakeups
- **Raised By**: `egm-design`, `egm-codebase-details`
- **Evidence**: `pkg/ui/app.go:130-137, 258-263`, `pkg/ui/state.go:467-487`
- **Root Cause & Impact**:
  1. `Paint` calls `SchedulePreciseWake(nextAlarm)` on **every** frame (1 Hz idle, 25 Hz during `fastTick`), stopping and allocating a new `time.AfterFunc` + closure each frame — violating `AGENTS.md` per-paint allocation rules.
  2. When all alarms are disabled/deleted or on `OnClosed`, `bgTimer` is never stopped.
  3. Only `Scheduler.NextOccurrence(now)` is scheduled; active countdown timers (`TimerMgr`), Pomodoro phase ends (`Tracker`), and sleep timers (`Sleep`) are omitted and will miss expiry if the window is hidden to the tray.
- **Recommended Action**: Track `bgTimerTarget time.Time` under `bgTimerMu` and skip resetting when unchanged; compute the earliest deadline across alarms, active timers, Pomodoro, and sleep; add `CancelPreciseWake()` called when no deadline exists and in `cfg.OnClosed`.

### `GF-004` [High] Undocumented Production `"testing"` Import in `pkg/audio/player_windows.go` & Cross-Package Test Guard Gap in `ADR-003`
- **Raised By**: `egm-codebase-details`, `egm-zoom-out`, `egm-comprehension`
- **Evidence**: `pkg/audio/player_windows.go:7,35,55,66`, `pkg/rss/rss.go:13,121-123`, `docs/adr/ADR-003-dead-code-and-production-hygiene.md:13`
- **Root Cause & Impact**:
  1. `pkg/audio/player_windows.go:7` **also** imports `"testing"` and calls `testing.Testing()` in production code (omitted from `module-boundaries.md` and `ADR-003`). Fixing only `pkg/rss/rss.go` still links `testing` into release binaries.
  2. `ADR-003`'s proposed fix ("an internal boolean / test helper set in `rss_test.go`") would break cross-package tests (`pkg/ui/app_test.go`), causing UI tests to fire live internet requests unless an explicit injectable hook is configured.
- **Recommended Action**: Add `pkg/audio/player_windows.go` to `ADR-003`; replace `testing.Testing()` in both `pkg/rss` and `pkg/audio` with clean injectable fetcher/player hooks (matching `pkg/iploc.SetMockFetcher`) configured in `setupTestApp(t)` / `*_test.go`, eliminating `"testing"` from all production code.

### `GF-005` [High] `pkg/rss/rss.go` Global `http.DefaultClient`, Shared Fallback Timeout Starvation & Malformed JSON Tag
- **Raised By**: `egm-design`, `egm-codebase-details`
- **Evidence**: `pkg/rss/rss.go:137-146, 205, 220, 257, 278, 295`
- **Root Cause & Impact**:
  1. Uses global `http.DefaultClient` (no client-level timeout; no HTTPS-downgrade `CheckRedirect` guard across `rss`, `iploc`, or `weather`).
  2. `EnsureFetchedAsync` shares a single 6s context across primary + fallback fetches; if primary hangs 6s, fallback fails immediately with `context.DeadlineExceeded`.
  3. `wikiResponse.Events[].Pages[].Title` has a malformed struct tag (`json:" normalizedtitle"` with leading space), silently preventing unmarshaling.
- **Recommended Action**: Give `FeedStore` a dedicated `*http.Client`, allocate per-provider sub-timeouts (e.g., 3.5s + 3.5s), add HTTPS-only `CheckRedirect` to `iploc`/`weather`/`rss`, and fix `json:"normalizedtitle"`.

### `GF-006` [High] `ADR-002` IP Provider Ambiguity, Localization Regression & Unverified Commercial ToS
- **Raised By**: `egm-design`, `egm-zoom-out`, `egm-comprehension`
- **Evidence**: `docs/adr/ADR-002-https-bounded-external-apis.md:11-13`, `pkg/iploc/iploc.go:203-208`
- **Root Cause & Impact**:
  1. `ADR-002` leaves the replacement HTTPS IP provider open-ended (`ipwho.is` vs. `api.ip.sb`) without verifying commercial ToS/quotas or language localization (`zh`/`ja` badges would regress to English on English-only APIs).
  2. Multi-provider fallback adds duplicate parsers and 2× latency for an optional badge that already falls back to OS region.
  3. Exact timeout budgets, truncation (`>64 KiB`), and negative-caching rules are unspecified.
- **Recommended Action**: Lock **one** verified HTTPS endpoint with `io.LimitReader(64 KiB)`, add ISO `CountryCode` → localized country-name fallback (via `pkg/world` / `pkg/i18n`), keep `SetMockFetcher` for tests, and explicitly specify timeout + backoff rules in `ADR-002`.

### `GF-007` [High] Missing Navigation Links, Unanchored Symbols & Dormant Paywall Release Gate
- **Raised By**: `egm-comprehension`, `egm-zoom-out`, `egm-design`
- **Evidence**: `docs/architecture/system-architecture.md:29-34,57`, `docs/architecture/module-boundaries.md:21-26`, `docs/adr/ADR-001`, `docs/adr/ADR-004`, `pkg/license/license.go:117-125,205-235`
- **Root Cause & Impact**:
  1. Architecture docs cite `ADR-001..004`, `OQ-*`, `RISK-*`, and internal symbols without markdown links or file paths; `ADR-001` omits `wakeMu` coalescing semantics (last-write-wins vs. FIFO) and the thread boundary of the 45ms verify timer.
  2. `pkg/license` compiles `ActivateFullTest()`/`ResetToTrial()` unconditionally into release builds and only enforces the >1h clock-rollback check on `PlanTrial` (bypassing `PlanMonthly`/`PlanYearly`). Shipping fake/test purchase buttons risks Microsoft Store Policy 10.8 rejection.
- **Recommended Action**: Add hyperlinks, file anchors, and `OnWake` coalescing/timer-thread specs to Phase 3 docs; extend clock-rollback checks to paid plans and add an explicit Store release gate (build tag or free v1.0 unlock until real WinRT IAP is ready) to `ADR-004`.

---

## Medium Findings

### `GF-008` [Medium] System Tray Status-Bar Toggles Missing `state.Invalidate()`
- **Raised By**: `egm-design`
- **Evidence**: `cmd/worldclock/main.go:93-117`
- **Impact**: Toggling header/footer/all bars from the tray updates settings without triggering a repaint; when `ShowSeconds` is off, the UI can lag up to 60s before reflecting the change.
- **Recommended Action**: Call `state.Invalidate()` at the end of all three tray toggle handlers.

### `GF-009` [Medium] Fragile Hardcoded-Title HWND Discovery & 6-Field Wake State Machine
- **Raised By**: `egm-design`, `egm-zoom-out`
- **Evidence**: `pkg/ui/window_windows.go:34-38, 92-136`, `pkg/ui/app.go:28`, `pkg/ui/state.go:79-88`
- **Impact**: Hardcoding the window title in `window_windows.go` risks silent `FindWindowW` breakage if the title ever changes; encoding deferred wake actions across 6 separate fields in `AppState` increases boilerplate when adding future native calls.
- **Recommended Action**: Share a single `AppWindowTitle` constant between `app.go` and `window_windows.go`; consider simplifying `AppState` pending fields into a compact wake queue when adding new native operations.

### `GF-010` [Medium] Layering Matrix Contradictions & Transitive `viva/ui` Edge in `pkg/storage`
- **Raised By**: `egm-comprehension`, `egm-zoom-out`, `egm-codebase-details`
- **Evidence**: `docs/architecture/module-boundaries.md:10-16`, `pkg/storage/settings.go:14` → `pkg/wallpaper/wallpaper.go:20`
- **Impact**: L0 forbids direct Win32 syscalls despite `cmd/worldclock` owning `singleinstance`/tray; L3 omits `pkg/audio` (`winmm.dll`) & `pkg/clock` (`kernel32.dll`) OS syscalls; `pkg/storage` transitively pulls `viva/ui` via `pkg/wallpaper`; `ADR-003` does not explicitly clarify whether `Settings.ClockStyle` is removed or kept deprecated.
- **Recommended Action**: Reconcile L0/L2/L3 boundary tables in `module-boundaries.md` and clarify `Settings.ClockStyle` removal (relying on Go `json.Unmarshal` ignoring unknown legacy fields).

### `GF-011` [Medium] Windows Installer Bloat & Inno Setup 6.7.3 Commercial License Risk
- **Raised By**: `egm-zoom-out`
- **Evidence**: `docs/adr/ADR-004`, `docs/research/technical-risks.md` (`RISK-005`)
- **Impact**: Maintaining 3 Windows installers (portable EXE/ZIP, WiX MSI, Inno Setup `_Setup.exe` with `Non-commercial use only` warning) plus planned MSIX and unverified `build_macos.yml` adds maintenance and licensing overhead.
- **Recommended Action**: Verify Inno Setup commercial terms or standardize commercial releases on WiX MSI / Microsoft Store MSIX + portable EXE/ZIP.

### `GF-012` [Medium] Missing Glossary for Project/Governance Terminology
- **Raised By**: `egm-comprehension`
- **Evidence**: `docs/SITEMAP.md`, `docs/architecture/system-architecture.md`, `docs/adr/ADR-004`
- **Impact**: Terms such as `full-test` license mode, `vivahead`, `StartupApproved`, `Themida`, and EGM Phase terminology lack inline definitions for new contributors.
- **Recommended Action**: Add a concise Glossary section to `docs/SITEMAP.md` or `docs/architecture/system-architecture.md`.

---

## Low Findings

### `GF-013` [Low] Over-Aggressive `40ms` (25 FPS) Redraw Cadence for Second-Resolution Timers & Uncancellable 45ms Verify Timer
- **Raised By**: `egm-zoom-out`, `egm-codebase-details`
- **Evidence**: `pkg/ui/app.go:108-120`, `pkg/ui/state.go:441-451`
- **Impact**: Running `40ms` repaints for countdown/Pomodoro timers that only render `HH:MM:SS` wastes GPU work; the 45ms edge-bar verify `time.AfterFunc` is not cancelled on `ExitEdgeBar`/`OnClosed`.
- **Recommended Action**: Restrict `40ms` cadence strictly to an active centisecond stopwatch (use `1s` boundary for countdown/Pomodoro); track and cancel the 45ms verify timer on `ExitEdgeBar`/`OnClosed`.

### `GF-014` [Low] Silent Error Swallowing on Persistence & Autostart + Post-Cleanup Binary Size Sync + `ADR-001` Scope Wording
- **Raised By**: `egm-design`, `egm-comprehension`, `egm-codebase-details`
- **Evidence**: `pkg/ui/state.go:254,271,495-497`, `pkg/storage/settings.go:118`, `docs/adr/ADR-004:13`, `docs/adr/ADR-001:11` vs `cmd/worldclock/main.go:63,70,77,84`
- **Impact**: Users get no feedback if `%APPDATA%` or `HKCU\...\Run` write fails; binary size figures across `DEVELOPER_GUIDE_{ZH,EN,JA}.md` should be re-measured after Phase 8 cleanups; `ADR-001` slightly overstates *"All `Window.Show()` mutations"* (direct `win.Show()` in `OnReopen` and tray callbacks is safe because it runs on the UI thread outside `Paint`).
- **Recommended Action**: Surface/log persistence and autostart errors; re-measure and sync binary size across all three language guides after Phase 8; clarify `ADR-001` wording to *"mutations triggered from `Paint`, `flex.View.Draw`, or background goroutines"*.
