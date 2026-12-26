# ADR-004: Windows-First Delivery, Store Compliance Alignment & Deferred Platforms

- **Status**: `Accepted` (Converged in Phase 5)
- **Date**: 2026-12-26
- **Related**: `REQ-DIST-001`, `REQ-DIST-003`, `REQ-COMP-001`, `REQ-COMP-002`, `OQ-001`, `OQ-004`, `OQ-005`, `OQ-006`, `OQ-008`, `GF-007`, `GF-011`, `GF-014`

## Context
The application is fully verified on Windows 10/11 x64 (including D3D11/DirectWrite, Win32 edge-bar/topmost, `winmm.dll` audio, `Run` + `StartupApproved` autostart, WiX v4 MSI, and Inno Setup 6 wizard), whereas macOS/Linux adapters are no-op stubs and real WinRT Store IAP is not yet provisioned. Meanwhile, `docs/PRIVACY_POLICY.md` and `docs/MICROSOFT_STORE_LISTING.md` have compliance/accuracy drift, and `pkg/license` currently exposes test-unlock controls unconditionally.

## Decision
1. **Windows-First v1.0 Scope**: Treat Windows 10/11 x64 as the sole GA platform for v1.0; mark macOS/Linux (`packaging/macos/`, `*_other.go`) as `Deferred / Experimental` until v1.1.
2. **Licensing, Rollback & Store Release Gate**: Extend >1h clock-rollback detection to `PlanMonthly`/`PlanYearly` in `pkg/license` (`GF-007`). Retain local state machine during development (`OQ-001` Option B), but enforce a mandatory release gate before Microsoft Store submission: either wire real WinRT `Windows.Services.Store` IAP or ship v1.0 free/unlocked with `ActivateFullTest`/`ResetToTrial` stripped via build tag (avoiding Store Policy 10.8 rejection).
3. **Signing & Installer Hygiene**: Target Microsoft Store MSIX signing for public Store release (`OQ-006` Option A); verify Inno Setup 6.7.3 commercial terms (`RISK-005` / `GF-011`) or standardize commercial direct downloads on WiX v4.0.5 `.msi` + portable EXE/ZIP.
4. **Compliance & Doc Convergence**: Update `docs/PRIVACY_POLICY.md` to disclose optional read-only HTTPS calls (zero developer tracking), fix outdated/duplicated copy in `docs/MICROSOFT_STORE_LISTING.md`, re-measure and sync binary size figures across all three `docs/DEVELOPER_GUIDE_{ZH,EN,JA}.md` guides after Phase 8 cleanups (`GF-014`), and archive legacy root design docs under `docs/archive/`.

## Consequences
- **Positive**: Focuses engineering effort on a rock-solid, Store-compliant Windows v1.0 release without blocking on macOS hardware or Partner Center provisioning.
- **Negative**: Cross-platform users on macOS/Linux remain unsupported until v1.1.
