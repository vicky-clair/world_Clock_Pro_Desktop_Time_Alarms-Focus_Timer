# Technology Research & License Audit — 小瑞综合时钟桌面 (EGM Phase 2)

> **Governance Mode**: EGM Mode B — Phase 2 Technology Research  
> **Snapshot Date**: 2026-12-26  
> **Approved Phase 1 Baseline**: [`docs/requirements/requirements-analysis.md`](../requirements/requirements-analysis.md), [`docs/requirements/open-questions.md`](../requirements/open-questions.md)

---

## 1. Core Stack Deep-Dive (Verified Against Codebase)

### 1.1 Runtime & UI Framework
- **Go `1.26` (`go.mod`)**: Compiles directly to a single native x64 PE executable with zero external runtime dependencies.
- **`github.com/vivaui/viva v0.2.4`**: Go-first, GPU-native desktop UI framework.
  - **Windows Backend**: Win32 windowing + Direct3D 11 rendering + DirectWrite text shaping & system font fallback (`IDWriteFactory2::GetSystemFontFallback`) + `purego` dynamic DLL loading (zero CGO requirement on Windows).
  - **Declarative Value-Type Model**: `app.Config.Paint` declares layout per frame via `flex.View.Draw`, keeping idle CPU/GPU at `0%`.
  - **Headless Testing**: `app.Driver` executes the real `Paint` callback, input router, and hit-testing without spawning an OS window.

### 1.2 Platform Integration & Native Win32 Layer
- **Window Management (`pkg/ui/window_windows.go`)**: Uses `syscall.NewLazyDLL("user32.dll")` for `SetWindowPos` (global topmost & edge-bar shrink/restore), `MonitorFromWindow` / `GetMonitorInfoW` (multi-monitor physical/logical work area), `GetDpiForWindow` (DPI scaling), `IsZoomed` / `ShowWindow`, and `SendMessageW(WM_CANCELMODE)` + `ReleaseCapture` to terminate Windows modal drag loops cleanly.
- **Autostart (`pkg/ui/autostart_windows.go`)**: Uses `advapi32.dll` to manage `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` (quoted absolute path) and `StartupApproved\Run` binary enablement state.
- **Audio Synthesis & Playback (`pkg/audio/`)**: Pure-Go 16-bit PCM WAV procedural synthesizer (`synth.go`) played asynchronously via `winmm.dll` (`PlaySoundW` + `waveOutSetVolume`).

### 1.3 External Data Services (Read-Only Optional APIs)
| Service | Code Location | Protocol | Cadence / Cache | Size Cap | Fallback |
| :--- | :--- | :---: | :--- | :---: | :--- |
| **Public IP Geolocation** | `pkg/iploc/iploc.go:207` | **`http://`** (`ip-api.com`) | 6h memory cache, 4s timeout | **None (`io.ReadAll`)** | OS region fallback |
| **Live Weather** | `pkg/weather/weather.go:218` | `https://` (`api.open-meteo.com`) | 6h memory cache | `1 MiB` (`io.LimitReader`) | Offline city snapshot |
| **On This Day in History** | `pkg/rss/rss.go:47-48` | `https://` (Baidu Baike + Wikipedia) | Daily key cache | `2 MiB` (`io.LimitReader`) | Curated offline archive |

---

## 2. Dependency & Toolchain License Audit

### 2.1 Go Module Dependencies (Verified from Local Module Cache)
| Module | Version | Direct / Indirect | Verified License | Commercial Use Compatibility |
| :--- | :---: | :---: | :--- | :--- |
| `github.com/vivaui/viva` | `v0.2.4` | Direct | **Apache License 2.0** | Commercial-friendly (retain license/notice) |
| `github.com/ebitengine/purego` | `v0.11.1` | Indirect | **Apache License 2.0** | Commercial-friendly (retain license/notice) |
| `github.com/pelletier/go-toml/v2` | `v2.4.3` | Indirect (tool/unused in runtime) | MIT *(Unverified locally — not in mod cache)* | Commercial-friendly (verify if ever linked) |

### 2.2 Build & Packaging Toolchain License Audit
| Tool | Installed Version | License / Terms | Commercial Release Note |
| :--- | :---: | :--- | :--- |
| **Go Toolchain** | `1.26.0` | BSD-3-Clause | Unrestricted commercial use |
| **WiX Toolset** | `4.0.5` | MS-RL / Apache 2.0 (pre-v7 OSMF) | Pinned to v4.0.5 to avoid v7 OSMF EULA requirement |
| **Inno Setup** | `6.7.3` | Inno Setup License | **Needs Verification**: Compiler output displays `"Non-commercial use only"` banner on 6.7.3 build; verify Inno Setup 6.7.x commercial licensing terms before commercial distribution |
| **Themida** | `3.2.6.0` | Commercial Proprietary | Optional manual tool only; excluded from automated build pipeline |

### 2.3 Third-Party API Terms Audit
| External API | Free Tier Commercial Terms | Status |
| :--- | :--- | :---: |
| `ip-api.com` (HTTP free endpoint) | **Non-commercial use only** on free HTTP tier; HTTPS requires paid Pro key | **Compliance Risk** (`RISK-001`) |
| `api.open-meteo.com` | **Non-commercial use only** on free tier; commercial apps require Commercial API license | **Compliance Risk** (`RISK-002`) |
| Wikipedia REST API / Baidu Baike | Public read-only endpoints; Wikipedia requires descriptive `User-Agent` and fair rate limits | **Acceptable** (daily cached) |

---

## 3. Explicitly Unverified Items (`Unverified`)

In compliance with EGM Phase 2 rules, the following items have **not** been executed or verified in this environment and are explicitly marked `Unverified`:
1. **`govulncheck` Vulnerability Scan (`Unverified`)**: `govulncheck` is not installed on this host; CVE verification of Go stdlib `1.26.0` and `viva v0.2.4` / `purego v0.11.1` has not yet been run.
2. **macOS Universal Binary Build & App Store Signing (`Unverified`)**: `packaging/macos/build_macos.sh` and `.github/workflows/build_macos.yml` have not been executed on a real macOS host (`OQ-004` deferred macOS to v1.1).
3. **Microsoft Store MSIX Packaging & WinRT IAP (`Unverified`)**: Partner Center Store IDs and real `Windows.Services.Store` calls are deferred per `OQ-001`.
4. **Commercial EV Authenticode Signing & VirusTotal Clean Scan (`Unverified`)**: Current binaries are signed with a local self-signed certificate (`OQ-006`).
