# Milestones — 小瑞综合时钟桌面 (EGM Phase 6)

> **Governance Mode**: EGM Mode B — Phase 6 Milestone Plan  
> **Date**: 2026-12-26  
> **Governing Baseline**: [`docs/audits/review-resolution.md`](../audits/review-resolution.md), `docs/adr/ADR-001..004`  
> **Execution Rule**: Hard stop at every milestone boundary (`M0` → full verify → wait for user approval → `M1` → full verify → wait for user approval → `M2`).

---

## Milestone Summary (`M0` ~ `M2`)

| Milestone | Goal | Included Tasks | Risk / Finding Coverage | Exit Gate |
| :---: | :--- | :--- | :--- | :--- |
| **`M0`** | **Critical Data Integrity, Network Security & Wake Reliability** | `TASK-001`, `TASK-002`, `TASK-003`, `TASK-004`, `TASK-005` | `GF-001` (Critical), `GF-002`, `GF-003`, `GF-005`, `GF-006`, `GF-008` | `go vet ./...`, `go test -race ./... -count=1`, new failure-path tests pass, `BenchmarkPaintMainClock` shows no allocation regression |
| **`M1`** | **Production Code Hygiene, Dead-Code Removal & License Hardening** | `TASK-006`, `TASK-007`, `TASK-008`, `TASK-009` | `GF-004`, `GF-007`, `GF-009`, `GF-013`, `OQ-002`, `OQ-003`, `OQ-007` | Zero `"testing"` imports in non-`_test.go` files, `pkg/action` & analog dead code removed, `go test -race ./... -count=1` green |
| **`M2`** | **Store Compliance, Error Visibility & Documentation Convergence** | `TASK-010`, `TASK-011` | `GF-014`, `OQ-005`, `OQ-008` | `PRIVACY_POLICY.md` & `MICROSOFT_STORE_LISTING.md` aligned, legacy root docs archived to `docs/archive/`, binary size re-measured & synced across ZH/EN/JA guides, Windows build verified |
| **`OPT`** | **Isolated Deferred / Unapproved Optional Tasks** | `TASK-OPT-001`, `TASK-OPT-002`, `TASK-OPT-003` | `OQ-001`, `OQ-004`, `OQ-006`, `GF-011` | **NOT executed in Phase 8** unless explicitly approved later |
