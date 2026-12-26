# `pkg/` — Domain & UI Packages Contract

## Responsibility
Contains all 16 application packages cleanly separated into headless domain logic (`alarm`, `audio`, `clock`, `i18n`, `iploc`, `license`, `rss`, `sleep`, `storage`, `timer`, `tracker`, `wallpaper`, `weather`, `world`, `action`) and the Viva declarative presentation layer (`ui`).

## Cross-Package Rules
1. **Strict Viva Render Discipline (`pkg/ui`)**:
   - No reflection or `map[string]any` in layout/input/paint paths.
   - Zero idle polling goroutines; schedule redraws via `canvas.RequestFrameIn(delay)` or single-shot `SchedulePreciseWake`.
   - All Win32 window-geometry / Z-order / show calls (`SetWindowPos`, `ShowWindow`) MUST execute inside `OnWake` (`AppState.ProcessPendingWake`) outside `Paint` / `flex.View.Draw`.
2. **Domain Isolation**:
   - Domain packages MUST NOT import `pkg/ui`.
   - Persistence is centralized in `pkg/storage` with deep-copy reads (`Store.Get`), zero-alloc scalar reads (`Store.GetPrefs`), zero-diff write skipping, and `.bak` recovery.
3. **Platform Split**:
   - OS-specific code uses `*_windows.go` and `*_other.go` build tags (`pkg/audio`, `pkg/clock`, `pkg/ui`).
   - Note: `pkg/action` is currently a standalone tested library not yet wired into `pkg/ui`.
