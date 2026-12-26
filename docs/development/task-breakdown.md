# Task Breakdown — 小瑞综合时钟桌面 (EGM Phase 6)

> **Governance Mode**: EGM Mode B — Phase 6 Detailed Task Breakdown  
> **Date**: 2026-12-26  
> **Constraint**: Every task is strictly scoped to **1–3 related modules**, carries explicit dependencies, acceptance criteria, and automated failure-path test requirements.

---

## Milestone `M0`: Critical Reliability, Network Security & Wake Scheduling

### `TASK-001`: Atomic `settings.json` / `.bak` Writes & Recovery Preservation (`GF-001`)
- **Modules (1)**: `pkg/storage`
- **Dependencies**: None
- **Scope**:
  - Replace direct `os.WriteFile` in `saveLocked()` (`pkg/storage/settings.go`) with temp-file + `Sync()` + `Close()` + `os.Rename` atomic write helper for both `settings.json` and `settings.json.bak`.
  - Never discard `.bak` write errors silently; keep `lastSaved` unchanged if primary write fails.
  - Fix `Load()` recovery so recovering from `.bak` preserves `bakData` and **never overwrites valid `.bak` with the corrupted primary file**.
- **Acceptance & Tests**:
  - Unit test proving corrupt `settings.json` recovers from `.bak` while `.bak` remains intact and valid on disk.
  - Unit test proving failed primary write leaves `lastSaved` unchanged.

### `TASK-002`: Migrate `pkg/iploc` to HTTPS + `LimitReader` + Failure Backoff + Localization Fallback (`GF-002`, `GF-006`, `ADR-002`)
- **Modules (1)**: `pkg/iploc`
- **Dependencies**: None
- **Scope**:
  - Replace plaintext `http://ip-api.com/json/` with a single HTTPS geolocation endpoint (`https://ipwho.is/` or `https://api.ip.sb/geoip`), adding HTTPS-only `CheckRedirect` and `io.LimitReader(resp.Body, 64*1024)`.
  - Add per-service exponential failure backoff (`5m → 15m → 60m`) so offline hosts do not trigger per-frame retry storms.
  - Add ISO `CountryCode` → localized country-name fallback (`zh`/`ja`/`en`) so localized badges never regress to English.
- **Acceptance & Tests**:
  - Unit tests covering HTTP downgrade redirect rejection, oversized (`>64 KiB`) body rejection, offline failure backoff suppression (second call within backoff window makes zero HTTP requests), and `zh`/`ja`/`en` localization fallback.

### `TASK-003`: Add Failure Backoff & HTTPS `CheckRedirect` to `pkg/weather` (`GF-002`, `GF-005`, `ADR-002`)
- **Modules (1)**: `pkg/weather`
- **Dependencies**: None
- **Scope**:
  - Add per-key `lastAttempt` + exponential failure backoff (`5m → 15m → 60m`) in `pkg/weather/weather.go` to prevent offline retry storms.
  - Configure `CheckRedirect` on `Service.httpClient` to block HTTPS→HTTP downgrades and cap redirects.
- **Acceptance & Tests**:
  - Unit test verifying failed weather fetch enters cooldown and does not re-trigger on immediate subsequent `EnsureFresh` / `EnsureFreshCoords` calls.
  - Unit test verifying HTTPS→HTTP redirect is blocked.

### `TASK-004`: Harden `pkg/rss` HTTP Client, Sub-Timeouts & Fix Malformed JSON Tag (`GF-005`, `ADR-002`)
- **Modules (1)**: `pkg/rss`
- **Dependencies**: None
- **Scope**:
  - Replace global `http.DefaultClient` in `pkg/rss/rss.go` with a dedicated `*http.Client` (timeout + HTTPS-only `CheckRedirect`).
  - Give primary and fallback fetches independent `3.5s` sub-contexts so a hanging primary cannot starve the fallback.
  - Fix `json:" normalizedtitle"` → `json:"normalizedtitle"` at `pkg/rss/rss.go:257`.
