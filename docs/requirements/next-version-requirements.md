# Next-Version Requirements — 小瑞综合时钟桌面 (EGM Phase 13)

> **Governance Mode**: EGM Mode B — Phase 13 Next-Version Iteration Plan  
> **Baseline**: v1.0.0 Windows GA (EGM Phases 0–12 Complete)  
> **Date**: 2026-12-26

---

## 1. Track A — Microsoft Store Submission Readiness (`v1.0.1-store`)

| Req ID | Source | Priority | Description & Acceptance Criteria |
| :---: | :---: | :---: | :--- |
| **`NVR-001`** | `CQ-001`, `TASK-OPT-001`, `OQ-001` | **P0 (Store Blocker)** | Integrate real WinRT `Windows.Services.Store` (`StoreContext.RequestPurchaseAsync` & license/entitlement sync) using production 12-character Partner Center Add-on Store IDs for Monthly (¥3/mo) and Yearly (¥28/yr) plans. |
| **`NVR-002`** | `CQ-001`, Policy 10.8 | **P0 (Store Blocker)** | Wire `IDBtnProManage` to open `license.MicrosoftServicesURL` (`https://account.microsoft.com/services`) in the system browser; implement real entitlement refresh in `RestorePurchases` for `-tags store` builds. |
| **`NVR-003`** | `CQ-001` | **P0 (Store Blocker)** | In `-tags store` builds, reject `PlanFullTest` (treat as `PlanTrial`) and require `SubscriptionEndUnix > 0` for `PlanMonthly`/`PlanYearly`, eliminating plaintext `settings.json` license bypass. |
| **`NVR-004`** | `TASK-OPT-003`, `GF-011` | **P0 (Store Blocker)** | Add reproducible `.msix` packaging pipeline and host `docs/PRIVACY_POLICY.md` at a public HTTPS URL; restrict paid commercial direct downloads to WiX v4 `.msi` / Store `.msix`. |
| **`NVR-005`** | `KI-001` | **P1** | Add automated GitHub Actions CI workflow running `go vet ./...`, `go test -race ./... -count=1`, `go build -tags store`, and `govulncheck ./...` on Windows runners. |

---

## 2. Track B — Reliability & Code Hygiene Polish (`v1.0.1`)

| Req ID | Source | Priority | Description & Acceptance Criteria |
| :---: | :---: | :---: | :--- |
| **`NVR-006`** | `CQ-006`, `ADR-002` | **P1** | Replace per-day failure suppression in `pkg/rss/rss.go` with `5m → 15m → 60m` exponential backoff (`failCount` + `nextRetryAt`) so transient startup offline failures self-heal automatically. |
| **`NVR-007`** | `CQ-008` | **P2** | Deduplicate `pkg/weather` (`TriggerFetchAsync` delegates to `TriggerFetchCoordsAsync`), hoist `zhMap`/`jaMap` in `pkg/iploc` to package vars, remove single-variant `clock.ClockStyle`, replace `example.com/tech/gpu-frameworks` placeholder link in `pkg/rss`, and add bounded 3-attempt AV-lock retry around `os.Rename` in `pkg/storage/settings.go`. |
| **`NVR-008`** | `CQ-008` | **P2** | Avoid redundant `https://ipwho.is/` network fetch on UI language switch (re-localize cached `CountryCode` locally via `localizeCountryName`). |

---

## 3. Track C — Cross-Platform Expansion (`v1.1.0`)

| Req ID | Source | Priority | Description & Acceptance Criteria |
| :---: | :---: | :---: | :--- |
| **`NVR-009`** | `TASK-OPT-002`, `OQ-004`, `ADR-004` | **P1 (v1.1)** | Implement native macOS audio playback (`CoreAudio`/`AVFoundation` in `pkg/audio/player_darwin.go`) and native macOS window topmost/edge-bar adapters (`pkg/ui/window_darwin.go`). |
| **`NVR-010`** | `TASK-OPT-002` | **P1 (v1.1)** | Generate `assets/icon.icns` and validate `.github/workflows/build_macos.yml` on `macos-14` runners (universal binary + signed DMG). |
| **`NVR-011`** | `ADR-004` | **P2 (v1.1+)** | Evaluate Linux desktop integration (PulseAudio/PipeWire audio + X11/Wayland tray/topmost) if community demand justifies maintenance. |
