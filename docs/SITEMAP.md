# Project Sitemap & Knowledge Map (EGM Reconciled — Phase 12)

> **Governance Mode**: EGM Mode B (Full 13-Phase) — Phase 12 Architecture & Doc Drift Reconciliation  
> **Last Reconciled**: 2026-12-26  
> **Repository**: `worldclock` (`小瑞综合时钟桌面 / Xiaoru Integrated Clock Desktop / 小瑞総合時計デスクトップ`)  
> **Code Baseline**: Post-Phase 10.5 Hotfix (based on commit `03349c0`, `main`)

---

## 1. Repository Overview & Tech Stack

| Dimension | Verified Reality |
| :--- | :--- |
| **Language & Runtime** | Go `1.26` (`go.mod`), zero WebView / HTML / CSS / JS runtime |
| **UI Framework** | `github.com/vivaui/viva v0.2.4` (Direct3D 11 + DirectWrite on Windows; indirect: `github.com/ebitengine/purego v0.11.1`) |
| **Codebase Size** | 16 Go packages (`cmd/worldclock` + 15 `pkg/*` packages; every package includes at least one `*_test.go`; zero production `"testing"` imports) |
| **Primary Target OS** | Windows 10 / 11 x64 (production built & verified) |
| **Secondary Targets** | macOS (`packaging/macos/`, `.github/workflows/build_macos.yml` — **Unverified on real macOS**), Linux (non-Windows stubs only — **Unverified**) |
| **Architecture Rules** | Enforced by [`AGENTS.md`](../AGENTS.md): declarative value-type paint, zero idle polling, zero reflection in render paths, stable `ui.Tree` IDs |

---

## 2. Top-Level Directory Map

```text
the-world-clock-on-the-desktop/
├── cmd/worldclock/          # Application entrypoint, single-instance lock, system tray, Windows PE .syso (see cmd/worldclock/README.md)
├── pkg/                     # 15 domain & UI Go packages (see pkg/README.md)
├── assets/                  # App icons: icon.ico (701 B), icon.png (679 B) — note: icon.icns missing (v1.1)
├── packaging/               # Windows MSI (WiX v4), Setup EXE (Inno Setup 6), Themida guide, macOS bundle scaffold (see packaging/README.md)
├── .github/workflows/       # CI workflow: build_macos.yml (macos-14 universal bundle + DMG — deferred to v1.1)
├── docs/                    # Developer guides (ZH/EN/JA), EGM governance docs (requirements/research/architecture/adr/audits/development/qa/release/archive), store listing, privacy policy, SITEMAP.md
├── build_windows.ps1        # Clean Windows EXE build (~13.04 MiB) + Authenticode signing + ZIP packaging
├── viva.toml                # Viva project metadata manifest
├── AGENTS.md                # 20-section Viva & EGM Mode B engineering standards
├── PROJECT-STATUS.md        # Live 13-phase EGM governance status tracker
└── README.md                # Trilingual user & quick-start documentation
```

---

## 3. Go Package Inventory (16 Packages)

| Package | Responsibility | Runtime Integration Status |
| :--- | :--- | :--- |
| `cmd/worldclock` | Main entry, CWD normalization, `singleinstance` lock, system tray menu, `vivahead` headless hook | **Active** |
| `pkg/ui` | Viva views, `AppState`, `ProcessPendingWake` (`OnWake`), themes, system font fallback, Win32 topmost/edge-bar/DPI, autostart, `-tags store` build gate, `app.Driver` tests & benchmarks | **Active** |
| `pkg/clock` | Time formatting, 1900–2050 lunar/zodiac calendar, 24 solar terms, 5-country + internet holidays, OS region detection, boundary delay | **Active** |
| `pkg/world` | 193 UN countries + major cities catalog, alias canonicalization, continent filter, favorites & ordering | **Active** |
| `pkg/alarm` | Alarm model, one-time/daily/weekday/custom schedule, next occurrence, snooze | **Active** |
| `pkg/audio` | Procedural 16-bit PCM WAV synthesis (chimes, rain, stream, ocean, white noise), `SetMuted` test hook, Windows `winmm.dll` playback | **Active on Windows** (no-op stub on `!windows`) |
| `pkg/timer` | Multi-timer CRUD + centisecond lap stopwatch | **Active** |
| `pkg/wallpaper` | Folder/image path indexing, Fisher-Yates shuffle, 1080p downsampling, RGBA premultiplied bitmap, presets | **Active** |
| `pkg/storage` | Thread-safe settings store, deep-copy isolation, zero-diff write skip (`lastSaved`), atomic temp+`Sync()`+`os.Rename` persistence & `.bak` recovery | **Active** |
| `pkg/iploc` | Async public IP geolocation (`https://ipwho.is/`) with HTTPS downgrade block, 64 KiB cap, `5m→15m→60m` backoff, ISO localization | **Active** |
| `pkg/weather` | Open-Meteo live weather via IP coords or city fallback, HTTPS downgrade block, `5m→15m→60m` backoff, 6-hour cache, °C/°F formatting | **Active** |
| `pkg/rss` | "On This Day in History" (Baidu Baike + Wikipedia APIs) with dedicated HTTPS client, 3.5s per-provider sub-timeouts, `SetOfflineMode` hook, curated offline archive | **Active** |
| `pkg/sleep` | Night sleep countdown, ambient sound selection, 5-minute linear fade-out | **Active** |
| `pkg/tracker` | Pomodoro work/short-break/big-break state machine, DND toggle, daily stats | **Active** |
| `pkg/license` | 7-day trial, >1h anti-clock-rollback (trial & paid plans), monthly (¥3) / yearly (¥28) / full-test local state machine | **Active (Local State; WinRT IAP deferred to `TASK-OPT-001`)** |
| `pkg/i18n` | Trilingual dictionary (`zh`, `en`, `ja`) | **Active** |

