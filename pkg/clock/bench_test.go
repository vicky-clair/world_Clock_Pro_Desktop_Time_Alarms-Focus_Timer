package clock

import (
	"testing"
	"time"
)

func BenchmarkFormatTime(b *testing.B) {
	now := time.Now()
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_, _ = FormatTime(now, true, true)
	}
}
