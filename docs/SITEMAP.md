# Project Sitemap & Knowledge Map (EGM Phase 0)

> **Governance Mode**: EGM Mode B (Full 13-Phase) — Phase 0 Bootstrap Knowledge Map (Read-Only Inventory)  
> **Snapshot Date**: 2026-12-26  
> **Repository**: `worldclock` (`小瑞综合时钟桌面 / Xiaoru Integrated Clock Desktop / 小瑞総合時計デスクトップ`)  
> **Baseline Commit**: `1d3da0e` (`main`)

---

## 1. Repository Overview & Tech Stack

| Dimension | Verified Reality |
| :--- | :--- |
| **Language & Runtime** | Go `1.26` (`go.mod`), zero WebView / HTML / CSS / JS runtime |
| **UI Framework** | `github.com/vivaui/viva v0.2.4` (Direct3D 11 + DirectWrite on Windows; indirect: `github.com/ebitengine/purego v0.11.1`) |
| **Codebase Size** | 17 Go packages, 76 `.go` files total (every package includes at least one `*_test.go`) |
| **Primary Target OS** | Windows 10 / 11 x64 (production built & verified) |
| **Secondary Targets** | macOS (`packaging/macos/`, `.github/workflows/build_macos.yml` — **Unverified on real macOS**), Linux (non-Windows stubs only — **Unverified**) |
| **Architecture Rules** | Enforced by [`AGENTS.md`](../AGENTS.md): declarative value-type paint, zero idle polling, zero reflection in render paths, stable `ui.Tree` IDs |

---

## 2. Top-Level Directory Map

```text
the-world-clock-on-the-desktop/
├── cmd/worldclock/          # Application entrypoint, single-instance lock, system tray, Windows PE .syso (see cmd/worldclock/README.md)
├── pkg/                     # 16 domain & UI Go packages (see pkg/README.md)
├── assets/                  # App icons: icon.ico (701 B), icon.png (679 B) — note: icon.icns missing
├── packaging/               # Windows MSI (WiX v4), Setup EXE (Inno Setup 6), Themida guide, macOS bundle scaffold (see packaging/README.md)
├── .github/workflows/       # CI workflow: build_macos.yml (macos-14 universal bundle + DMG)
├── docs/                    # Developer guides (ZH/EN/JA), audit reports, store listing, privacy policy, SITEMAP.md
├── build_windows.ps1        # Clean Windows EXE build + self-signed Authenticode signing + ZIP packaging
├── viva.toml                # Viva project metadata manifest
├── AGENTS.md                # Viva engineering guidelines for AI coding assistants
├── README.md                # Trilingual user & quick-start documentation
├── 小瑞综合时钟桌面_完整开发技术设计文档_v1.0.md   # Historical v1.0 design spec (contains aspirational features beyond current scope)
└── Viva 框架下小瑞综合时钟桌面开发实施文档.md       # Historical Viva implementation spec (contains multi-OS aspirations)
```

---

## 3. Go Package Inventory (17 Packages)

