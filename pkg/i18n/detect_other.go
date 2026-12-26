//go:build !windows

package i18n

import "os"

func platformDetectSystemLocaleTag() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(key); v != "" {
			return v
		}
	}
	return "en-US"
}
