//go:build windows

package i18n

import (
	"strings"
	"syscall"
	"unsafe"
)

var (
	kernel32DLL                  = syscall.NewLazyDLL("kernel32.dll")
	procGetUserDefaultUILanguage = kernel32DLL.NewProc("GetUserDefaultUILanguage")
	procGetUserDefaultLocaleName = kernel32DLL.NewProc("GetUserDefaultLocaleName")
)

// platformDetectSystemLocaleTag 优先读取 Windows 显示语言 (GetUserDefaultUILanguage，兼容 Windows 7/8/10/11)，
// 再回退读取用户区域格式 (GetUserDefaultLocaleName)，精准区分简体中文、繁体中文、日语与英语。
func platformDetectSystemLocaleTag() string {
	if procGetUserDefaultUILanguage.Find() == nil {
		langID, _, _ := procGetUserDefaultUILanguage.Call()
		switch uint16(langID) {
		case 0x0404, 0x0C04, 0x1404: // zh-TW, zh-HK, zh-MO
			return "zh-TW"
		case 0x0804, 0x1004: // zh-CN, zh-SG
			return "zh-CN"
		case 0x0411: // ja-JP
			return "ja-JP"
		default:
			primary := uint16(langID) & 0x03FF
			switch primary {
			case 0x04: // LANG_CHINESE
				return "zh-CN"
			case 0x11: // LANG_JAPANESE
				return "ja-JP"
			case 0x09: // LANG_ENGLISH
				return "en-US"
			}
		}
	}

	if procGetUserDefaultLocaleName.Find() == nil {
		var buf [85]uint16
		ret, _, _ := procGetUserDefaultLocaleName.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if ret > 0 {
			return strings.TrimSpace(syscall.UTF16ToString(buf[:]))
		}
	}
	return "en-US"
}
