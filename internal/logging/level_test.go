package logging

import (
	"testing"

	"go.uber.org/zap/zapcore"
)

func TestBeegoLevelMatchesZap(t *testing.T) {
	for _, in := range []string{"", "Error", "critical", "Warning", "warn", "Notice", "Info", "Informational", "Debug", "trace", "unknown"} {
		zl := parseLevel(in).(zapcore.Level)
		if got := mapBeegoLevel(BeegoLevel(in)); got != zl {
			t.Errorf("level %q: beego→zap %v, zap %v", in, got, zl)
		}
	}
}
