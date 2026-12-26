// Package clock 提供核心时间格式化以及整秒/整分精确重绘边界计算。
package clock

import (
	"time"
)

// ClockStyle 定义主时钟的渲染样式（当前统一为数字时钟）。
// ClockStyle defines how the clock is rendered.
type ClockStyle string

const (
	StyleDigital ClockStyle = "digital" // 数字时钟模式
)

// FormatTime 根据 24 小时制/12 小时制及是否显示秒数，使用栈上定长字节缓冲格式化给定时间（避免 fmt.Sprintf 逃逸分配）。
// FormatTime formats a time into hours, minutes, and optional seconds based on 24h/12h preference.
func FormatTime(t time.Time, is24H, showSeconds bool) (timeStr string, period string) {
	hour := t.Hour()
	minute := t.Minute()
	second := t.Second()

	if !is24H {
		period = "AM"
		if hour >= 12 {
			period = "PM"
		}
		hour = hour % 12
		if hour == 0 {
			hour = 12
		}
	}

	var buf [8]byte
	buf[0] = byte('0' + (hour/10)%10)
	buf[1] = byte('0' + hour%10)
	buf[2] = ':'
	buf[3] = byte('0' + (minute/10)%10)
	buf[4] = byte('0' + minute%10)
	if showSeconds {
		buf[5] = ':'
		buf[6] = byte('0' + (second/10)%10)
		buf[7] = byte('0' + second%10)
		return string(buf[:8]), period
	}
	return string(buf[:5]), period
}

// FormatDate 按照完整格式或简短格式输出英文日期字符串。
// FormatDate formats date according to full or short preference.
func FormatDate(t time.Time, full bool) string {
	if full {
		return t.Format("Monday, January 2, 2006")
	}
	return t.Format("Mon, Jan 2, 2006")
}

// NextBoundaryDelay 计算距离下一个整秒（若不显示秒数则为下一个整分）的精确等待时长。
// 用于遵守 Viva 框架的“空闲零重绘”准则，无需后台轮询定时器。
// NextBoundaryDelay computes the time duration until the next second (or next minute if seconds hidden).
func NextBoundaryDelay(now time.Time, showSeconds bool) time.Duration {
	if showSeconds {
		next := now.Truncate(time.Second).Add(time.Second)
		delay := next.Sub(now)
		if delay <= 0 {
			return 10 * time.Millisecond
		}
		return delay
	}
	next := now.Truncate(time.Minute).Add(time.Minute)
	delay := next.Sub(now)
	if delay <= 0 {
		return 100 * time.Millisecond
	}
	return delay
}