- **Acceptance & Tests**:
  - Unit test simulating primary timeout proving fallback still receives its own budget and succeeds.
  - Unit test verifying `normalizedtitle` unmarshals cleanly.

### `TASK-005`: Deduplicate `SchedulePreciseWake`, Cover Timer/Sleep Tray Wake & Fix Tray `Invalidate()` (`GF-003`, `GF-008`)
- **Modules (2)**: `pkg/ui` (`state.go`, `app.go`), `cmd/worldclock` (`main.go`)
- **Dependencies**: None
- **Scope**:
  - Track `bgTimerTarget time.Time` under `bgTimerMu` in `AppState`; skip reallocating `time.AfterFunc` when target timestamp is unchanged.
  - Add `CancelPreciseWake()` called when no upcoming deadline exists and in `cfg.OnClosed`.
  - Compute the earliest upcoming deadline across alarms (`Scheduler`), running countdown timers (`TimerMgr`), active Pomodoro (`Tracker`), and sleep session (`Sleep`).
  - Add `state.Invalidate()` to `tray.toggle_header`, `tray.toggle_footer`, and `tray.toggle_all_bars` in `cmd/worldclock/main.go`.
- **Acceptance & Tests**:
  - Unit test verifying repeated `SchedulePreciseWake` with identical target does not reallocate timer and `CancelPreciseWake` clears it.
  - Unit test verifying active countdown/sleep deadline is selected when no alarm is sooner.
  - Benchmark `BenchmarkPaintMainClock` shows equal or lower allocs/op.

---

## Milestone `M1`: Production Hygiene, Dead-Code Removal & License Hardening

### `TASK-006`: Remove Production `"testing"` Imports from `pkg/rss` & `pkg/audio` (`GF-004`, `ADR-003`)
- **Modules (3)**: `pkg/rss`, `pkg/audio`, `pkg/ui` (`app_test.go`)
- **Dependencies**: `TASK-004`
- **Scope**:
  - Remove `import "testing"` from `pkg/rss/rss.go` and `pkg/audio/player_windows.go`.
  - Inject clean offline/mute hooks (`SetFetcher` / `SetMuted` or audio backend interface) configured in `*_test.go` and `pkg/ui/app_test.go`'s `setupTestApp(t)`.
- **Acceptance & Tests**:
  - `git grep '"testing"' cmd/ pkg/ -- ':!*_test.go'` returns zero matches.
  - `go test -race ./... -count=1` makes zero live network calls and zero real speaker audio output.

### `TASK-007`: Remove Unwired `pkg/action` & Analog Clock Dead Code (`OQ-002`, `OQ-003`, `ADR-003`)
- **Modules (3)**: `pkg/action` (delete), `pkg/clock`, `pkg/i18n`, `pkg/storage` *(split cleanly: delete `pkg/action` + clean `clock`/`i18n`/`storage`)*
- **Dependencies**: None
- **Scope**:
  - Delete unwired `pkg/action` directory.
  - Remove `StyleAnalog`, `ComputeAnalogGeometry`, `clock.style_analog` i18n keys, and `Settings.ClockStyle` field (while verifying legacy JSON containing `"clockStyle": "analog"` still loads cleanly).
- **Acceptance & Tests**:
  - Backward-compatibility test in `pkg/storage/storage_test.go` confirming legacy JSON with `"clockStyle"` loads without error.
  - `go vet ./...` and `go test -race ./... -count=1` pass.

### `TASK-008`: Extend License Clock-Rollback Check & Add Store Build Gate (`GF-007`, `ADR-004`)
- **Modules (2)**: `pkg/license`, `pkg/ui` (`view_pro.go`)
- **Dependencies**: None
- **Scope**:
  - Enforce >1h clock-rollback protection on `PlanMonthly` and `PlanYearly` in addition to `PlanTrial`.
  - Guard dev-only `ActivateFullTest` / `ResetToTrial` UI buttons behind a clear build-tag helper (`allowDevLicenseControls`, enabled by default in dev, disabled under `-tags store`) so Store builds never expose fake unlock buttons.
