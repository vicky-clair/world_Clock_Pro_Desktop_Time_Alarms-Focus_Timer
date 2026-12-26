# Feature List — 小瑞综合时钟桌面 (EGM Phase 1)

> **Governance Mode**: EGM Mode B — Phase 1 Feature Inventory  
> **Snapshot Date**: 2026-12-26  
> **Legend**:
> - `Confirmed (Implemented)`: Present in codebase, wired to UI, covered by tests.
> - `Confirmed (Windows-Only)`: Implemented on Windows; `!windows` uses no-op stub.
> - `Proposed`: Pending user decision (see [`open-questions.md`](./open-questions.md)).

---

## 1. Confirmed Feature Matrix

| Req ID | Module | Feature | Implementation Status | Platform Coverage |
| :--- | :--- | :--- | :--- | :--- |
| `REQ-FUNC-001` | Main Clock | Oversized digital clock (12H/24H, seconds toggle, baseline AM/PM) | `Confirmed (Implemented)` | Cross-platform UI |
| `REQ-FUNC-002` | Main Clock / IP | Public IP country + full unmasked IP & OS region capsule below time | `Confirmed (Implemented)` | Cross-platform (OS region native on Win) |
| `REQ-FUNC-003` | Calendar | 1900–2050 Gregorian/Lunar calendar, GanZhi/Zodiac, 24 solar terms, 5-country & internet holidays | `Confirmed (Implemented)` | Cross-platform |
| `REQ-FUNC-004` | Weather | IP-coordinate Open-Meteo live weather (6h refresh), offline city fallback, `°C`/`°F` | `Confirmed (Implemented)` | Cross-platform |
| `REQ-FUNC-005` | World Clock | 193 UN countries + major cities, trilingual search, continent filter, duplicate modal, favorites, reorder, local holidays | `Confirmed (Implemented)` | Cross-platform |
| `REQ-FUNC-006` | Alarms | Procedural WAV chimes + preview, presets, steppers, recurrence, snooze (+5m), background `SchedulePreciseWake` | `Confirmed (Windows-Only)` | Audio playback Windows-only (`winmm.dll`) |
| `REQ-FUNC-007` | Timers & Stopwatch | Custom timer CRUD (6 presets, `HH:MM:SS` steppers, zero-resurrection persistence) + centisecond lap stopwatch | `Confirmed (Implemented)` | Cross-platform (ring audio Win-only) |
| `REQ-FUNC-008` | Focus Tracker | Pomodoro Work/Short/Big break cycles, configurable duration, DND toggle, daily stats | `Confirmed (Implemented)` | Cross-platform |
| `REQ-FUNC-009` | Sleep Mode | Night clock, 15/30/60m + stepped timer, procedural rain/stream/ocean/white noise, 5-min fade-out | `Confirmed (Windows-Only)` | Audio playback Windows-only |
| `REQ-FUNC-010` | History Feed | "On This Day in History" (Baidu Baike + Wikipedia APIs) + category filter + offline archive | `Confirmed (Implemented)` | Cross-platform |
| `REQ-FUNC-011` | Wallpaper | Local image/folder/drag-drop carousel, path indexing, 1080p downsampling, Fisher-Yates shuffle, frosted-glass opacity | `Confirmed (Implemented)` | Cross-platform |
| `REQ-FUNC-012` | Popout Clock | Compact floating clock, persistent top/center/bottom alignment, always-on-top pin | `Confirmed (Windows-Only)` | Native topmost Windows-only |
| `REQ-FUNC-013` | Immersive Mode | Header/footer independent hide toggles, one-click full immersion, icon-only `⚙`/`⤢`, tray toggles, alarm banner override | `Confirmed (Implemented)` | Cross-platform |
| `REQ-FUNC-014` | Edge Bar | Auto-shrink near screen edges + preview button, `OnWake` deferred resize, `WM_CANCELMODE` drag termination, 45ms verify, `IsAwayFromEdge` restore | `Confirmed (Windows-Only)` | Native Win32 resize Windows-only |
| `REQ-FUNC-015` | Typography | Curated + full OS font picker (symbol-filtered), cross-PC fallback, clock size/color, UI color/scale | `Confirmed (Implemented)` | Font enumeration via Viva/DirectWrite |
| `REQ-FUNC-016` | OS Integration | Single-instance IPC restore, close-to-tray vs exit, Windows `Run` + `StartupApproved` autostart | `Confirmed (Windows-Only)` | Autostart `app.SetAutostart` on `!windows` |
| `REQ-FUNC-017` | Localization | Instant `简体中文` / `English` / `日本語` switching | `Confirmed (Implemented)` | Cross-platform |
| `REQ-FUNC-018` | Trial & Pro | 7-day trial, anti-clock-rollback, hard lockout on expiration, monthly/yearly/full-test local plans | `Confirmed (Implemented)` | Local state machine only |
| `REQ-DIST-001` | Packaging | Windows portable EXE + ZIP, WiX v4 GUI `.msi`, Inno Setup 6 Chinese/EN/JA wizard `_Setup.exe` | `Confirmed (Windows-Only)` | Windows x64 verified |

---

## 2. Proposed / Candidate Features & Governance Items (Pending Approval)

| Req ID | Item | Category | Linked Open Question |
| :--- | :--- | :--- | :---: |
| `REQ-FUNC-019` | Real Microsoft Store `Windows.Services.Store` WinRT IAP integration | Commercialization | `OQ-001` |
| `REQ-FUNC-020` | Wire `pkg/action` (open URL on alarm) into UI, or remove unwired package | Scope / Dead Code | `OQ-002` |
| `REQ-FUNC-021` | Remove residual `StyleAnalog` / `ComputeAnalogGeometry` / `ClockStyle` code | Code Hygiene | `OQ-003` |
| `REQ-DIST-003` | Complete macOS support (`assets/icon.icns`, real macOS audio/window backend, CI verification, Apple signing) | Cross-Platform | `OQ-004` |
| `REQ-COMP-001` | Update `docs/PRIVACY_POLICY.md` (disclose optional IP/weather/history API calls) & clean up `docs/MICROSOFT_STORE_LISTING.md` | Store Compliance | `OQ-005` |
| `REQ-COMP-002` | Trusted CA / EV certificate or Microsoft Store MSIX packaging pipeline | Release Trust | `OQ-006` |
| `REQ-NFR-005` | Remove `"testing"` import from `pkg/rss/rss.go` | Code Hygiene | `OQ-007` |
| `REQ-NFR-006` | Add `govulncheck` + outbound HTTP timeout/size-cap audit | Security | `OQ-008` |
