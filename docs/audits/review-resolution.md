# Goldfish Architecture Review Resolution (EGM Phase 5)

> **Governance Mode**: EGM Mode B — Phase 5 Resolution & Baseline Convergence  
> **Resolution Date**: 2026-12-26  
> **Source Review**: [`docs/audits/goldfish-architecture-review.md`](./goldfish-architecture-review.md)  
> **Status Discipline (Hard Red Line)**:
> - `Resolved`: **ONLY** pure documentation issues already edited & verified in Phase 5.
> - `Accepted`: Approved for implementation in Phase 8 (code changes **not yet applied**).
> - `Deferred`: Explicitly deferred to a later release/milestone with justification.

---

## Resolution Table (`GF-001` ~ `GF-014`)

| Finding ID | Severity | Resolution Status | Target Milestone | Convergence Action & Verification Notes |
| :---: | :---: | :---: | :---: | :--- |
| `GF-001` | **Critical** | `Resolved` | **M0 (Done)** | Verified in `M0` (`TASK-001`): `pkg/storage/settings.go` uses atomic `writeFileAtomic` (`os.CreateTemp`+`Sync()`+`Close()`+`os.Rename`) for `settings.json` & `.bak`, does not advance `lastSaved` on write error, and preserves valid `.bak` during `Load()` recovery (`TestStorageBackupNotOverwrittenOnRecovery`, `TestStorageFailedSaveDoesNotAdvanceLastSaved` passed with `-race`). |
| `GF-002` | **High** | `Resolved` | **M0 (Done)** | Verified in `M0` (`TASK-002`, `TASK-003`): per-key exponential backoff (`5m → 15m → 60m`) implemented in `pkg/iploc` and `pkg/weather` (`TestIPLocFailureBackoff`, `TestWeatherFailureBackoff` passed with `-race`). |
| `GF-003` | **High** | `Resolved` | **M0 (Done)** | Verified in `M0` (`TASK-005`): `SchedulePreciseWake` deduplicates by `bgTimerTarget`, `NextWakeDeadline` covers alarms + active countdown/Pomodoro/sleep, and `CancelPreciseWake()` runs on no-deadline/lockout/`OnClosed` (`TestSchedulePreciseWakeDedupAndCancel`, `TestNextWakeDeadlineIncludesCountdownAndPomodoro` passed with `-race`). |
| `GF-004` | **High** | `Resolved` | **M1 (Done)** | Verified in `M1` (`TASK-006`): removed production `"testing"` imports from `pkg/rss/rss.go` and `pkg/audio/player_windows.go`; added `FeedStore.SetOfflineMode` and `audio.Engine.SetMuted` wired in `*_test.go` (`PROD_TESTING_IMPORTS=0`, all 16 packages pass `-race`). |
| `GF-005` | **High** | `Resolved` | **M0 (Done)** | Verified in `M0` (`TASK-004`): dedicated `*http.Client` in `pkg/rss`, independent `3.5s` `providerTTL` sub-timeouts, HTTPS-only `CheckRedirect` across `iploc`/`weather`/`rss`, and fixed `json:"normalizedtitle"` tag (`TestFetchHistoryTodaySubTimeoutFallback`, `TestRSSHTTPSDowngradeBlocked` passed with `-race`). |
| `GF-006` | **High** | `Resolved` | **M0 (Done)** | Verified in `M0` (`TASK-002`): migrated `pkg/iploc` to `https://ipwho.is/` + `blockHTTPSDowngrade` + `io.LimitReader(64 KiB)` + `localizeCountryName` (`TestIPLocHTTPSDowngradeBlocked`, `TestIPLocOversizedResponseRejected`, `TestLocalizeCountryName` passed with `-race`). |
| `GF-007` | **High** | `Resolved` | **M1 (Done)** | Verified in `M1` (`TASK-008`): extended >1h clock-rollback check to `PlanMonthly`/`PlanYearly` (`TestLicenseClockRollbackOnPaidPlans` passed), and gated dev-only `ActivateFullTest`/`ResetToTrial` UI buttons behind `allowDevLicenseControls` (`!store` vs `store`; `go build -tags store ./cmd/worldclock` passed). |
| `GF-008` | **Medium** | `Resolved` | **M0 (Done)** | Verified in `M0` (`TASK-005`): added `state.Invalidate()` to `tray.toggle_header`, `tray.toggle_footer`, and `tray.toggle_all_bars` in `cmd/worldclock/main.go`. |
| `GF-009` | **Medium** | `Resolved` | **M1 (Done)** | Verified in `M1` (`TASK-009`): extracted shared `AppWindowTitle` constant used by both `pkg/ui/app.go` and `pkg/ui/window_windows.go`. |
| `GF-010` | **Medium** | `Resolved` | **Phase 5 (Done)** | Pure doc fix verified: reconciled L0/L2/L3 rules in [`docs/architecture/module-boundaries.md`](../architecture/module-boundaries.md) and clarified `Settings.ClockStyle` removal in [`ADR-003`](../adr/ADR-003-dead-code-and-production-hygiene.md). |
| `GF-011` | **Medium** | `Deferred` | **Phase 11 (Release)** | Documented in [`ADR-004`](../adr/ADR-004-windows-first-distribution-and-compliance.md). Inno Setup 6.7.3 commercial license check / standardization on WiX MSI + Store MSIX will be enforced at Phase 11 Release Readiness gate. |
| `GF-012` | **Medium** | `Resolved` | **Phase 5 (Done)** | Pure doc fix verified: added Glossary section to [`docs/architecture/system-architecture.md`](../architecture/system-architecture.md) defining `EGM Mode B`, `Goldfish Review`, `vivahead`, `full-test`, `StartupApproved`, and `Themida`. |
| `GF-013` | **Low** | `Resolved` | **M1 (Done)** | Verified in `M1` (`TASK-009`): restricted `40ms` redraw strictly to active stopwatch (1s boundary for countdown/Pomodoro), tracked 45ms `edgeVerifyTimer` under `wakeMu`, and cancelled it in `ExitEdgeBar`/`OnClosed` (`TestCancelEdgeVerifyTimerOnExitEdgeBar` passed with `-race`). |
| `GF-014` | **Low** | `Resolved` | **M2 (Done)** | Verified in `M2` (`TASK-010`, `TASK-011`): added `AppState.LastError` + `recordError`/`log.Printf` for persistence & autostart failures (`TestPersistAndAutostartErrorsRecorded` passed with `-race`), measured Windows binary via `build_windows.ps1` (`13.04 MiB`), and synced `DEVELOPER_GUIDE_{ZH,EN,JA}.md`. |

---

## Summary Counts
- **`Resolved` (Verified in Phase 5 & Phase 8 M0/M1/M2)**: `13` (`GF-001`–`GF-010`, `GF-012`–`GF-014`)
- **`Accepted`**: `0`
- **`Deferred` (Release Gate)**: `1` (`GF-011`)
- **`Rejected`**: `0`
