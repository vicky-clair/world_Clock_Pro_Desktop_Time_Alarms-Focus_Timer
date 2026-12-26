# Release Notes — 小瑞综合时钟桌面 (Xiaoru Integrated Clock Desktop) v1.0.0

> **Release Date**: 2026-12-26  
> **Primary Platform**: Windows 10 (1809+) / Windows 11 x64  
> **Architecture**: Go 1.26 + Viva v0.2.4 (Direct3D 11 + DirectWrite, zero WebView/Electron)

---

## Highlights (简体中文)

- **原生 GPU 渲染与零空转节律**：全界面由 Viva GPU 引擎绘制，空闲零轮询；仅在毫秒级秒表运行时启用 `40ms` 高频刷新，倒计时与番茄钟严格按整秒边界唤醒，兼顾流畅与极低功耗。
- **主时钟双历、节日与公网 IP 国家**：支持阳历/农历双历（1900–2050）、二十四节气、全球主要国家节日、公网 IP 所在国家显示（全链路 HTTPS `ipwho.is` + 中/日/英本地化）以及顶/底状态栏一键隐藏。
- **全球 193 国世界时钟**：支持中/英/日名称、ISO 代码与 IANA 时区实时搜索、大洲筛选、防重复添加提醒与当地天气/节日同步。
- **悬浮时钟 & 屏幕边缘自动收缩状态条**：支持自由切换顶/中/底排版悬浮窗与靠边自动收缩为紧凑状态条；所有 Win32 窗口缩放与关闭动作统一延迟至 `OnWake` 执行，彻底杜绝绘制帧重入闪退。
- **数据安全与离线韧性**：`settings.json` 与 `.bak` 全面升级为同目录临时文件 + `Sync()` + `Close()` + 原子重命名落盘，损坏自愈期间严格保护有效 `.bak`；全部外部 API 均强制 HTTPS、防降级重定向、响应体硬上限与指数退避。
- **倒计时、闹钟、番茄钟、助眠白噪音与高性能壁纸轮播**：支持纯 Go 程序化合成音频、海量本地图片单帧按需 1080p 降采样轮播（零后台写盘），以及托盘最小化后的精准后台定时唤醒。

---

## Highlights (English)

- **GPU-Native, Zero-Idle-Polling Desktop Architecture**: Built on Go 1.26 and Viva `v0.2.4` (Direct3D 11 + DirectWrite) with zero WebView/Electron overhead. Restricts `40ms` redraws strictly to active stopwatch sessions while aligning clocks, countdowns, and Pomodoro timers to exact second boundaries.
- **Hardened Persistence & Offline Resilience**: Atomic temp-file + `Sync()` + `os.Rename` writes for `settings.json` and `.bak` with corruption recovery that preserves valid backups. All optional external APIs (`ipwho.is`, Open-Meteo, Baidu Baike / Wikipedia) enforce HTTPS-only redirects, response size limits, and failure backoff.
- **Complete Time & Focus Suite**: Dual Gregorian/Lunar calendar, 193-country searchable world clock, deferred-`OnWake` Edge Bar auto-shrink, Popout mini-clock, multi-timers, stopwatch, Pomodoro tracker, procedural pure-Go audio alarms & ambient sleep soundscapes, and zero-write-overhead local photo wallpaper carousel.
- **Clean Packaging & Compliance**: Native Windows `.syso` PE resources, Authenticode signing, updated transparent Privacy Policy, and `-tags store` build gate isolating developer test controls.
