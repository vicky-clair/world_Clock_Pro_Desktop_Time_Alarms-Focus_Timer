# Known Issues & Accepted Limitations — 小瑞综合时钟桌面 (EGM Phase 9 QA)

> **Governance Mode**: EGM Mode B — Phase 9 Quality Assurance  
> **Baseline Commit**: `03349c0` (`main`)  
> **Date**: 2026-12-26

---

## 1. Open / Deferred Governance & Release Items

| ID | Severity | Status | Area | Description & Mitigation |
| :---: | :---: | :---: | :--- | :--- |
| `GF-011` | **Medium** | `Deferred (Phase 11)` | `packaging/` | Inno Setup 6.7.3 commercial licensing terms for paid software distribution have not yet been audited; standardize paid distribution on WiX MSI and/or Microsoft Store MSIX at Phase 11 Release Readiness gate. |
| `KI-001` | **Low** | `Blocked (Tooling)` | Security Scan | `govulncheck` is not installed on the current Windows development host (`GOVULNCHECK=NOT_INSTALLED`). Recommended to run `govulncheck ./...` in CI or prior to Phase 11 final release. |
| `KI-002` | **Low** | `Accepted` | `cmd/worldclock` | Automated statement coverage of `cmd/worldclock` is `0.0%` because `main.go` binds OS-level Win32 single-instance mutex, system tray, and Viva `app.Run`. Mitigated by `build_windows.ps1` + manual desktop smoke verification. |
| `KI-003` | **Low** | `Accepted (Env)` | `pkg/ui` Tests | On Windows hosts running real-time file antivirus (e.g., Kaspersky), atomic temp-file rename (`writeFileAtomic`) followed immediately by `t.TempDir()` cleanup can hit transient `ERROR_DIR_NOT_EMPTY`. Mitigated in `setupTestApp` via bounded `t.Cleanup` retry (zero production impact). |

---

## 2. Intentionally Deferred v1.1 / Store Scope (`TASK-OPT-*`)

| ID | Description | Target |
| :--- | :--- | :---: |
| `TASK-OPT-001` | Replace local subscription simulation with live Microsoft Store WinRT `Windows.Services.Store` IAP & real Partner Center 12-character Add-on Store IDs (`OQ-001`). | Pre-Store Submission |
| `TASK-OPT-002` | Native macOS audio (`CoreAudio`/`AVFoundation`), window adapters, `assets/icon.icns`, and `macos-14` CI verification (`OQ-004`, `ADR-004`). | v1.1 |
| `TASK-OPT-003` | Automated MSIX packaging pipeline and commercial EV / Store code signing (`OQ-006`). | Phase 11 / Store Release |
