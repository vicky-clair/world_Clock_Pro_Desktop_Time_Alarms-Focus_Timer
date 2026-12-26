# 隐私政策 (Privacy Policy) — 小瑞综合时钟桌面 (Xiaoru Integrated Clock Desktop)

> **使用说明**：Microsoft Store 上架时，若应用声明不收集个人数据或需要在「提交 -> 应用属性 -> 隐私策略 URL」中提供链接，您可以直接将本文件托管在 GitHub Pages / Gitee Pages / 个人网站上，并将其公开 URL 填入微软合作伙伴中心。

---

## 简体中文版：小瑞综合时钟桌面 隐私政策

**生效日期：2026年11月6日**  
**最后更新：2026年12月26日**

感谢您使用 **小瑞综合时钟桌面（英文名：Xiaoru Integrated Clock Desktop / 日文名：小瑞総合時計デスクトップ）**（以下简称“本应用”）。我们高度重视您的隐私保护。本隐私政策旨在清晰说明本应用如何处理您的数据。

### 1. 我们不收集任何个人身份信息
本应用是一款**本地优先（Local-First）的桌面工具软件**：
* 我们**不会**向开发者服务器收集、上传、存储或分享您的姓名、电子邮件地址、电话号码、设备标识符、使用行为或任何其他个人身份信息。
* 本应用**不包含**任何第三方广告 SDK、行为追踪器或遥测分析代码。
* 本应用无需注册账号即可完整使用全部功能。

### 2. 本地数据存储与配置
为了保存您的个性化设置（例如：添加的世界时钟城市列表、闹钟设置、主题配色、语言偏好以及所选本地壁纸的文件路径），本应用仅在您的 Windows 设备本地用户配置目录（`%APPDATA%\XiaoruIntegratedClockDesktop` 或应用沙盒本地目录）中读写配置文件（`settings.json`）。
* 上述数据完全保存在您的本地计算机上，绝不会离开您的设备。
* 您可以随时通过卸载本应用或删除本地配置文件夹来彻底清除这些数据。

### 3. 本地图片与文件夹访问权限说明
当您使用“本地壁纸”或“壁纸轮播图”功能时：
* 本应用仅在您主动通过系统文件选择器挑选图片/文件夹、或主动将图片拖入应用窗口时，读取您所选定的本地图像文件（`.png`、`.jpg`、`.jpeg`、`.bmp`）用于在本地屏幕渲染背景。
* 本应用**不会**在后台扫描您未授权的其他磁盘目录，也**不会**将您的任何照片或文件上传至任何服务器。

### 4. 网络连接与可选只读公共 API 说明
本应用的核心功能（主时钟、公历/农历双历、节日节气、世界时钟、闹钟、自定义倒计时、秒表、番茄钟、睡眠模式、本地壁纸轮播）均可在**完全离线**环境下正常运行。

在联网环境下，为了提供增强展示信息，本应用会仅通过加密 **HTTPS** 协议（禁用 HTTPS 降级重定向）向以下第三方公开接口发起**只读查询**，且开发者不会记录或中转任何请求：
* **公网 IP 所在国家显示**（`https://ipwho.is/`）：用于查询当前网络的国家/地区与城市天气参考坐标，结果仅缓存在本地内存中。
* **城市实时天气查询**（`https://api.open-meteo.com`）：仅发送您所查看城市的经纬度坐标以获取温度、湿度与风速（每 6 小时更新一次）。
* **历史上的今天资讯**（`https://baike.baidu.com` / `https://*.wikipedia.org`）：仅按当日月日（`MM-DD`）拉取公开历史事件，离线时自动回退至内置精选历史库。

若您的设备处于离线状态或上述服务不可达，应用会自动退避并回退至本地离线兜底数据，不影响任何核心功能使用。

### 5. 隐私政策的变更
如果我们对本隐私政策进行任何更新，我们将在本页面发布最新版本并更新顶部的“最后更新”日期。

### 6. 联系我们
如果您对本隐私政策或本应用的数据保护有任何疑问，请通过 Microsoft Store 应用页面上的开发者支持联系方式与我们取得联系。

---

## English Version: Xiaoru Integrated Clock Desktop Privacy Policy

**Effective Date: November 6, 2026**  
**Last Updated: December 26, 2026**

Thank you for using **Xiaoru Integrated Clock Desktop** ("the Application"). We respect and protect your privacy. This Privacy Policy explains how the Application handles your information.

### 1. Zero Personal Data Collection
**Xiaoru Integrated Clock Desktop** is a **local-first desktop utility**:
* We **do not** collect, transmit, store, or share any personal data, device identifiers, usage telemetry, or account credentials on any developer servers.
* The Application contains **no** third-party advertising SDKs, analytics trackers, or profiling scripts.
* No user account or sign-in is required to use any feature of the Application.

### 2. Local Preferences Storage
To remember your user preferences (such as your selected world clock cities, alarms, visual theme, language setting, and local wallpaper file paths), the Application stores a lightweight configuration file (`settings.json`) strictly inside your local Windows user configuration directory (`%APPDATA%\XiaoruIntegratedClockDesktop` / local package storage).
* All configuration data remains 100% on your local device.
* You can delete this data at any time by resetting or uninstalling the Application.

### 3. Local Photo & Folder Access
When you use the Custom Wallpaper or Wallpaper Carousel feature:
* The Application only reads the image files (`.png`, `.jpg`, `.jpeg`, `.bmp`) or photo folders that you explicitly select via the Windows file/folder dialog or drag-and-drop into the Application window.
* Your photos are decoded solely in local memory for on-screen background rendering and are **never** uploaded, copied, or transmitted anywhere.

### 4. Offline Operation & Optional Read-Only HTTPS Requests
All core features of **Xiaoru Integrated Clock Desktop** (Clocks, Dual Calendars, Holidays, World Clocks, Alarms, Timers, Stopwatch, Pomodoro Tracker, Sleep Mode, and Wallpaper Carousel) operate completely offline.

When an internet connection is available, the Application may perform **read-only HTTPS requests** (with HTTPS downgrade redirects blocked) to the following public third-party APIs strictly to display enrichment data, with zero developer telemetry or intermediary servers:
* **IP Country Badge** (`https://ipwho.is/`): looks up your network's country/region and coarse coordinates for local weather; cached in local memory only.
* **Live Weather** (`https://api.open-meteo.com`): sends only the latitude/longitude of displayed cities to retrieve temperature, humidity, and wind speed (refreshed every 6 hours).
* **On This Day in History** (`https://baike.baidu.com` / `https://*.wikipedia.org`): fetches public historical events by calendar date (`MM-DD`), falling back to the built-in offline archive when unreachable.

### 5. Contact Us
If you have any questions about this Privacy Policy, please contact us via the Publisher Support link on the Microsoft Store listing page.
