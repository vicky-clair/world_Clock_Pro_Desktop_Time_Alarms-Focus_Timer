//go:build !store

package ui

// allowDevLicenseControls 在默认开发/本地构建中允许展示“切换完整测试版 / 重置 7 天试用”调试按钮；
// 在 Microsoft Store 正式上架构建（-tags store）中自动关闭。
const allowDevLicenseControls = true