| Package | Files (Total / Test) | Responsibility | Runtime Integration Status |
| :--- | :---: | :--- | :--- |
| `cmd/worldclock` | 3 / 1 (`+rsrc_windows_amd64.syso`) | Main entry, CWD normalization, `singleinstance` lock, system tray menu, `vivahead` headless hook | **Active** |
| `pkg/ui` | 27 / 3 | Viva views, `AppState`, `ProcessPendingWake`, themes, system font fallback, Win32 topmost/edge-bar/DPI, autostart, `app.Driver` tests & benchmarks | **Active** |
| `pkg/clock` | 10 / 4 | Time formatting, 1900–2050 lunar/zodiac calendar, 24 solar terms, 5-country + internet holidays, OS region detection, boundary delay, analog geometry | **Active** (`AnalogGeometry` unused by UI) |
| `pkg/world` | 4 / 1 | 193 UN countries + major cities catalog, alias canonicalization, continent filter, favorites & ordering | **Active** |
| `pkg/alarm` | 3 / 1 | Alarm model, one-time/daily/weekday/custom schedule, next occurrence, snooze | **Active** |
| `pkg/audio` | 5 / 1 | Procedural 16-bit PCM WAV synthesis (chimes, rain, stream, ocean, white noise) + Windows `winmm.dll` playback | **Active on Windows** (no-op stub on `!windows`) |
| `pkg/timer` | 3 / 1 | Multi-timer CRUD + centisecond lap stopwatch | **Active** |
| `pkg/wallpaper` | 3 / 1 | Folder/image path indexing, Fisher-Yates shuffle, 1080p downsampling, RGBA premultiplied bitmap, presets | **Active** |
| `pkg/storage` | 2 / 1 | Thread-safe settings store, deep-copy isolation, zero-diff write skip (`lastSaved`), `.bak` disaster recovery | **Active** |
| `pkg/iploc` | 2 / 1 | Async public IP geolocation (country/region/city/lat/lon) with 6-hour cache | **Active** |
| `pkg/weather` | 2 / 1 | Open-Meteo live weather via IP coords or city fallback, 6-hour cache, °C/°F formatting | **Active** |
| `pkg/rss` | 2 / 1 | "On This Day in History" (Baidu Baike + Wikipedia APIs) with curated offline archive | **Active** (note: `rss.go` imports `"testing"`) |
| `pkg/sleep` | 2 / 1 | Night sleep countdown, ambient sound selection, 5-minute linear fade-out | **Active** |
| `pkg/tracker` | 2 / 1 | Pomodoro work/short-break/big-break state machine, DND toggle, daily stats | **Active** |
| `pkg/license` | 2 / 1 | 7-day trial, anti-clock-rollback, monthly (¥3) / yearly (¥28) / full-test local state machine | **Active (Local State Only)** |
| `pkg/i18n` | 2 / 1 | Trilingual dictionary (`zh`, `en`, `ja`) | **Active** |
| `pkg/action` | 2 / 1 | Alarm URL action model & SSRF/loopback validator | **Unwired (Standalone Library)** |

---

## 4. Reality Verification: Implemented vs. Unimplemented / Stub / Doc Drift

### 4.1 Verified Implemented & Wired Features
- **Main Clock & Dual Calendar**: Digital hero clock, public IP country/full IP badge, OS region badge, 1900–2050 Gregorian/Lunar calendar, 24 solar terms, 5-country + internet holidays, IP-located live weather (6h refresh).
- **Immersive Status Bar Controls**: Independent header/footer hide toggles, one-click full immersion, icon-only controls (`⚙` / `⤢`) in main & popout views, tray menu toggles, unconditional alarm banner override.
- **Popout Mini-Clock**: Enlarged typography, top/center/bottom persistent alignment, global always-on-top pin.
- **Auto-Shrink Edge Status Bar**: Screen-edge proximity detection, DPI-aware Win32 resize deferred to `OnWake` (no `Paint` reentrancy), `WM_CANCELMODE` drag-loop termination + 45ms size verify, `IsAwayFromEdge` debounce release.
- **World Clock, Alarms, Timers, Stopwatch, Pomodoro, Sleep, History, Wallpaper, System Fonts**: All wired in `pkg/ui` and covered by `app.Driver` headless tests.
- **Windows Packaging**: Native `.syso` EXE (`build_windows.ps1`), WiX v4 GUI `.msi` (`packaging/wix/`), Inno Setup 6 Chinese/EN/JA wizard `_Setup.exe` (`packaging/innosetup/`), all Authenticode-signed with local self-signed cert.

### 4.2 Code Present but Unwired / Partially Stubbed
1. **`pkg/action` (`AlarmAction`)**: Implemented with unit tests, **not imported** by `cmd/` or `pkg/ui/`; alarms do not execute external URL actions.
2. **Analog Clock Geometry (`pkg/clock.ComputeAnalogGeometry`, `Settings.ClockStyle`)**: UI controls removed per user request; underlying geometry helper, benchmark, and JSON field remain in code.
3. **Pro Subscription & IAP (`pkg/license`)**: Local trial/plan state machine with placeholder Store IDs (`9N0000PRO_MONTHLY_3CNY`, `9N0000PRO_YEARLY_28CNY`); **no real Microsoft Store `Windows.Services.Store` WinRT IAP integration** yet.
4. **Non-Windows Platform Adapters**:
   - `pkg/audio/player_other.go`: no-op stubs (no audio playback on macOS/Linux).
   - `pkg/ui/window_other.go`: no-op stubs (no native topmost or edge-bar window resizing on macOS/Linux).
