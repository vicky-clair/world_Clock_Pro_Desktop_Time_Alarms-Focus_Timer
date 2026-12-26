# AGENTS.md — Engineering & Governance Standards

This project is **小瑞综合时钟桌面 (Xiaoru Integrated Clock Desktop / 小瑞総合時計デスクトップ)**, a Go-first, GPU-native desktop application built on [Viva](https://github.com/vivaui/viva). All AI coding assistants (Gemini, Claude, Codex, GPT) MUST strictly follow these 20 sections.

---

## 1. Project Identity & Scope
- **Module**: `worldclock` (Go `1.26`, `github.com/vivaui/viva v0.2.4`).
- **Primary Platform (v1.0 GA)**: Windows 10/11 x64 (Direct3D 11 + DirectWrite).
- **Secondary Platforms**: macOS / Linux are `Deferred / Experimental` (`ADR-004`).
- **Canonical Knowledge Map**: Always consult [`docs/SITEMAP.md`](./docs/SITEMAP.md) and [`PROJECT-STATUS.md`](./PROJECT-STATUS.md) before making architectural assumptions.

## 2. Primary Coding Agent Role
- Owns planning, milestone execution (`M0` → `M1` → `M2`), targeted code/test edits, local verification (`gofmt`, `go vet`, `go test -race`, `go test -bench`), and structured handoffs.
- Never self-approves major dependency upgrades, destructive migrations, architecture changes, `git commit`, or `git push`.

## 3. Helper & Independent Review Agents
- **Independent Fresh-Context Reviewers** (Phase 4 & Phase 10): `egm-design`, `egm-codebase-details`, `egm-zoom-out`, `egm-comprehension` (read-only, zero code/doc edits).
- **Research Subagent**: Use `research` for broad read-only codebase surveys when needed; do targeted lookups directly.

## 4. EGM Governance Lifecycle (Mode B)
- Follows the 13-phase EGM lifecycle tracked in [`PROJECT-STATUS.md`](./PROJECT-STATUS.md).
- **Mandatory Milestone Gates**: Execute ONLY the explicitly approved milestone (`M0` → full verify → stop & wait → `M1` → full verify → stop & wait → `M2`).

## 5. Hard Red Lines (Non-Negotiable)
1. **Zero Fabricated Results**: Report every command strictly as `Passed`, `Failed`, `Blocked`, or `Not Run` with real command output. Never invent coverage percentages.
2. **Honest Statuses**: Never mark planned code fixes as `Resolved`; use `Accepted` (code pending) vs. `Resolved` (verified fixed).
3. **Protect Real Data**: Never run destructive tests against `%APPDATA%\XiaoruIntegratedClockDesktop\settings.json`; always use `t.TempDir()`.
4. **Approval Gates**: Never run `git commit`, `git push`, major dependency upgrades, or Store publishing without explicit user approval.
5. **No Production `"testing"` Imports**: Non-`_test.go` files MUST NEVER import `"testing"` (`ADR-003`).

## 6. Code Ownership: App vs. Viva Framework
Before building, sort each need into one of two kinds:
- **Application behavior**: protocols, storage, workflows, product screens (world clock, alarms, timers, weather, licensing). Stays in this repo.
- **Reusable desktop capability**: windows, input, text/IME, focus, layout, components, rendering, accessibility, headless control. Do not work around framework gaps with fragile hacks; keep OS escape hatches strictly isolated in `*_windows.go`.

## 7. Viva Rules That Review Rejects
- **No reflection, `map[string]any`, or dynamic property bags** in layout, input, scene, or render paths.
- **No goroutines, timers, or polling loops running while idle**. Idle windows draw nothing (`0%` CPU/GPU); schedule redraws strictly at second/minute boundaries or active stopwatch/slide deadlines via `canvas.RequestFrameIn(delay)`.
- **No per-paint allocations** for layout/components or repeated `time.AfterFunc` timers (`SchedulePreciseWake` must deduplicate by target timestamp).
- **Never number hit targets by hand** — all identities live in `pkg/ui/ids.go` (`ui.Tree`).
- **Do not add shipping dependencies** without measuring stripped binary size, startup, and idle memory.
- **Do not claim "zero allocation", "fast", or "light"** without reproducible `go test -bench` evidence.

## 8. How a Viva Screen Is Written
- **Painting is the UI**: `cfg.Paint` declares the screen with value types on every redraw and keeps no layout cache.
- **Stable IDs**: `tree.Feature("name")` per area, `tree.ID(feature, "control")` per control.
- **Handle clicks where declared**: `f.Button(id, label).Clicked()` is true for the one paint delivering the click; mutate state only then.
- **Layout with `flex` inside `flex.View.Draw`**: Prefer small structs or chainable options over long positional argument lists.

## 9. Concurrency & Win32 `OnWake` Boundary (`ADR-001`)
- All `AppState` mutations and `flex.View.Draw` passes run on Viva's locked UI thread.
- **Never call Win32 `SetWindowPos` or `ShowWindow` synchronously inside `Paint` or `flex.View.Draw`** (causes synchronous `WM_SIZE` reentrancy panic). Queue mutations under `AppState.wakeMu` and execute them in `cfg.OnWake` (`AppState.ProcessPendingWake()`).
- Drag-triggered Edge Bar shrinks must terminate Windows' modal `SC_MOVE` loop via `WM_CANCELMODE` + `ReleaseCapture()` and cancel any pending 45ms verify timer on `ExitEdgeBar`/`OnClosed`.

## 10. Module Boundaries & Layering
- **L0 (`cmd/worldclock`)**: Entrypoint, CWD normalization, single-instance lock, system tray. No UI layout logic.
- **L1 (`pkg/ui`)**: Declarative views, `AppState`, themes, fonts, Win32 window/autostart adapters.
- **L2 (`pkg/storage`)**: JSON persistence (`Store.Get` deep copy, `Store.GetPrefs` zero-alloc scalars, zero-diff skip). No `pkg/ui` or network imports.
- **L3 (Domain `pkg/*`)**: Pure domain & optional network/audio services. Never import `pkg/ui` or `pkg/storage`.

## 11. Data Integrity & Persistence Contract (`GF-001`)
- Persist `settings.json` and `settings.json.bak` via atomic temp-file + `Sync()` + `Close()` + `os.Rename`.
- Never advance `lastSaved` when disk writes fail; never overwrite a valid `.bak` with a corrupt primary file during `Load()` recovery.
- Automatic wallpaper slideshow rotation must perform zero disk writes.

## 12. External Network & Security Policy (`ADR-002`)
- Core features must work 100% offline.
- Every optional outbound client (`pkg/iploc`, `pkg/weather`, `pkg/rss`) MUST use:
  1. A dedicated `*http.Client` (never `http.DefaultClient`),
  2. `https://` exclusively + `CheckRedirect` blocking HTTPS→HTTP downgrades,
  3. Explicit per-request `context.WithTimeout`,
  4. `io.LimitReader` response caps (`64 KiB` / `1 MiB` / `2 MiB`),
  5. Exponential failure backoff (`5m → 15m → 60m`) to prevent offline retry storms.

## 13. Localization & Typography Standards
- All user-visible strings must be added synchronously across `LangZH`, `LangEN`, and `LangJA` in `pkg/i18n/i18n.go`.
- System font selection must filter symbol/vertical fonts (`FilterReadableSystemFonts`) and fall back safely across PCs (`ResolveSafeFontFamily`).

## 14. Licensing, Privacy & Store Compliance (`ADR-004`)
- `docs/PRIVACY_POLICY.md` must accurately disclose optional read-only HTTPS calls with zero developer tracking.
- Dev-only license unlock controls (`ActivateFullTest`/`ResetToTrial`) must be stripped from `-tags store` builds before Microsoft Store submission.
- Clock-rollback detection (>1h) must apply consistently across trial and paid local plans.

## 15. Headless Verification Workflow (No Real Windows)
Do not open a real OS window unless the user explicitly agrees. Verify in order of cost:
1. **`app.Driver` Go tests** (`pkg/ui/app_test.go`): tests real `Paint`, input router, hit targets, and focus rules without OS windows.
2. **Headless line protocol** (`-tags vivahead`, `VIVA_HEADLESS=1` with throwaway `HOME`).
3. **Real windows**: only for platform-specific items (IME, focus loss, high-DPI, modal drag loop); report explicitly what was not tested on a real desktop.

## 16. Mandatory Pre-Completion Verification Commands
Before completing any code milestone:
```powershell
gofmt -w cmd pkg
go vet ./...
go test -race ./... -count=1
go test -run '^$' -bench . -benchmem ./pkg/ui ./pkg/wallpaper
```
Inspect `git diff --stat` to confirm zero unintended changes to `go.mod`, `go.sum`, or installer manifests.

## 17. Packaging & Build Hygiene
- Default Windows build: `powershell -NoProfile -ExecutionPolicy Bypass -File .\build_windows.ps1` (preserves Go symbols/BuildID + embeds `.syso` + Authenticode signs to minimize AV false positives).
- Full Windows installers: `packaging\build_all_packages.ps1` (WiX v4.0.5 `.msi` + Inno Setup `_Setup.exe`). Never commit `dist/` or binaries.
- Keep Themida (`packaging/themida/`) strictly opt-in due to AV heuristic risks.

## 18. Git & Branching Discipline
- Prefer focused commits per milestone (`M0`, `M1`, `M2`) only after explicit user approval.
- Never run destructive git commands (`reset --hard`, `push --force`, `clean -fd`) without explicit authorization.

## 19. Standard Milestone Handoff Template
Every Phase 8 milestone report MUST include:
1. **Completed `TASK-ID`s & Modified Files** (clickable `file:///` links + `git diff --stat`).
2. **Real Verification Table** (`gofmt`, `go vet`, `go test -race`, `go test -bench`, `build_windows.ps1` — strictly `Passed` / `Failed` / `Blocked` / `Not Run`).
3. **Untested Real-Desktop Items & Remaining Risks**.
4. **Explicit Stop Gate** requesting approval before the next milestone.

## 20. Reference Index
- Viva Guides: <https://vivaui.dev/en/docs/>
- Local Viva Skill: `.agents/skills/building-with-viva/SKILL.md`
- Architecture & ADRs: [`docs/architecture/system-architecture.md`](./docs/architecture/system-architecture.md), [`docs/architecture/module-boundaries.md`](./docs/architecture/module-boundaries.md), `docs/adr/ADR-001..004`
- Roadmap & Tasks: [`docs/development/milestones.md`](./docs/development/milestones.md), [`docs/development/task-breakdown.md`](./docs/development/task-breakdown.md)
