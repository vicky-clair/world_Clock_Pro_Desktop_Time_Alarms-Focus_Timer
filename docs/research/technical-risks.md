# Technical Risk Register — 小瑞综合时钟桌面 (EGM Phase 2)

> **Governance Mode**: EGM Mode B — Phase 2 Technical Risk Assessment  
> **Snapshot Date**: 2026-12-26

---

## Risk Matrix (`RISK-001` ~ `RISK-010`)

| Risk ID | Severity | Category | Evidence (`file:line` / Artifact) | Impact | Concrete Mitigation |
| :--- | :---: | :--- | :--- | :--- | :--- |
| `RISK-001` | **High** | Security / Commercial ToS | `pkg/iploc/iploc.go:207,229` (`http://ip-api.com/json/`, unbounded `io.ReadAll(resp.Body)`) | 1) Plaintext HTTP allows MITM JSON spoofing & violates HTTPS-only store policies.<br>2) `ip-api.com` free tier prohibits commercial use.<br>3) Unbounded `io.ReadAll` allows memory amplification on malicious/corrupt response. | Migrate to an HTTPS commercial-safe IP geolocation endpoint (with fallback) and wrap `resp.Body` with `io.LimitReader(resp.Body, 64*1024)` in Phase 8. |
| `RISK-002` | **Medium** | Commercial ToS | `pkg/weather/weather.go:218` (`https://api.open-meteo.com/v1/forecast`) | Open-Meteo free tier is licensed for non-commercial use; high-volume commercial Store distribution could breach ToS. | Review Open-Meteo commercial tier or configure an alternate commercial-licensed weather provider before scaling paid Pro subscriptions. |
| `RISK-003` | **High** | Privacy & Store Compliance | `docs/PRIVACY_POLICY.md` vs. `pkg/iploc`, `pkg/weather`, `pkg/rss` | Privacy policy claims zero external IP/network usage, contradicting actual optional API calls; risk of Microsoft Store certification rejection. | Update `docs/PRIVACY_POLICY.md` to transparently disclose optional read-only third-party API calls (`OQ-005`, approved). |
| `RISK-004` | **Medium** | Build / Code Hygiene | `pkg/rss/rss.go:13` (`import "testing"`) | Pulls Go `testing` package & `-test.*` global flags into production binary. | Refactor `pkg/rss/rss.go` to remove `"testing"` import (`OQ-007`, approved). |
| `RISK-005` | **Medium** | Installer Licensing | `packaging/innosetup/build_installer.ps1` (Inno Setup `6.7.3` prints `Non-commercial use only`) | Commercial distribution of `_Setup.exe` built by a non-commercial Inno Setup edition could violate installer license terms. | Verify Inno Setup 6.7.x license terms or prefer WiX v4.0.5 `.msi` / Microsoft Store MSIX for commercial releases. |
| `RISK-006` | **Medium** | Trust & AV Heuristics | `build_windows.ps1` (local self-signed cert) + Windows `Run` registry write | Unsigned / self-signed Go binaries writing `HKCU\...\Run` trigger SmartScreen and heuristic AV alerts (e.g., Kaspersky `VHO:HackTool.Win64.Convagent.gen`). | Use Microsoft Store MSIX signing (or commercial EV cert) for public release (`OQ-006`); keep symbols/BuildID intact; never enable Themida by default. |
| `RISK-007` | **Medium** | Security Audit Gap | Host environment (`govulncheck` not installed) | Dependency/stdlib CVEs are currently `Unverified`. | Install & run `govulncheck ./...` during Phase 9/10 QA & Security Audit (or in CI). |
| `RISK-008` | **Low** | Dead Code / Maintenance Drift | `pkg/action/action.go` (unwired), `pkg/clock.ComputeAnalogGeometry`, `docs/MICROSOFT_STORE_LISTING.md` (outdated analog claim + duplicate section) | Increases maintenance burden and misleads Store reviewers or contributors. | Remove `pkg/action` (`OQ-002`), clean up analog remnants (`OQ-003`), fix `MICROSOFT_STORE_LISTING.md` (`OQ-005`), and archive legacy root docs (`OQ-008`). |
| `RISK-009` | **Low** | License Tamper Resistance | `pkg/license/license.go` (local JSON `settings.json` trial/plan state) | Technical users can edit local `settings.json` while WinRT Store IAP is deferred (`OQ-001`). | Acceptable for local/dev baseline; resolved permanently when real Microsoft Store `Windows.Services.Store` IAP is wired in the Store release milestone. |
| `RISK-010` | **Low** | Cross-Platform Gap | `pkg/audio/player_other.go`, `pkg/ui/window_other.go`, missing `assets/icon.icns`, unverified `build_macos.yml` | macOS/Linux builds currently lack audio playback, native topmost/edge-bar resize, and verified CI output. | Explicitly scoped as `Deferred / Experimental` (`OQ-004`) so Windows v1.0 release is unblocked. |
