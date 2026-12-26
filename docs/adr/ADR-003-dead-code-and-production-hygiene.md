# ADR-003: Remove Unwired Dead Code & Production `"testing"` Dependency

- **Status**: `Accepted` (Converged in Phase 5)
- **Date**: 2026-12-26
- **Related**: `REQ-FUNC-020`, `REQ-FUNC-021`, `REQ-NFR-005`, `OQ-002`, `OQ-003`, `OQ-007`, `RISK-004`, `RISK-008`, `GF-004`, `GF-010`

## Context
Phase 0–4 audits found four concrete hygiene issues:
1. Both `pkg/rss/rss.go:13` **and** `pkg/audio/player_windows.go:7` import `"testing"` in production source code, linking test flags into release binaries (`GF-004`).
2. `pkg/action` is completely unwired from `cmd/` and `pkg/ui/`.
3. Analog clock UI was permanently removed, leaving unused `StyleAnalog`, `ComputeAnalogGeometry`, `Settings.ClockStyle`, and `clock.style_analog` i18n keys.

## Decision
1. Remove `import "testing"` from both `pkg/rss/rss.go` and `pkg/audio/player_windows.go`. Replace `testing.Testing()` with clean injectable fetcher/player hooks (matching `pkg/iploc.SetMockFetcher`) configured in `*_test.go` and `pkg/ui/app_test.go`'s `setupTestApp(t)`, preventing live HTTP/audio side effects during tests without leaking test booleans into production code.
2. Remove the unwired `pkg/action` directory (`OQ-002` Option B).
3. Remove unused `StyleAnalog`, `ComputeAnalogGeometry`, `clock.style_analog` i18n keys, and the `Settings.ClockStyle` struct field (relying on Go `encoding/json`'s default ignoring of unknown keys so legacy `settings.json` files remain 100% backward-compatible).

## Consequences
- **Positive**: Leaner production binary, zero test-package leakage, reduced maintenance surface.
- **Negative**: If URL-opening alarm actions are desired in v2.0, `pkg/action` can be cleanly reintroduced from Git history with full UI wiring.