5. **macOS Packaging (`packaging/macos/`, `.github/workflows/build_macos.yml`)**: Scaffold created; `assets/icon.icns` does not exist yet; macOS build & App Store signing are **Unverified**.
6. **Themida Protection (`packaging/themida/`)**: Interactive helper script & guide only; intentionally excluded from `build_all_packages.ps1` due to AV heuristic risks.

### 4.3 Aspirational Features in Historical Root Docs (Not Implemented)
The two root design docs (`小瑞综合时钟桌面_完整开发技术设计文档_v1.0.md`, `Viva 框架下小瑞综合时钟桌面开发实施文档.md`) list broader early-stage ideas that are **not implemented** in the current codebase:
- Multi-profile isolation (switching separate alarm/theme/setting profiles)
- Custom user RSS feed URLs
- Music / internet radio playlists & custom audio file alarms
- Alarm actions: launch local program / send HTTP GET request
- Wake computer from OS sleep state

### 4.4 Observed Documentation & Hygiene Notes (Deferred to Later Phases)
- `pkg/rss/rss.go:13` imports `"testing"` in production source code (should be audited & cleaned in Phase 4/8/10).
- `docs/DEVELOPER_GUIDE_{ZH,EN}.md` cites binary size `~8.1 MiB`, whereas current symbol-preserving `build_windows.ps1` output is `~13.10 MiB` (documentation drift).
- Local self-signed certificate is used for Windows Authenticode signing; production public distribution requires a trusted CA / EV certificate or Microsoft Store signing.

---

## 5. Existing Documentation Index

| Document | Scope & Freshness |
| :--- | :--- |
| [`README.md`](../README.md) | Trilingual user guide, quick start, packaging commands, AV false-positive FAQ (current) |
| [`AGENTS.md`](../AGENTS.md) | Viva architectural rules & verification workflow (current; Phase 7 will expand to full 20-section governance if approved) |
| [`docs/DEVELOPER_GUIDE_ZH.md`](./DEVELOPER_GUIDE_ZH.md) | Chinese architecture & subsystem guide (4.1–4.13; minor binary size drift) |
| [`docs/DEVELOPER_GUIDE_EN.md`](./DEVELOPER_GUIDE_EN.md) | English architecture & subsystem guide (4.1–4.13) |
| [`docs/DEVELOPER_GUIDE_JA.md`](./DEVELOPER_GUIDE_JA.md) | Japanese architecture & subsystem guide (4.1–4.13) |
| [`docs/PROJECT_AUDIT_REPORT.md`](./PROJECT_AUDIT_REPORT.md) | Prior audit report |
| [`docs/MICROSOFT_STORE_LISTING.md`](./MICROSOFT_STORE_LISTING.md) | Microsoft Store listing preparation |
| [`docs/PRIVACY_POLICY.md`](./PRIVACY_POLICY.md) | Privacy policy (local-only storage, zero telemetry) |

---

## 6. Phase 0 Read-Only Baseline Verification (`one-shot-verify.ps1`)

Executed on `2026-12-26` against baseline commit `1d3da0e` (detected stack: `Go`):

| Check Step | Status | Notes |
| :--- | :---: | :--- |
| `Install (go mod download)` | **Passed** | Auto-fetched `go1.26.0 (windows/amd64)` toolchain |
| `Vet (go vet)` | **Passed** | Zero warnings / errors across all 17 packages |
| `Test (go test -race)` | **Passed** | All 17 packages passed with Go race detector enabled (`pkg/ui` 7.199s) |
| `Build (go build)` | **Passed** | Clean compilation |
| `Security Audit (govulncheck)` | **Not Run** | Not executed by default script; deferred to Phase 2 / Phase 10 |

