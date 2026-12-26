# Next-Version Development Plan — 小瑞综合时钟桌面 (EGM Phase 13)

> **Governance Mode**: EGM Mode B — Phase 13 Next-Version Iteration Plan  
> **Source Requirements**: [`docs/requirements/next-version-requirements.md`](../requirements/next-version-requirements.md)  
> **Date**: 2026-12-26

---

## 1. Planned Release Milestones

### Milestone `v1.0.1-polish` (1–2 Days, No External Blockers)
- **Scope**: `NVR-005` (Windows GitHub Actions CI + `govulncheck`), `NVR-006` (`pkg/rss` exponential backoff), `NVR-007` (hygiene & Windows `os.Rename` AV-lock retry), `NVR-008` (local IP country re-localization without re-fetch).
- **Verification Gate**: `go vet ./...`, `go test -race ./... -count=1`, `govulncheck ./...` (CI), `build_windows.ps1`.

### Milestone `v1.0.1-store` (3–5 Days, Blocked on Partner Center Provisioning)
- **Prerequisites**: Microsoft Partner Center account & provisioned 12-char Add-on Store IDs (`Monthly ¥3`, `Yearly ¥28`), public HTTPS Privacy Policy URL.
- **Scope**: `NVR-001` (WinRT `Windows.Services.Store` IAP), `NVR-002` (`MicrosoftServicesURL` browser open + Store entitlement restore), `NVR-003` (`-tags store` strict license enforcement), `NVR-004` (`.msix` packaging).
- **Verification Gate**: `go build -tags store ./cmd/worldclock`, Windows App Certification Kit (WACK) pass, sandbox Store purchase & restore test.

### Milestone `v1.1.0-macos` (1–2 Weeks)
- **Prerequisites**: macOS build host / `macos-14` GitHub Actions runner, Apple Developer signing certificate (for notarized DMG / Mac App Store).
- **Scope**: `NVR-009` (`player_darwin.go`, `window_darwin.go`), `NVR-010` (`assets/icon.icns` + `build_macos.yml` verification).
- **Verification Gate**: `go test -race ./...` on `darwin/arm64` & `darwin/amd64`, real macOS audio & tray smoke test.

---

## 2. Governance Continuity Rules

- All future milestones MUST follow [`AGENTS.md`](../../AGENTS.md) (Viva zero-idle-polling, `OnWake` native window deferral, zero production `"testing"` imports, atomic persistence, HTTPS-only bounded clients, and explicit user approval gates before commits/pushes/Store submissions).
- Any new architectural change MUST be recorded as `ADR-005+` in `docs/adr/` before implementation.
