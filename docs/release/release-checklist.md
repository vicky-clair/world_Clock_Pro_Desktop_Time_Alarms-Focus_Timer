# Release Readiness Checklist — 小瑞综合时钟桌面 v1.0.0 (EGM Phase 11)

> **Governance Mode**: EGM Mode B — Phase 11 Release Readiness & Delivery  
> **Target Release**: `v1.0.0` (Windows 10/11 x64 GA)  
> **Date**: 2026-12-26

---

## 1. Local Windows Direct Distribution Gate (`v1.0.0` Portable / WiX MSI)

| Category | Gate Item | Status | Evidence / Notes |
| :--- | :--- | :---: | :--- |
| **Build & Code** | `gofmt -w cmd pkg` & `go vet ./...` | **Passed** | 0 errors, 0 warnings |
| **Build & Code** | `go test -race ./... -count=1` (16/16 packages) | **Passed** | All 16 packages pass post-Phase 10.5 hotfix; 0 data races |
| **Build & Code** | Zero production `"testing"` imports (`ADR-003`) | **Passed** | `PROD_TESTING_IMPORTS=0` |
| **Build & Code** | Signed Windows executable via `build_windows.ps1` | **Passed** | `dist\小瑞综合时钟桌面.exe` (`13.04 MiB`, `.syso` + Authenticode signed) |
| **Reliability** | Atomic `settings.json` / `.bak` write & recovery (`GF-001`) | **Passed** | Verified via unit tests + manual restart test |
| **Reliability** | Win32 `OnWake` deferral for EdgeBar / Topmost / Close (`ADR-001`, `CQ-003`) | **Passed** | Zero synchronous `SetWindowPos`/`Close` inside `Paint` |
| **Security** | Dedicated HTTPS clients, downgrade blocking, response caps & backoff (`ADR-002`) | **Passed** | Verified in `pkg/iploc`, `pkg/weather`, `pkg/rss` |
| **Security** | Dependency vulnerability scan (`govulncheck ./...`) | **Pending (Optional CI)** | `govulncheck` not installed on local host (`KI-001`); run in CI before public mirror release |
| **Performance** | `BenchmarkAdvanceIfDueIdle` zero-alloc (`0 B/op`, `0 allocs/op`) | **Passed** | `13.39 ns/op, 0 B/op, 0 allocs/op` |
| **Packaging (`GF-011`)** | Commercial distribution installer licensing | **Decision Recorded** | For paid/commercial distribution, standardize on **WiX v4 `.msi`** (MS-RL / open commercial use) and/or **Microsoft Store `.msix`**; do **not** distribute paid builds via Inno Setup without verifying Inno Setup 6.7.3 commercial terms. Keep Themida opt-in only. |
| **Docs & Legal** | `docs/PRIVACY_POLICY.md` discloses optional read-only HTTPS APIs | **Passed** | Aligned in `M2` (`TASK-011`) |
| **Docs & Legal** | Third-party licenses audited (`viva v0.2.4` Apache 2.0, `purego v0.11.1` Apache 2.0) | **Passed** | Audited in Phase 2 (`docs/research/technology-research.md`) |

---

## 2. Microsoft Store Submission Gate (Pre-Upload Blockers — Deferred to `TASK-OPT-001` / `TASK-OPT-003`)

> [!IMPORTANT]
> Local Windows direct release is **READY**; **Microsoft Store Partner Center submission** MUST complete the 3 items below first:

| Blocker ID | Requirement | Status |
| :---: | :--- | :---: |
| **`CQ-001` / `TASK-OPT-001`** | Wire real WinRT `Windows.Services.Store` (`StoreContext.RequestPurchaseAsync` & entitlement query) with Partner Center 12-char Add-on Store IDs; reject `PlanFullTest` & zero `SubscriptionEndUnix` under `-tags store`; open `license.MicrosoftServicesURL` on `IDBtnProManage`. | **Open (Pre-Store Blocker)** |
| **`TASK-OPT-003`** | Package signed `.msix` via Partner Center / Store certificate (`-tags store` build). | **Open (Pre-Store Blocker)** |
| **Policy 10.8** | Host `docs/PRIVACY_POLICY.md` at a public HTTPS URL and enter it in Partner Center App Properties. | **Open (Pre-Store Blocker)** |
