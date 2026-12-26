# Test Plan — 小瑞综合时钟桌面 (EGM Phase 9 QA)

> **Governance Mode**: EGM Mode B — Phase 9 Quality Assurance  
> **Target Commit**: `03349c0` (`main`, post-Phase 8 `M0`+`M1`+`M2`)  
> **Primary Platform**: Windows 10/11 x64 (`go1.26.0 windows/amd64`, Direct3D 11 + DirectWrite via Viva `v0.2.4`)  
> **Date**: 2026-12-26

---

## 1. Test Objectives & Scope

Verify that all Phase 8 deliverables (`M0` reliability/network/wake, `M1` hygiene/dead-code/license/cadence, `M2` error visibility/compliance) meet functional, concurrency, security, and performance requirements without regressing core desktop workflows.

### In Scope
1. **Unit & Failure-Path Tests (`pkg/*`)**:
   - Atomic `settings.json` / `.bak` persistence, recovery preservation, and legacy `"clockStyle"` compatibility (`pkg/storage`).
   - HTTPS-only `CheckRedirect` enforcement, 64 KiB/1 MiB/2 MiB response caps, exponential offline backoff (`5m → 15m → 60m`), and independent provider sub-timeouts (`pkg/iploc`, `pkg/weather`, `pkg/rss`).
   - Paid-plan (`PlanMonthly`/`PlanYearly`) and trial >1h clock-rollback protection (`pkg/license`).
   - Pure-Go PCM audio synthesis, volume scaling, and muted state-machine verification (`pkg/audio`).
   - Time formatting, lunar/holiday calculations, 193-country catalog search, alarms, timers, stopwatch, Pomodoro, sleep fade-out, wallpaper carousel (`pkg/clock`, `pkg/world`, `pkg/alarm`, `pkg/timer`, `pkg/tracker`, `pkg/sleep`, `pkg/wallpaper`).
2. **Headless End-to-End UI Tests (`pkg/ui/app_test.go`)**:
   - `app.Driver` real `Paint`, hit testing, focus, scroll, file drop, tri-lingual switching, Popout/EdgeBar deferred `OnWake` transitions, `SchedulePreciseWake` deduplication & cancel, `NextWakeDeadline`, `CancelEdgeVerifyTimer`, and `LastError` recording.
3. **Static & Build Gates**:
   - Zero production `"testing"` imports (`ADR-003`).
   - `gofmt`, `go vet ./...`, `-race` data-race detection across all 16 packages.
   - Store build tag compilation (`go build -tags store ./cmd/worldclock`).
   - Windows signed release build (`build_windows.ps1`).
4. **Performance Benchmarks**:
   - `BenchmarkPaintMainClock`, `BenchmarkAdvanceIfDueIdle`, `BenchmarkImageToBitmapFastPath`.

### Out of Scope / Deferred
- macOS / Linux native execution (`ADR-004`, deferred to v1.1).
- Live Microsoft Partner Center WinRT IAP transactions (`TASK-OPT-001`).
- Automated GUI window automation against real D3D11/Win32 desktop (verified via manual desktop smoke checklist).

---

## 2. Test Environment & Safety Rules

- **Isolation**: Every persistence test MUST use `t.TempDir()` — never touch `%APPDATA%\XiaoruIntegratedClockDesktop\settings.json`.
- **Offline & Silent Execution**: All `go test` runs inject `FeedStore.SetOfflineMode(true)` and `audio.Engine.SetMuted(true)` (zero live outbound network calls, zero hardware speaker sound).
- **No Fabricated Metrics**: Every test command is reported strictly as `Passed`, `Failed`, `Blocked`, or `Not Run` with real command output.

---

## 3. Verification Matrix

| Gate | Command / Method | Pass Criteria |
| :--- | :--- | :--- |
| Static Analysis | `go vet ./...` | Exit 0, zero warnings |
| Production Hygiene | `Select-String` for `"testing"` excluding `*_test.go` | Zero matches (`PROD_TESTING_IMPORTS=0`) |
| Race & Coverage Suite | `go test -race -cover ./... -count=1` | 16/16 packages pass, zero data races |
| Store Build Gate | `go build -tags store ./cmd/worldclock` | Exit 0, dev unlock buttons stripped |
| Benchmarks | `go test -run '^$' -bench . -benchmem ./pkg/ui ./pkg/wallpaper` | Zero alloc on `AdvanceIfDueIdle`; low allocs on `PaintMainClock` |
| Signed Windows Build | `build_windows.ps1` | Exit 0, `.syso` embedded, Authenticode signed |
| Vulnerability Scan | `govulncheck ./...` | Run if installed; report `Blocked / Not Installed` if unavailable |
| Real-Desktop Smoke | Manual run of `dist\小瑞综合时钟桌面.exe` | IP country badge, tray bar toggle, EdgeBar shrink/restore, timer wake, settings persistence |
