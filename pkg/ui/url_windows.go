//go:build windows

package ui

import (
	"os/exec"
	"strings"
)

// openExternalURL 在 Windows 上使用系统默认浏览器安全打开外部 HTTPS 链接（单元测试环境下自动跳过）。
func openExternalURL(rawURL string) {
	if isTestBinary() || !strings.HasPrefix(rawURL, "https://") {
		return
	}
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL).Start()
}
