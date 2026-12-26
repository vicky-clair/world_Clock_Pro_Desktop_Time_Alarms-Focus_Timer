# `cmd/worldclock` — Application Entrypoint Contract

## Responsibility
Owns process startup, OS-level lifecycle integration, and Viva application bootstrapping for **小瑞综合时钟桌面 (Xiaoru Integrated Clock Desktop)**.

## Files
- `main.go`: Normalizes CWD to executable directory (fixes Windows Run autostart CWD), initializes `storage.Store` and `ui.AppState`, enforces single-instance lock (`com.xiaoru.clockdesktop.v1`), creates the Viva window, and registers the system tray icon & context menu.
- `main_headless.go`: Guarded by `//go:build vivahead`; imports `github.com/vivaui/viva/headless/auto` for headless line-protocol testing without shipping in release builds.
- `rsrc_windows_amd64.syso`: Embedded Windows PE resources (`RT_GROUP_ICON`, `RT_VERSION`, `asInvoker` manifest).
- `main_test.go`: Smoke/entry tests.

## Boundaries & Invariants
- Never embed UI layout or domain business logic here; delegate to `pkg/ui` and domain packages under `pkg/`.
- Must remain compatible with `-ldflags="-H=windowsgui"` builds on Windows.
