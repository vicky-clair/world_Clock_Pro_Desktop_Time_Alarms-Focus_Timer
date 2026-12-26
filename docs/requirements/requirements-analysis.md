# Requirements Analysis — 小瑞综合时钟桌面 (EGM Phase 1)

> **Governance Mode**: EGM Mode B — Phase 1 Requirements Analysis  
> **Snapshot Date**: 2026-12-26  
> **Baseline Reference**: [`docs/SITEMAP.md`](../SITEMAP.md) (commit `1d3da0e`)  
> **Status Convention**:
> - `Confirmed`: Verified implemented in current baseline or explicitly confirmed by the product owner.
> - `Proposed`: Candidate governance fix, compliance alignment, or future enhancement requiring explicit user approval before design/implementation.

---

## 1. Product Vision & Scope Boundary

### 1.1 Product Positioning (`Confirmed`)
**小瑞综合时钟桌面 (Xiaoru Integrated Clock Desktop / 小瑞総合時計デスクトップ)** is a Go-first, GPU-native desktop time management and focus suite built on `github.com/vivaui/viva`, targeting Windows 10/11 x64 as the primary shipping platform, with macOS / Linux as secondary targets.

### 1.2 In-Scope Core Pillars (`Confirmed`)
1. **Desktop Time Display**: Main digital clock with dual Gregorian/Lunar calendar, 24 solar terms, 5-country + internet holidays, public IP country + full IP badge, OS region badge, and IP-located live weather (6-hour cache).
2. **Flexible Window Modes**: Immersive status-bar hiding (icon-only `⚙` / `⤢`), floating popout mini-clock (top/center/bottom alignment + topmost pin), and screen-edge auto-shrink status bar (`Edge Bar`).
3. **Global Time & Productivity**: 193-country World Clock, Smart Alarms with procedural audio & background precise wake, Custom Multi-Timers & Lap Stopwatch, Pomodoro Focus Tracker, Night Sleep & Ambient White Noise, "On This Day in History" feed.
4. **Personalization & Local-First Reliability**: High-performance local wallpaper carousel, system font library with cross-PC safe fallback, trilingual localization (`zh` / `en` / `ja`), zero-redundancy atomic JSON persistence with `.bak` recovery, Windows autostart (`Run` + `StartupApproved`).
5. **Commercialization & Distribution**: 7-day free trial with hard lockout barrier, monthly (`¥3`) / yearly (`¥28`) / full-test licensing model, Windows portable EXE / WiX v4 MSI / Inno Setup 6 wizard EXE.

### 1.3 Out-of-Scope / Unimplemented Historical Concepts (`Proposed` / Deferred)
Early root design specs (`小瑞综合时钟桌面_完整开发技术设计文档_v1.0.md`, `Viva 框架下小瑞综合时钟桌面开发实施文档.md`) mentioned multi-profiles, custom RSS URLs, internet radio playlists, external program alarm launchers, and OS sleep-wake. These are **excluded from the confirmed v1.0 baseline** unless explicitly re-approved via `OQ-*`.

---

## 2. Functional Requirements (`REQ-FUNC-*`)