---

## 4. Reality Verification: Implemented vs. Unimplemented / Stub / Doc Drift

### 4.1 Verified Implemented & Wired Features
- **Main Clock & Dual Calendar**: Digital hero clock, public IP country/full IP badge, OS region badge, 1900–2050 Gregorian/Lunar calendar, 24 solar terms, 5-country + internet holidays, IP-located live weather (6h refresh).
- **Immersive Status Bar Controls**: Independent header/footer hide toggles, one-click full immersion, icon-only controls (`⚙` / `⤢`) in main & popout views, tray menu toggles, unconditional alarm banner override.
- **Popout Mini-Clock**: Enlarged typography, top/center/bottom persistent alignment, global always-on-top pin.
- **Auto-Shrink Edge Status Bar**: Screen-edge proximity detection, DPI-aware Win32 resize deferred to `OnWake` (no `Paint` reentrancy), `WM_CANCELMODE` drag-loop termination + 45ms size verify, `IsAwayFromEdge` debounce release.
- **World Clock, Alarms, Timers, Stopwatch, Pomodoro, Sleep, History, Wallpaper, System Fonts**: All wired in `pkg/ui` and covered by `app.Driver` headless tests.
- **Windows Packaging**: Native `.syso` EXE (`build_windows.ps1`), WiX v4 GUI `.msi` (`packaging/wix/`), Inno Setup 6 Chinese/EN/JA wizard `_Setup.exe` (`packaging/innosetup/`), all Authenticode-signed with local self-signed cert.

### 4.2 Remaining Deferred / Stubbed Scope (`TASK-OPT-*`)
1. **Pro Subscription & IAP (`pkg/license`, `TASK-OPT-001`)**: Local trial/plan state machine with placeholder Store IDs; real Microsoft Store `Windows.Services.Store` WinRT IAP integration & `MicrosoftServicesURL` browser launch are required before Store upload (`CQ-001`).
2. **Non-Windows Platform Adapters (`TASK-OPT-002`)**: `pkg/audio/player_other.go` and `pkg/ui/window_other.go` are no-op stubs; `assets/icon.icns` and macOS CI remain deferred to v1.1.
3. **Store MSIX & Commercial Signing (`TASK-OPT-003`, `GF-011`)**: Paid distribution standardizes on WiX `.msi` and/or Store `.msix`; Themida remains strictly opt-in.

### 4.3 Historical Archive (`docs/archive/`)
The two historical root design specs (`小瑞综合时钟桌面_完整开发技术设计文档_v1.0.md`, `Viva 框架下小瑞综合时钟桌面开发实施文档.md`) were archived into `docs/archive/` in Phase 8 `M2` (`OQ-008`).

### 4.4 Resolved Phase 0 Hygiene Items
- Production `"testing"` imports in `pkg/rss` and `pkg/audio` were removed in Phase 8 `M1` (`PROD_TESTING_IMPORTS=0`).
- Unwired `pkg/action` and analog clock dead code were removed in Phase 8 `M1` (`OQ-002`, `OQ-003`).
- `docs/DEVELOPER_GUIDE_{ZH,EN,JA}.md` binary size was reconciled to real measured `13.04 MiB` in Phase 8 `M2` (`GF-014`).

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

