# Deployment & Packaging Guide — 小瑞综合时钟桌面 (EGM Phase 11)

> **Governance Mode**: EGM Mode B — Phase 11 Release Readiness & Delivery  
> **Primary Platform**: Windows 10/11 x64 (`go1.26.0 windows/amd64`)  
> **Date**: 2026-12-26

---

## 1. Prerequisites

- **Go**: `1.26.0`+ (`windows/amd64`)
- **Optional Installer Tooling**:
  - **WiX Toolset v4.0.5** (recommended for commercial `.msi` distribution; see `GF-011`)
  - **Inno Setup 6.x** (optional for non-commercial local testing only until commercial license audit is completed)
- **Code Signing**: Authenticode certificate configured for `build_windows.ps1` (or Partner Center Store signing for `.msix`).

---

## 2. Standard Windows Portable / Signed Build

```powershell
# 1. Pre-build verification
gofmt -w cmd pkg
go vet ./...
go test -race ./... -count=1

# 2. Build signed executable with native PE resources (.syso)
powershell -NoProfile -ExecutionPolicy Bypass -File .\build_windows.ps1
```

**Expected Output**:
- `dist\小瑞综合时钟桌面.exe` (~`13.04 MiB`, Go symbols + BuildID preserved to minimize AV false positives, embedded `.syso` icon/version/manifest, Authenticode signed)
- `dist\小瑞综合时钟桌面_v1.0.0_Windows_x64.zip`

---

## 3. Microsoft Store Build (`-tags store`)

```powershell
# Strips dev-only test unlock/reset buttons (pkg/ui/license_controls_store.go)
go build -tags store -ldflags="-H=windowsgui" -o dist\worldclock_store.exe ./cmd/worldclock
```

> [!WARNING]
> Do **not** upload to Microsoft Partner Center until `TASK-OPT-001` (live WinRT `Windows.Services.Store` IAP & real Store IDs) and `TASK-OPT-003` (`.msix` packaging) are completed.

---

## 4. Windows Installer Packaging (`.msi`)

- Use `packaging\build_all_packages.ps1` (or run WiX v4 directly on `packaging\wix\`) to generate the `.msi` installer.
- Never commit `dist/` or compiled binaries to Git.
- Keep `packaging/themida/` strictly opt-in (excluded from default builds due to AV heuristic false-positive risks).

---

## 5. User Data, Upgrade & Rollback Procedure

- **Config Location**: `%APPDATA%\XiaoruIntegratedClockDesktop\settings.json` (plus automatic atomic backup `settings.json.bak`).
- **Upgrades**: Backward-compatible JSON loading (`unmarshalSettingsWithDefaults`) preserves existing cities, alarms, timers, wallpapers, and license timestamps; removed legacy fields (such as `"clockStyle"`) are safely ignored.
- **Rollback**: If an upgraded binary exhibits an issue, uninstall or replace `小瑞综合时钟桌面.exe` with the previous signed release binary; `settings.json.bak` retains the last known-good configuration.
