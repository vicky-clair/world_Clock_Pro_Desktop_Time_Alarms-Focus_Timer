//go:build store

package ui

// allowDevLicenseControls 在 Microsoft Store 正式构建（-tags store）中禁用所有本地测试解锁与试用重置按钮。
const allowDevLicenseControls = false