| ID | Requirement Summary | Status | Current Baseline Evidence |
| :--- | :--- | :---: | :--- |
| `REQ-FUNC-001` | **Primary Digital Clock**: Large hero digital time (12H/24H, optional seconds), baseline-aligned AM/PM; analog dial UI removed by product owner decision. | `Confirmed` | `pkg/ui/view_main.go`, `pkg/clock/clock.go` |
| `REQ-FUNC-002` | **Sub-Time Location & Full Public IP Capsule**: Display public IP country with full unmasked IP alongside OS country/region directly below the time digits. | `Confirmed` | `pkg/ui/view_main.go`, `pkg/iploc/iploc.go` |
| `REQ-FUNC-003` | **Dual Calendar, Solar Terms & Holidays**: 1900–2050 Gregorian/Lunar calendar with GanZhi & Zodiac, 24 solar terms, CN/US/JP/GB/FR holidays + internet festivals, explicit "None" fallback. | `Confirmed` | `pkg/clock/lunar.go`, `pkg/clock/holiday.go` |
| `REQ-FUNC-004` | **IP-Located Live Weather (6h Cadence)**: Query Open-Meteo using public IP coordinates (or OS city fallback when offline), display `📍 Country Region City • Weather Temp`, refresh every 6 hours, support `°C`/`°F`. | `Confirmed` | `pkg/weather/weather.go`, `pkg/iploc/iploc.go` |
| `REQ-FUNC-005` | **Global World Clock (193 Countries + Major Cities)**: Trilingual/code/timezone search, continent filters, alias canonicalization, duplicate alert modal, favorites, reorder, per-city local holidays. | `Confirmed` | `pkg/world/`, `pkg/ui/view_world.go` |
| `REQ-FUNC-006` | **Smart Alarms & Precise Background Wake**: Procedural chimes with preview, one-time/daily/weekday/custom schedules, snooze (+5m), single-shot `SchedulePreciseWake` that restores tray-hidden windows on ring. | `Confirmed` | `pkg/alarm/`, `pkg/audio/`, `pkg/ui/view_alarms.go` |
| `REQ-FUNC-007` | **Custom Multi-Timers & Stopwatch**: Create/edit/delete custom timers with `HH:MM:SS` steppers & 6 presets, zero-resurrection persistence, plus centisecond lap stopwatch. | `Confirmed` | `pkg/timer/`, `pkg/ui/view_timer.go` |
| `REQ-FUNC-008` | **Pomodoro Focus Tracker**: Work / short break / long break cycles, configurable duration, Do Not Disturb toggle, daily completion statistics. | `Confirmed` | `pkg/tracker/`, `pkg/ui/view_tracker.go` |
| `REQ-FUNC-009` | **Sleep Mode & Ambient Soundscapes**: Low-light night clock, 15/30/60m + stepped timer, procedural rain/stream/ocean/white-noise loops, 5-minute linear fade-out. | `Confirmed` | `pkg/sleep/`, `pkg/audio/`, `pkg/ui/view_sleep.go` |
| `REQ-FUNC-010` | **On This Day in History**: Async Baidu Baike / Wikipedia API sync with category filter and curated offline fallback. | `Confirmed` | `pkg/rss/rss.go`, `pkg/ui/view_news.go` |
| `REQ-FUNC-011` | **High-Performance Wallpaper Carousel**: Single/multi/folder/drag-drop import, path-only indexing, on-demand 1080p downsampling, Fisher-Yates shuffle & sequential modes, frosted-glass opacity, zero disk writes during rotation. | `Confirmed` | `pkg/wallpaper/`, `pkg/ui/view_settings.go` |
| `REQ-FUNC-012` | **Popout Floating Mini-Clock**: Enlarged compact view, persistent top/center/bottom alignment, global always-on-top pin, full immersion support. | `Confirmed` | `pkg/ui/view_popout.go` |
| `REQ-FUNC-013` | **Status Bar Visibility & Full Immersive Mode**: Independent header/footer hide toggles, one-click full immersion, icon-only `⚙` (main & popout) and `⤢` (popout) controls, tray menu toggles, unconditional alarm banner override. | `Confirmed` | `pkg/ui/view_settings.go`, `view_main.go`, `view_popout.go`, `cmd/worldclock/main.go` |
| `REQ-FUNC-014` | **Screen-Edge Auto-Shrink Status Bar (`Edge Bar`)**: Auto-shrink to compact strip when dragged near screen edges or via preview button; deferred to `OnWake` (zero `Paint` reentrancy), `WM_CANCELMODE` drag termination + 45ms size verify, one-click restore with `IsAwayFromEdge` debounce. | `Confirmed` | `pkg/ui/edgebar.go`, `view_edgebar.go`, `state.go`, `window_windows.go` |
| `REQ-FUNC-015` | **System Font Library & Typography Controls**: Curated + full OS font enumeration (symbol-font filtered), cross-PC safe fallback, DirectWrite glyph fallback, clock size/color & UI scale/color customization. | `Confirmed` | `pkg/ui/fonts.go`, `pkg/ui/view_settings.go` |
| `REQ-FUNC-016` | **Windows Autostart & Tray Lifecycle**: Single-instance IPC restore, close-to-tray vs exit setting, Windows `Run` quoted path + `StartupApproved` sync, CWD normalization on login launch. | `Confirmed` | `cmd/worldclock/main.go`, `pkg/ui/autostart_windows.go` |
| `REQ-FUNC-017` | **Trilingual Localization (`zh` / `en` / `ja`)**: Instant in-app switching across all views, toggles, cities, holidays, and tray menu. | `Confirmed` | `pkg/i18n/i18n.go` |
| `REQ-FUNC-018` | **7-Day Trial & Pro Subscription Gate**: Local trial countdown, anti-clock-rollback, hard full-screen lockout on expiration with audio mute, monthly (`¥3`) / yearly (`¥28`) / full-test mode. | `Confirmed` | `pkg/license/license.go`, `pkg/ui/view_pro.go` |
| `REQ-FUNC-019` | **Real Microsoft Store WinRT IAP Integration**: Connect `pkg/license` to real `Windows.Services.Store` purchase/license verification and replace placeholder Store IDs before Store submission. | `Proposed` | Currently local state machine only (`OQ-001`) |
| `REQ-FUNC-020` | **Alarm URL Action Decision (`pkg/action`)**: Either wire `pkg/action` (open validated external HTTP/HTTPS URL on alarm ring) into Alarm UI & scheduler, or remove dead unwired code. | `Proposed` | Currently standalone unwired package (`OQ-002`) |
| `REQ-FUNC-021` | **Legacy Analog Code Cleanup**: Remove obsolete `StyleAnalog`, `ComputeAnalogGeometry`, and unused `ClockStyle` i18n/storage remnants if analog dial is permanently discontinued. | `Proposed` | Still present in `pkg/clock`, `pkg/i18n`, `pkg/storage` (`OQ-003`) |

