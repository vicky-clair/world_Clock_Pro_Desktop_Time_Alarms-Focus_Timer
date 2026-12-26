# `pkg/` — Domain & UI Packages Contract

## Responsibility
Contains all 15 application packages cleanly separated into headless domain logic (`alarm`, `audio`, `clock`, `i18n`, `iploc`, `license`, `rss`, `sleep`, `storage`, `timer`, `tracker`, `wallpaper`, `weather`, `world`) and the Viva declarative presentation layer (`ui`).

## Cross-Package Rules
1. **Strict Viva Render Discipline (`pkg/ui`)**:
   - No reflection or `map[string]any` in layout/input/paint paths.
   - Zero idle polling goroutines; schedule redraws via `canvas.RequestFrameIn(delay)` or single-shot `SchedulePreciseWake`.
   - All Win32 window-geometry / Z-order / show / close calls (`SetWindowPos`, `ShowWindow`, `Window.Close`) MUST execute inside `OnWake` (`AppState.ProcessPendingWake`) outside `Paint` / `flex.View.Draw`.
2. **Domain Isolation**:
   - Domain packages MUST NOT import `pkg/ui`, `pkg/storage`, or `"testing"` (in non-`_test.go` files).
   - Persistence is centralized in `pkg/storage` with deep-copy reads (`Store.Get`), zero-alloc scalar reads (`Store.GetPrefs`), zero-diff write skipping, atomic temp-file + `Sync()` + `os.Rename`, and `.bak` recovery preservation.
3. **Platform Split**:
   - OS-specific code uses `*_windows.go` and `*_other.go` build tags (`pkg/audio`, `pkg/clock`, `pkg/ui`).
   - Store release gating uses `!store` / `store` build tags (`pkg/ui/license_controls_{dev,store}.go`).
