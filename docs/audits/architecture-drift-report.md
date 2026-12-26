# Architecture & Documentation Drift Report (EGM Phase 12)

> **Governance Mode**: EGM Mode B — Phase 12 Architecture & Doc Drift Check  
> **Audit Date**: 2026-12-26  
> **Scope**: Cross-check all active docs (`README.md`, `AGENTS.md`, `PROJECT-STATUS.md`, `docs/SITEMAP.md`, `pkg/README.md`, `cmd/worldclock/README.md`, `packaging/README.md`, `docs/architecture/*`, `docs/adr/*`, `docs/DEVELOPER_GUIDE_{ZH,EN,JA}.md`, `docs/PRIVACY_POLICY.md`, `docs/MICROSOFT_STORE_LISTING.md`) against post-Phase 10.5 codebase reality.

---

## 1. Drift Findings & Reconciliation Actions

| Artifact | Drift Detected | Action Taken in Phase 12 | Status |
| :--- | :--- | :--- | :---: |
| [`docs/SITEMAP.md`](../SITEMAP.md) | Still reflected Phase 0 snapshot (17 packages, `pkg/action`, `AnalogGeometry`, `"testing"` in `pkg/rss`, `~8.1 MiB` drift note, unarchived root docs) (`CQ-007`) | Reconciled to 16 packages (`cmd/worldclock` + 15 `pkg/*`), updated runtime status of all packages, documented `docs/archive/` and resolved Phase 0 hygiene items | **Resolved** |
| [`pkg/README.md`](../../pkg/README.md) | Listed 16 packages including removed `action` and old unwired note (`CQ-007`) | Updated to 15 packages, removed `action`, added `Window.Close` `OnWake` rule, atomic persistence contract, and `-tags store` build-tag split | **Resolved** |
| [`docs/DEVELOPER_GUIDE_{ZH,EN,JA}.md`](../DEVELOPER_GUIDE_ZH.md) | Previously cited `~8.1 MiB` and analog clock comments | Reconciled to measured `13.04 MiB` and digital-only clock in Phase 8 `M2`; verified clean in Phase 12 | **Clean** |
| [`docs/PRIVACY_POLICY.md`](../PRIVACY_POLICY.md) | Previously claimed zero network calls | Reconciled in Phase 8 `M2` to disclose optional read-only HTTPS APIs (`ipwho.is`, Open-Meteo, Baidu/Wikipedia) | **Clean** |
| [`docs/MICROSOFT_STORE_LISTING.md`](../MICROSOFT_STORE_LISTING.md) | Previously contained analog clock claims and duplicate Section 6 | Reconciled in Phase 8 `M2`; verified clean in Phase 12 | **Clean** |
| [`docs/adr/ADR-001..004`](../adr/ADR-001-deferred-win32-window-mutations.md) | Historical "Context" sections intentionally preserve pre-fix rationale (`ip-api.com`, `pkg/action`, analog remnants) | Preserved verbatim as immutable ADR history; all 4 ADR decisions match current code | **Clean (Intentional History)** |
| [`AGENTS.md`](../../AGENTS.md) | 20-section Viva & EGM Mode B governance specification | Verified 100% aligned with current `L0→L1→L2→L3` boundaries, `OnWake` rule, `-tags store` gate, and verification commands | **Clean** |

---

## 2. Architectural Boundary & Invariant Verification

- **Package Layering (`L0 → L1 → L2 → L3`)**: Verified intact — 0 upward imports, 0 `"testing"` imports in production files.
- **ADR Compliance**:
  - `ADR-001` (Deferred Win32 Mutations): Enforced across EdgeBar, Topmost, ShowWindow, and Lockout Close (`CQ-003` resolved in Phase 10.5).
  - `ADR-002` (HTTPS, Dedicated Clients, Bounded Reads, Backoff): Enforced across `pkg/iploc`, `pkg/weather`, and `pkg/rss` (`CQ-006` per-day `rss` retry policy noted for v1.0.1).
  - `ADR-003` (Dead Code & Production Hygiene): `pkg/action`, analog dead code, and production `"testing"` imports all removed.
  - `ADR-004` (Windows-First & Store Compliance): Windows signed build verified (`13.04 MiB`); Store WinRT IAP (`CQ-001` / `TASK-OPT-001`) and macOS (`TASK-OPT-002`) clearly gated.

---

## 3. Conclusion

Zero unresolved architectural or documentation drift remains across active v1.0 governance and developer documents. Ready for **Phase 13 (Next-Version Iteration Plan)** upon user approval.
