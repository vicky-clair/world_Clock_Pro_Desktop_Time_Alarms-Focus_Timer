# Development Roadmap — 小瑞综合时钟桌面 (EGM Phase 6)

> **Governance Mode**: EGM Mode B — Phase 6 Development Roadmap  
> **Date**: 2026-12-26

---

## Execution Dependency Flow

```mermaid
flowchart LR
    subgraph M0["M0: Critical Reliability & Network Security"]
        T1["TASK-001: Atomic Storage & .bak Recovery"]
        T2["TASK-002: HTTPS iploc + LimitReader + Backoff"]
        T3["TASK-003: Weather Backoff + HTTPS CheckRedirect"]
        T4["TASK-004: RSS Dedicated Client + Sub-Timeouts + Tag Fix"]
        T5["TASK-005: Deduplicated SchedulePreciseWake + Tray Invalidate"]
    end

    subgraph M1["M1: Production Hygiene & Cleanup"]
        T6["TASK-006: Remove Production testing Imports (rss & audio)"]
        T7["TASK-007: Remove pkg/action & Analog Dead Code"]
        T8["TASK-008: License Rollback on Paid Plans + Store Gate"]
        T9["TASK-009: 40ms Stopwatch-Only + Cancellable 45ms Timer + Title Const"]
    end

    subgraph M2["M2: Compliance & Doc Convergence"]
        T10["TASK-010: Persistence/Autostart Error Logging"]
        T11["TASK-011: Privacy Policy, Store Listing, Guides Sync & Root Archive"]
    end

    T1 --> T10
    T4 --> T6
    T5 --> T9
    M0 --> M1 --> M2
```

---

## Sequencing Rationale

1. **M0 First (Highest Risk Reduction)**: Fixes the `Critical` data-loss bug in `pkg/storage` (`GF-001`), eliminates plaintext HTTP & offline retry storms (`GF-002`, `GF-005`, `GF-006`), fixes per-frame timer allocation & missed tray wakeups (`GF-003`), and fixes tray toggle repaint lag (`GF-008`).
2. **M1 Second (Code Hygiene & Surface Reduction)**: Removes `"testing"` leakage from `pkg/rss` and `pkg/audio` (`GF-004`), deletes unwired `pkg/action` and analog remnants (`OQ-002`, `OQ-003`), hardens `pkg/license` rollback checks (`GF-007`), and optimizes `40ms` redraw cadence & timer cleanup (`GF-009`, `GF-013`).
3. **M2 Last (Post-Cleanup Docs & Compliance)**: Re-measures the final cleaned binary size and updates `PRIVACY_POLICY.md`, `MICROSOFT_STORE_LISTING.md`, `DEVELOPER_GUIDE_{ZH,EN,JA}.md`, and archives legacy root specs (`GF-014`, `OQ-005`, `OQ-008`).
4. **Strict Milestone Gate**: After completing `M0`, run full verification (`one-shot-verify.ps1` + benchmarks) and **stop for user approval** before starting `M1` (and likewise between `M1` and `M2`).
