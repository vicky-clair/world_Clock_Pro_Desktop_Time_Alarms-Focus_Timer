# ADR-001: Defer Win32 Window Mutations to `OnWake` (`ProcessPendingWake`)

- **Status**: `Accepted` (Converged in Phase 5)
- **Date**: 2026-12-26
- **Related**: `REQ-FUNC-014`, `REQ-NFR-002`, `GF-007`, `GF-009`, `GF-013`, `GF-014`, `pkg/ui/state.go`, `pkg/ui/window_windows.go`

## Context
On Windows, calling `SetWindowPos` or `ShowWindow` synchronously sends `WM_SIZE` / `WM_WINDOWPOSCHANGED` directly to `windowProc` on the same call stack. When invoked inside Viva's `Paint` → `flex.View.Draw`, `WM_SIZE` re-enters `Paint` → `flex.View.Begin`, resetting `f.nodes = f.nodes[:0]` while the outer `Draw` pass still holds parent indices, causing an immediate `index out of range` panic. Additionally, shrinking while the user is dragging the title bar conflicts with Windows' `SC_MOVE` modal drag loop.

## Decision
1. All native Win32 window geometry, Z-order (`HWND_TOPMOST`), and `Window.Show()` mutations **triggered from `Paint`, `flex.View.Draw`, or background goroutines** MUST be queued under `AppState.wakeMu` (last-write-wins coalescing per operation slot) and executed strictly inside `cfg.OnWake` (`AppState.ProcessPendingWake()` in `pkg/ui/state.go`). Direct `win.Show()` inside UI-thread `OnReopen` and tray callbacks (`cmd/worldclock/main.go`) is safe because those execute outside `Paint`.
2. When shrinking into Edge Bar mode while `VK_LBUTTON` is held, `platformShrinkWindowToEdgeBar` (`pkg/ui/window_windows.go`) sends `WM_CANCELMODE` + `ReleaseCapture()` to exit the modal drag loop cleanly, followed by a single-shot 45ms timer that marshals `pendingEdgeVerifyShrink` back onto the UI thread via `wakeMu` + `Invalidate()` (never calling Win32 from the timer goroutine) and is cancelled on `ExitEdgeBar` / `OnClosed`.
3. `platformGetMonitorWorkArea` converts physical `MONITORINFO.RcWork` to logical pixels for `DetectScreenEdge` (`pkg/ui/edgebar.go`), while `SetWindowPos` operates strictly in physical pixels via `MonitorFromWindow`. Share a single `AppWindowTitle` constant between `pkg/ui/app.go` and `pkg/ui/window_windows.go`.

## Consequences
- **Positive**: Eliminates `Paint` reentrancy crashes, fixes drag-loop override on edge snap, and keeps high-DPI / multi-monitor geometry accurate.
- **Negative**: Native window resize lags the UI state flag by one `PostMessage(wmRedraw)` turn (<1ms on desktop); tests injecting `ShrinkWindowHook`/`RestoreWindowHook` must invoke `ProcessPendingWake()`.
