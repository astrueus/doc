package logging

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"git.itopcms.com/astrueus/doc/internal/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Options 配置 NewLogger。
type Options struct {
	// SuppressConsole 跳过 stderr 控制台 core（MCP stdio 用）。
	SuppressConsole bool
	// LogDir 为按日期日志文件所在目录（由调用方解析好）。
	LogDir string
}

var (
	fileMu      sync.Mutex
	curWriters  []*dailyWriter
	prevWriters []*dailyWriter
	curStop     func()
	prevStop    func()
)

func trackWriters(ws []*dailyWriter, stop func()) {
	fileMu.Lock()
	defer fileMu.Unlock()
	if curWriters != nil || curStop != nil {
		prevWriters, prevStop = curWriters, curStop
	}
	curWriters, curStop = ws, stop
}

// CloseReplaced 关闭被替换掉的写入器，并停止旧的归档协程。
// 须在 zap 与 beego 适配器都切换完成之后调用。
func CloseReplaced() {
	fileMu.Lock()
	old, stop := prevWriters, prevStop
	prevWriters, prevStop = nil, nil
	fileMu.Unlock()
	if stop != nil {
		stop()
	}
	for _, w := range old {
		_ = w.Close()
	}
}

// NewLogger 按分流结果构建多个按日期写入的 zap logger。
// 文件格式跟随 sec.Format（默认 json），写入前剥离 ANSI。
// 启用控制台时输出到 stderr 并保留颜色，绝不写 stdout。
func NewLogger(sec config.LogSection, opts Options) (*zap.Logger, error) {
	dir := opts.LogDir
	if dir == "" {
		dir = sec.Path
	}
	if dir == "" {
		dir = "./runtime/logs"
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	routes, err := parseRoutes(sec.FileSplit, sec.FileMerge)
	if err != nil {
		return nil, err
	}

	maxSizeMB := 100
	if sec.MaxSize > 0 {
		if sec.MaxSize >= 1024*1024 {
			maxSizeMB = sec.MaxSize / (1024 * 1024)
			if maxSizeMB < 1 {
				maxSizeMB = 1
			}
		} else {
			maxSizeMB = sec.MaxSize
		}
	}
	maxBytes := int64(maxSizeMB) * 1024 * 1024
	minLevel := parseLevel(sec.Level)
	fileEncoder := buildFileEncoder(sec.Format)

	writers := make([]*dailyWriter, 0, len(routes))
	cores := make([]zapcore.Core, 0, len(routes)+1)
	for _, rt := range routes {
		w := newDailyWriter(dir, rt.Prefix, maxBytes)
		writers = append(writers, w)
		levels := rt.Levels
		enabler := zap.LevelEnablerFunc(func(l zapcore.Level) bool {
			return minLevel.Enabled(l) && levels[levelName(l)]
		})
		cores = append(cores, stripANSICore{Core: zapcore.NewCore(fileEncoder, zapcore.AddSync(w), enabler)})
	}
	if !opts.SuppressConsole {
		cores = append(cores, zapcore.NewCore(buildConsoleEncoder(true), zapcore.AddSync(os.Stderr), minLevel))
	}

	maxDays := sec.MaxDays
	if maxDays <= 0 {
		maxDays = 30
	}
	stop := startArchiveLoop(dir, sec.CompressAfter, maxDays)
	trackWriters(writers, stop)

	// caller 由 beego LogMsg（shim）提供，不用 zap 栈，避免误导为 shim 路径。
	logger := zap.New(zapcore.NewTee(cores...), zap.AddStacktrace(zapcore.DPanicLevel))
	return logger, nil
}

func buildFileEncoder(format string) zapcore.Encoder {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "console" {
		return buildConsoleEncoder(false)
	}
	cfg := zap.NewProductionEncoderConfig()
	cfg.EncodeTime = zapcore.ISO8601TimeEncoder
	cfg.CallerKey = "" // shim 已把 [file:line] 写入 msg
	return zapcore.NewJSONEncoder(cfg)
}

func buildConsoleEncoder(color bool) zapcore.Encoder {
	cfg := zapcore.EncoderConfig{
		TimeKey:          "ts",
		LevelKey:         "level",
		NameKey:          "logger",
		CallerKey:        "", // shim 已把 [file:line] 写入 msg
		MessageKey:       "msg",
		StacktraceKey:    "stacktrace",
		LineEnding:       zapcore.DefaultLineEnding,
		EncodeTime:       beegoTimeEncoder,
		EncodeDuration:   zapcore.StringDurationEncoder,
		ConsoleSeparator: " ",
	}
	if color {
		cfg.EncodeLevel = coloredBeegoLevelEncoder
	} else {
		cfg.EncodeLevel = beegoLevelEncoder
	}
	return zapcore.NewConsoleEncoder(cfg)
}

func levelTag(l zapcore.Level) string {
	switch l {
	case zapcore.DebugLevel:
		return "[D]"
	case zapcore.InfoLevel:
		return "[I]"
	case zapcore.WarnLevel:
		return "[W]"
	case zapcore.ErrorLevel:
		return "[E]"
	case zapcore.DPanicLevel, zapcore.PanicLevel, zapcore.FatalLevel:
		return "[F]"
	default:
		return "[I]"
	}
}

func beegoLevelEncoder(l zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(levelTag(l))
}

// coloredBeegoLevelEncoder 对齐 beego/core/logs 控制台 brush 色码：
// Emergency 1;37, Alert 1;36, Critical 1;35, Error 1;31, Warning 1;33,
// Notice 1;32, Informational 1;34, Debug 1;44。
func coloredBeegoLevelEncoder(l zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	var color string
	switch l {
	case zapcore.DebugLevel:
		color = "\x1b[1;44m" // Debug — background blue
	case zapcore.InfoLevel:
		color = "\x1b[1;34m" // Informational — blue
	case zapcore.WarnLevel:
		color = "\x1b[1;33m" // Warning — yellow
	case zapcore.ErrorLevel:
		color = "\x1b[1;31m" // Error — red
	case zapcore.DPanicLevel, zapcore.PanicLevel:
		color = "\x1b[1;35m" // Critical — magenta
	case zapcore.FatalLevel:
		color = "\x1b[1;37m" // Emergency — white
	default:
		color = "\x1b[1;34m"
	}
	enc.AppendString(color + levelTag(l) + "\x1b[0m")
}

func beegoTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("2006/01/02 15:04:05.000"))
}

func parseLevel(level string) zapcore.LevelEnabler {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "emergency", "alert", "critical", "error":
		return zapcore.ErrorLevel
	case "warning", "warn":
		return zapcore.WarnLevel
	case "notice", "informational", "info":
		return zapcore.InfoLevel
	case "debug", "trace":
		return zapcore.DebugLevel
	default:
		return zapcore.InfoLevel
	}
}
