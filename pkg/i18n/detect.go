package i18n

import (
	"strings"
	"sync"
)

var (
	sysLangOnce sync.Once
	sysLangVal  Language
)

// NormalizeLanguageTag 将操作系统语言标签（如 "zh-TW"、"zh-HK"、"zh-Hant"、"zh-CN"、"ja-JP"、"en-US"）
// 映射为应用支持的四国/四语代码（zh / zh-TW / ja / en）。
func NormalizeLanguageTag(tag string) Language {
	t := strings.ToLower(strings.TrimSpace(tag))
	t = strings.ReplaceAll(t, "_", "-")
	// 去除 POSIX 编码后缀（如 "zh_TW.UTF-8" -> "zh-tw"）
	if idx := strings.IndexByte(t, '.'); idx >= 0 {
		t = t[:idx]
	}
	if idx := strings.IndexByte(t, '@'); idx >= 0 {
		t = t[:idx]
	}
	switch {
	case t == "":
		return LangEN
	case strings.HasPrefix(t, "zh-tw"),
		strings.HasPrefix(t, "zh-hk"),
		strings.HasPrefix(t, "zh-mo"),
		strings.HasPrefix(t, "zh-hant"):
		return LangZHTW
	case strings.HasPrefix(t, "zh"):
		return LangZH
	case strings.HasPrefix(t, "ja"):
		return LangJA
	default:
		return LangEN
	}
}

// DetectSystemLanguage 自动检测当前操作系统的显示语言，并缓存结果（首次检测后 O(1) 零系统调用）。
func DetectSystemLanguage() Language {
	sysLangOnce.Do(func() {
		tag := platformDetectSystemLocaleTag()
		if tag == "" {
			sysLangVal = LangEN
			return
		}
		sysLangVal = NormalizeLanguageTag(tag)
	})
	return sysLangVal
}
