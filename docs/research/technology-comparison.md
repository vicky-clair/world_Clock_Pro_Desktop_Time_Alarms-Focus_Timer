# Technology Comparison — 小瑞综合时钟桌面 (EGM Phase 2)

> **Governance Mode**: EGM Mode B — Phase 2 Key Decision Comparisons (≥2 Options per Decision)  
> **Snapshot Date**: 2026-12-26

---

## Decision 1: Desktop UI Framework
| Criterion | Option A: `Viva` (Go + D3D11/DirectWrite) *(Current)* | Option B: Electron / Tauri (WebView) | Option C: Fyne / Gio (Go) |
| :--- | :--- | :--- | :--- |
| **Idle CPU / RAM** | `0%` idle redraw, ~13 MiB single binary, minimal RAM | High RAM (Electron) or WebView2 runtime dependency (Tauri) | Low-medium; Fyne lacks DWrite fallback & Win32 native polish |
| **Headless UI Testing** | Built-in `app.Driver` millisecond snapshot tests | Playwright / WebDriver (heavy, flaky) | Basic driver support |
| **Ecosystem Maturity** | Early (`v0.2.4`), requires Win32 escape hatches for topmost/edge-bar | Mature | Mature |
| **Recommendation** | **Keep Option A (Viva)** — core differentiator already proven across 17 tested packages | Reject (violates zero-WebView architecture) | Reject (high rewrite cost, no clear gain) |

---

## Decision 2: Public IP Geolocation Transport & Provider (`RISK-001`)
| Criterion | Option A: Keep `http://ip-api.com/json/` *(Current)* | Option B: HTTPS Commercial-Safe Provider (e.g., `https://api.ip.sb/geoip`, `https://ipwho.is/`, or `https://ipinfo.io/json`) + `io.LimitReader` | Option C: Local-Only OS Timezone/Region (Disable IP Lookup by Default) |
| :--- | :--- | :--- | :--- |
| **Transport Security** | Plaintext HTTP (MITM / tampering risk; fails Store/ATS HTTPS policy) | Full TLS HTTPS + bounded response (`64 KiB`) | No outbound traffic |
| **Commercial License** | Free HTTP tier prohibits commercial use | Commercial-friendly free tiers / clear upgrade path (verify provider ToS before switch) | Zero third-party dependency |
| **User Feature Parity** | Shows full IP + country/region/city | Preserves full IP + country/region/city + coords | Loses public IP display |
| **Recommendation** | **Replace before commercial release** | **Recommended (Option B)** with fallback chain & `io.LimitReader(64 KiB)` | Optional toggle for privacy-conscious users |

---

## Decision 3: Windows Installer & Distribution Format
| Criterion | Option A: Inno Setup 6 (`_Setup.exe`) + WiX v4 (`.msi`) *(Current)* | Option B: Microsoft Store MSIX (`MakeAppx` + Partner Center) | Option C: Portable ZIP Only |
| :--- | :--- | :--- | :--- |
| **User UX** | Familiar Chinese wizard (path, shortcut, autostart, launch) + enterprise MSI | One-click Store install, automatic updates, trusted Microsoft signing | Zero install, but poor discoverability & SmartScreen warnings |
| **Code Signing Cost** | Requires commercial OV/EV cert for SmartScreen-free web distribution | Signed by Microsoft Store at zero extra CA cost | Same as Option A |
| **License / Compliance** | Note: verify Inno Setup 6.7.3 commercial terms | Native Store compliance | Clean |
| **Recommendation** | **Keep Option A for direct/enterprise distribution** | **Adopt Option B for public Microsoft Store launch (`OQ-006`)** | Keep as secondary portable artifact |

---

## Decision 4: Win32 Native Window Mutation Scheduling (Edge Bar / Topmost / Show)
| Criterion | Option A: Synchronous `SetWindowPos` inside `Paint` *(Previous Buggy Design)* | Option B: Deferred `OnWake` Queue (`ProcessPendingWake`) + `WM_CANCELMODE` *(Current Fixed Design)* | Option C: Separate Helper Process / Sub-window |
| :--- | :--- | :--- | :--- |
| **Reentrancy Safety** | Crashes (`WM_SIZE` re-enters `flex.View.Draw`, truncating `f.nodes`) | **100% safe** — executes strictly outside `Paint` / `flex.View.Draw` | Complex IPC, over-engineered |
| **Drag-Loop Compatibility** | Can conflict with `state.sizing` | Cleanly exits modal `SC_MOVE` via `WM_CANCELMODE` + 45ms one-shot verify | Overkill |
| **Recommendation** | Rejected (proven crash) | **Keep Option B** (verified by unit tests & real desktop test) | Reject |

---

## Decision 5: Code Protection vs. Antivirus Trust
| Criterion | Option A: Clean Go Build + `.syso` PE Resources + Authenticode Signing *(Current Default)* | Option B: Themida PE Packing (`packaging/themida/`) |
| :--- | :--- | :--- |
| **AV False-Positive Rate** | Low (symbol table & BuildID preserved, standard manifest) | **Very High** (`Heur.Packer.Themida` / `VHO:HackTool` heuristic quarantine) |
| **Go Runtime Stability** | 100% stable | High crash risk (`0xC0000005`) if aggressive VM/anti-debug enabled on Go runtime |
| **Reverse Engineering Deterrence** | Standard native binary | Strong obfuscation |
| **Recommendation** | **Keep Option A as default release pipeline** | Keep Option B strictly opt-in / documented only |
