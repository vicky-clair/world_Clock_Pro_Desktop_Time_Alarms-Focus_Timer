# `packaging/` — Multi-Format Distribution & Installer Contract

## Responsibility
Provides reproducible build scripts and installer definitions for Windows distribution and macOS App Bundle scaffolding.

## Subdirectories & Scripts
- `build_all_packages.ps1`: Orchestrates Windows portable EXE/ZIP (`../build_windows.ps1`), WiX v4 `.msi`, and Inno Setup 6 `_Setup.exe` into `dist/` (gitignored).
- `wix/`: WiX Toolset v4 definition (`package.wxs`, `WixUI_InstallDir`, `Codepage="936"`) and `build_msi.ps1`.
- `innosetup/`: Inno Setup 6 wizard script (`installer.iss`, bundled `ChineseSimplified.isl`, path/shortcut/autostart/launch-on-finish) and `build_installer.ps1`.
- `themida/`: Manual PE protection helper (`protect_themida.ps1`) and AV false-positive risk guide (`README_THEMIDA.md`). Not included in automated release builds.
- `macos/`: `Info.plist`, `entitlements.plist` (App Sandbox), and `build_macos.sh` universal binary script (paired with `.github/workflows/build_macos.yml`). **Status: Unverified on real macOS; `assets/icon.icns` not yet present.**

## Boundaries & Invariants
- Never commit compiled binaries (`.exe`, `.msi`, `.zip`, `.dmg`, `.pkg`) to Git.
- Any modification to Windows installer metadata (`AppId`, `UpgradeCode`, `Version`) must stay synchronized across `viva.toml`, `wix/package.wxs`, and `innosetup/installer.iss`.