---

## 3. Non-Functional Requirements (`REQ-NFR-*`)

| ID | Category | Requirement | Status |
| :--- | :--- | :--- | :---: |
| `REQ-NFR-001` | **Idle Efficiency** | Strict zero idle polling: no background busy loops or heartbeat timers; idle CPU/GPU must remain `0%`; redraws scheduled solely at second/minute boundaries or active timers/slides. | `Confirmed` |
| `REQ-NFR-002` | **Render Safety & Performance** | Zero reflection or `map[string]any` in layout/input/render paths; zero Win32 synchronous window mutations (`SetWindowPos`/`ShowWindow`) inside `Paint` / `flex.View.Draw`; maintain low per-paint allocations (`go test -bench`). | `Confirmed` |
| `REQ-NFR-003` | **Disk & Data Integrity** | Zero-diff write skipping (`lastSaved` byte compare), memory-backed `.bak` backup before overwrite, automatic corruption recovery on startup, zero disk writes during automatic wallpaper slideshows. | `Confirmed` |
| `REQ-NFR-004` | **Concurrency Safety** | All 17 packages must pass `go test -race ./...` cleanly; cross-thread events must marshal onto the UI thread via `wakeMu` + `Invalidator.Invalidate()`. | `Confirmed` |
| `REQ-NFR-005` | **Production Code Hygiene** | Remove `"testing"` import from production file `pkg/rss/rss.go` and eliminate dead code / test-only hooks leaking into release builds. | `Proposed` |
| `REQ-NFR-006` | **Security & Vulnerability Hygiene** | Run `govulncheck` / static network audit on all outbound endpoints (`iploc`, `weather`, `rss`), enforce HTTPS with timeouts and response size caps, ensure no secret or PII leaks. | `Proposed` |

---

## 4. Distribution, Compliance & Packaging Requirements (`REQ-DIST-*`, `REQ-COMP-*`)

| ID | Requirement | Status | Notes |
| :--- | :--- | :---: | :--- |
| `REQ-DIST-001` | **Windows Multi-Format Installers**: Reproducible generation of portable EXE + ZIP (`build_windows.ps1`), WiX v4 GUI `.msi` (`WixUI_InstallDir`), and Inno Setup 6 Chinese/EN/JA wizard `_Setup.exe` (path selection, desktop shortcut, optional autostart, launch on finish). | `Confirmed` | Verified in `packaging/build_all_packages.ps1` |
| `REQ-DIST-002` | **AV False-Positive Mitigation**: Preserve Go symbols/BuildID, embed complete Windows PE `.syso` (`asInvoker`, version info, icon), apply Authenticode signing, document AV exclusions clearly; keep Themida strictly optional and out of default builds. | `Confirmed` | Documented in `README.md` & `packaging/themida/` |
| `REQ-DIST-003` | **macOS / Mac App Store Delivery**: Generate `assets/icon.icns`, verify `.github/workflows/build_macos.yml` on real `macos-14` runner, implement real macOS audio (`AVFoundation`/CoreAudio) & window adapters if shipping on macOS, and sign `.pkg` with Apple Distribution certificates. | `Proposed` | Currently scaffold only (`Unverified`, `OQ-004`) |
| `REQ-COMP-001` | **Privacy Policy & Store Listing Accuracy**: Align `docs/PRIVACY_POLICY.md` with actual optional outbound HTTPS requests (public IP lookup, Open-Meteo weather, Baidu/Wikipedia history) and fix outdated/duplicated copy in `docs/MICROSOFT_STORE_LISTING.md` (remove analog clock claim). | `Proposed` | Compliance gap identified in Phase 1 (`OQ-005`) |
| `REQ-COMP-002` | **Trusted Code Signing for Public Release**: Obtain a trusted CA / EV certificate (for direct Windows web distribution) or publish via Microsoft Store MSIX signing to eliminate SmartScreen / self-signed certificate warnings. | `Proposed` | Currently uses local self-signed cert (`OQ-006`) |
