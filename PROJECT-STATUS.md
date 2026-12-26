# Project Governance Status — 小瑞综合时钟桌面

> **Governance Framework**: EGM Mode B (Full 13-Phase Lifecycle)  
> **Last Updated**: 2026-12-26  
> **Code Baseline Commit**: `03349c0` (`main` + Phase 9–13 QA/Audit/Release/Drift/Next-Version docs & Phase 10.5 hotfix verified in working tree)

---

## 1. Phase Progress Tracker

| Phase | Name | Status | Primary Deliverable(s) |
| :---: | :--- | :---: | :--- |
| **Phase 0** | Bootstrap Knowledge Map | **Completed & Approved** | [`docs/SITEMAP.md`](./docs/SITEMAP.md), directory `README.md` contracts |
| **Phase 1** | Requirements Analysis | **Completed & Approved** | [`docs/requirements/requirements-analysis.md`](./docs/requirements/requirements-analysis.md), [`feature-list.md`](./docs/requirements/feature-list.md), [`open-questions.md`](./docs/requirements/open-questions.md) |
| **Phase 2** | Technology Research & Risks | **Completed & Approved** | [`docs/research/technology-research.md`](./docs/research/technology-research.md), [`technology-comparison.md`](./docs/research/technology-comparison.md), [`technical-risks.md`](./docs/research/technical-risks.md) |
| **Phase 3** | Formal Technical Architecture | **Completed & Approved** | [`docs/architecture/system-architecture.md`](./docs/architecture/system-architecture.md), [`module-boundaries.md`](./docs/architecture/module-boundaries.md), `docs/adr/ADR-001..004` |
| **Phase 4** | Goldfish Architecture Review | **Completed & Approved** | [`docs/audits/goldfish-architecture-review.md`](./docs/audits/goldfish-architecture-review.md) (4 fresh-context reviewers, 14 findings) |
| **Phase 5** | Resolution & Convergence | **Completed & Approved** | [`docs/audits/review-resolution.md`](./docs/audits/review-resolution.md), `PROJECT-STATUS.md`, converged architecture & ADRs |
| **Phase 6** | Development Roadmap & Tasks | **Completed & Approved** | [`docs/development/milestones.md`](./docs/development/milestones.md), [`development-roadmap.md`](./docs/development/development-roadmap.md), [`task-breakdown.md`](./docs/development/task-breakdown.md) |
| **Phase 7** | Agent Engineering Standards | **Completed & Approved** | [`AGENTS.md`](./AGENTS.md) (20-section Viva + EGM Mode B governance specification) |
| **Phase 8** | Controlled Milestone Execution | **Completed & Approved** | Committed & pushed at `03349c0` (`M0`+`M1`+`M2`, `TASK-001`–`011`) |
| **Phase 9** | Quality Assurance | **Completed & Approved** | [`docs/qa/test-plan.md`](./docs/qa/test-plan.md), [`test-report.md`](./docs/qa/test-report.md), [`known-issues.md`](./docs/qa/known-issues.md) |
| **Phase 10** | Independent Code Quality Review | **Completed & Approved (Hotfix Verified)** | [`docs/audits/code-quality-report.md`](./docs/audits/code-quality-report.md) (`CQ-002`–`005` & hermetic weather test fixed and `-race` verified) |
| **Phase 11** | Release Readiness & Delivery | **Completed & Approved** | [`docs/release/release-checklist.md`](./docs/release/release-checklist.md), [`release-notes.md`](./docs/release/release-notes.md), [`deployment-guide.md`](./docs/release/deployment-guide.md) |
| **Phase 12** | Architecture & Doc Drift Check | **Completed & Approved** | [`docs/audits/architecture-drift-report.md`](./docs/audits/architecture-drift-report.md); reconciled [`docs/SITEMAP.md`](./docs/SITEMAP.md) & [`pkg/README.md`](./pkg/README.md) (`CQ-007` resolved) |
| **Phase 13** | Next-Version Iteration Plan | **Completed (EGM Mode B Closed)** | [`docs/requirements/next-version-requirements.md`](./docs/requirements/next-version-requirements.md), [`docs/development/next-version-plan.md`](./docs/development/next-version-plan.md) |

---

## 2. Accepted Architecture Decision Records (ADRs)

- [`ADR-001`](./docs/adr/ADR-001-deferred-win32-window-mutations.md): Defer Win32 Window Mutations to `OnWake` (`ProcessPendingWake`) — **Accepted**
- [`ADR-002`](./docs/adr/ADR-002-https-bounded-external-apis.md): Enforce HTTPS, Dedicated Clients, Bounded Reads & Failure Backoff on External APIs — **Accepted**
- [`ADR-003`](./docs/adr/ADR-003-dead-code-and-production-hygiene.md): Remove Unwired Dead Code (`pkg/action`, analog remnants) & Production `"testing"` Imports (`pkg/rss`, `pkg/audio`) — **Accepted**
- [`ADR-004`](./docs/adr/ADR-004-windows-first-distribution-and-compliance.md): Windows-First Delivery, Store Compliance Alignment & Deferred Platforms — **Accepted**

---

## 3. Open Code Remediation Backlog (Phase 8 Completed)

- **Resolved in `M0` (Verified)**: `GF-001`, `GF-002`, `GF-003`, `GF-005`, `GF-006`, `GF-008`.
- **Resolved in `M1` (Verified)**: `GF-004`, `GF-007`, `GF-009`, `GF-013`, `OQ-002`, `OQ-003`.
- **Resolved in `M2` (Verified)**: `GF-014` (`AppState.LastError` + `log.Printf` + real `13.04 MiB` binary size sync), `OQ-005` (`PRIVACY_POLICY.md` & `MICROSOFT_STORE_LISTING.md` aligned), `OQ-008` (historical root docs archived to `docs/archive/`).
- **Deferred to Phase 11 Release Gate**: `GF-011` (Inno Setup commercial license check / WiX MSI + Store MSIX standardization).
