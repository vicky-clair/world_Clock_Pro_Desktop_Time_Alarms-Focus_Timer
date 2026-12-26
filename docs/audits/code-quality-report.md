# Independent Code Quality Review Report (EGM Phase 10)

> **Governance Mode**: EGM Mode B — Phase 10 Independent Code Quality Review (Read-Only, Zero Code Edits)  
> **Reviewed Commit**: `03349c0` (`main`, post-Phase 8 `M0`+`M1`+`M2` & Phase 9 QA)  
> **Reviewers (Fresh-Context, Read-Only)**:
> 1. `egm-codebase-details` — Phase 10 Codebase Auditor
> 2. `egm-design` — Phase 10 Security & Reliability Critic
> 3. `egm-zoom-out` — Phase 10 Simplicity & Code Hygiene Reviewer  
> **Audit Date**: 2026-12-26

---

## 1. Executive Verdict

- **Overall Readiness**: **Strong for local Windows v1.0 distribution**, with **1 High runtime bug (`CQ-002`)** recommended for a quick hotfix before final release, and **1 Critical Store-submission blocker (`CQ-001`)** already scoped under deferred `TASK-OPT-001` (must be completed before Microsoft Store upload, not blocking local desktop builds).
- **Verified Clean Controls**:
  - Atomic `settings.json` / `.bak` writes & recovery preservation (`pkg/storage/settings.go`).
  - Zero production `"testing"` imports (`PROD_TESTING_IMPORTS=0`) & strict `L0 → L1 → L2 → L3` layering.
  - HTTPS-only `CheckRedirect`, `LimitReader` caps, dedicated `*http.Client`, and `pkg/iploc` + `pkg/weather` exponential backoff (`ADR-002`).
  - Win32 EdgeBar & Topmost deferred `OnWake` execution (`ADR-001`) and `40ms` stopwatch-only redraw cadence.
  - Pure-Go audio double-buffer pinning and muted test hook (`pkg/audio`).

---

## 2. Deduplicated Findings (`CQ-001` ~ `CQ-008`)

| ID | Severity | Raised By | Location | Finding & Concrete Remediation | Release Impact |
| :---: | :---: | :--- | :--- | :--- | :--- |
| **`CQ-001`** | **Critical** *(Store Only)* | `egm-design`, `egm-codebase-details`, `egm-zoom-out` | `pkg/ui/view_pro.go:75-120,204-285`, `pkg/license/license.go:29-35,132-139,230-236` | `-tags store` hides `IDBtnProSimFullTest`/`IDBtnProSimTrial`, but `IDBtnProSubMonthly`/`IDBtnProSubYearly` still activate locally for free, `IDBtnProManage` calls no-op `RestorePurchases` instead of opening `MicrosoftServicesURL`, and `IsFeatureUnlocked` still honors `PlanFullTest` / `SubscriptionEndUnix == 0`. **Remediation**: Wire real `Windows.Services.Store` IAP + Partner Center Store IDs + browser launch of `MicrosoftServicesURL`, and reject `PlanFullTest` / zero `SubscriptionEndUnix` under `-tags store`. | **Blocks Microsoft Store submission** (tracked under `TASK-OPT-001`); does not block local desktop testing. |
| **`CQ-002`** | **High** | `egm-codebase-details` | `pkg/ui/state.go` | **Resolved (Phase 10.5 Hotfix Verified)**: Replaced `.Round(time.Second)` with `ceilToSecond()` in `NextWakeDeadline` so deadlines never round into the past (`TestCeilToSecondNeverRoundsIntoPast` passed with `-race`). | Resolved. |
| **`CQ-003`** | **Medium** | `egm-design` | `pkg/ui/view_pro.go`, `pkg/ui/state.go` | **Resolved (Phase 10.5 Hotfix Verified)**: Replaced synchronous `Window.Close()` in `DrawTrialExpiredLockout` with `state.RequestCloseWindow()` executed in `ProcessPendingWake()` (`ADR-001`). | Resolved. |
| **`CQ-004`** | **Medium** | `egm-design` | `cmd/worldclock/main.go` | **Resolved (Phase 10.5 Hotfix Verified)**: Moved `ui.NewAppConfig(state)` before `singleinstance.SingleInstance(...)` so `state.Invalidator` is initialized before IPC callback registration; added `state.Invalidate()` to `tray.settings`. | Resolved. |
| **`CQ-005`** | **Medium** | `egm-codebase-details`, `egm-design` | `pkg/ui/state.go` | **Resolved (Phase 10.5 Hotfix Verified)**: Guarded `edgeVerifyTimer` and `bgTimer` callback cleanup by timer pointer / target equality under mutex. | Resolved. |
| **`CQ-006`** | **Medium** | `egm-design`, `egm-codebase-details` | `pkg/rss/rss.go:154-198` | `EnsureFetchedAsync` sets `fetchedKey = key` on failure, suppressing retries for the entire day rather than using `5m → 15m → 60m` exponential backoff (`ADR-002`). **Remediation**: Add `failCount`/`nextRetryAt` backoff on error (or document per-day policy explicitly in `ADR-002`). | Optional / v1.0.1. |
| **`CQ-007`** | **Medium** | `egm-zoom-out` | `pkg/README.md`, `docs/SITEMAP.md` | **Resolved (Phase 12 Verified)**: Updated both docs to 16 module packages (15 `pkg/*` + `cmd/worldclock`), removed `pkg/action`/`AnalogGeometry`/`"testing"` drift, and linked `docs/archive/`. | Resolved. |
| **`CQ-008`** | **Low** | `egm-codebase-details`, `egm-design`, `egm-zoom-out` | `pkg/weather/weather_test.go:53-62`, `pkg/weather/weather.go:171-258`, `pkg/clock/clock.go:9-14`, `pkg/rss/rss.go:98`, `pkg/iploc/iploc.go:119-147`, `cmd/worldclock/main.go:76-82`, `pkg/storage/settings.go:232` | Minor hygiene items: (1) `TestWeatherService` fires a live request on `EnsureFresh("beijing", nil)`; (2) `TriggerFetchAsync` duplicates `TriggerFetchCoordsAsync`; (3) residual `ClockStyle` single-variant type & `example.com/tech/gpu-frameworks` placeholder link; (4) `zhMap`/`jaMap` allocated per call in `localizeCountryName`; (5) `tray.settings` missing `state.Invalidate()`; (6) `writeFileAtomic` `os.Rename` could add short AV-lock retry on Windows. | Optional / Next-Version Polish. |

---

## 3. YAGNI Guardrails (Explicitly NOT Recommended to Abstract)

- Do **NOT** extract `blockHTTPSDowngrade` or `backoffDuration` into a new shared `pkg/netutil` package (9 lines each, zero cross-package coupling).
- Do **NOT** wrap `AppState` or Win32 registry helpers in reflection/DI abstractions (`AGENTS.md` §7).

---

## 4. Summary Counts (Post-Phase 10.5 Hotfix)

- **Resolved in Phase 10.5 Hotfix (Verified `-race`)**: `4` (`CQ-002`, `CQ-003`, `CQ-004`, `CQ-005`) + `TestWeatherService` hermetic mock (`CQ-008` part 1)
- **Deferred — Store Submission Blocker (`TASK-OPT-001`)**: `1` (`CQ-001`)
- **Scheduled for Phase 12 (Doc Drift)**: `1` (`CQ-007`)
- **Low / Next-Version Polish**: `2` (`CQ-006`, remaining `CQ-008` nits)