- **Acceptance & Tests**:
  - Unit tests in `pkg/license/license_test.go` covering clock rollback on `PlanMonthly` and `PlanYearly`.
  - `go build -tags store ./cmd/worldclock` compiles cleanly.

### `TASK-009`: Optimize `40ms` Redraw Cadence, Cancel 45ms Verify Timer & Share `AppWindowTitle` (`GF-009`, `GF-013`, `ADR-001`)
- **Modules (1)**: `pkg/ui` (`app.go`, `state.go`, `window_windows.go`)
- **Dependencies**: `TASK-005`
- **Scope**:
  - Restrict `40ms` (25 FPS) `fastTick` strictly to an actively running centisecond stopwatch; use `1s` boundary for countdown timers and Pomodoro.
  - Track the 45ms edge-bar verification `time.Timer` in `AppState` and stop it on `ExitEdgeBar()` and `cfg.OnClosed`.
  - Share a single `AppWindowTitle` constant between `pkg/ui/app.go` and `pkg/ui/window_windows.go`.
- **Acceptance & Tests**:
  - Existing & new `pkg/ui` tests pass under `go test -race ./pkg/ui -count=1`.

---

## Milestone `M2`: Compliance, Error Visibility & Documentation Convergence

### `TASK-010`: Log & Surface Persistence / Autostart Errors (`GF-014`)
- **Modules (2)**: `pkg/storage`, `pkg/ui` (`state.go`)
- **Dependencies**: `TASK-001`
- **Scope**:
  - Record last non-fatal persistence/autostart error on `AppState` (and `log.Printf` on failure) instead of silent `_ =` discarding.
- **Acceptance & Tests**:
  - Unit test verifying `Store.Save` error propagation when target path is unwritable.

### `TASK-011`: Align Privacy Policy, Store Listing, Developer Guides & Archive Legacy Root Docs (`OQ-005`, `OQ-008`, `GF-014`, `ADR-004`)
- **Modules (Docs Only)**: `docs/PRIVACY_POLICY.md`, `docs/MICROSOFT_STORE_LISTING.md`, `docs/DEVELOPER_GUIDE_{ZH,EN,JA}.md`, `docs/archive/`
- **Dependencies**: `TASK-006`, `TASK-007`
- **Scope**:
  - Update `docs/PRIVACY_POLICY.md` to transparently disclose optional read-only HTTPS API calls (IP geolocation, Open-Meteo weather, Baidu/Wikipedia history) with zero developer telemetry.
  - Clean up `docs/MICROSOFT_STORE_LISTING.md` (remove outdated analog clock claims and duplicate Section 6).
  - Re-measure actual Windows binary size after `M0`+`M1` cleanups and update `DEVELOPER_GUIDE_{ZH,EN,JA}.md` consistently.
  - Move the two historical root design docs into `docs/archive/` with an archival header banner.
- **Acceptance & Tests**:
  - `build_windows.ps1` succeeds; documented binary size matches real measured size.

---

## Isolated Optional Tasks (`TASK-OPT-*` — NOT Approved for Current Phase 8)

| Task ID | Description | Governing OQ / Risk | Why Isolated |
| :--- | :--- | :---: | :--- |
| `TASK-OPT-001` | Integrate real Microsoft Store WinRT `Windows.Services.Store` IAP & Partner Center Store IDs | `OQ-001` | Deferred until Partner Center Add-on IDs are provisioned |
| `TASK-OPT-002` | Implement native macOS audio (`CoreAudio`/`AVFoundation`), window adapters, `assets/icon.icns`, and verify `build_macos.yml` on `macos-14` | `OQ-004`, `RISK-010` | Deferred to v1.1 (Windows-first v1.0 scope) |
| `TASK-OPT-003` | Create Microsoft Store MSIX packaging pipeline & commercial EV/Store signing; resolve Inno Setup 6.7.3 commercial licensing | `OQ-006`, `GF-011`, `RISK-005` | Evaluated at Phase 11 Release Readiness gate |
