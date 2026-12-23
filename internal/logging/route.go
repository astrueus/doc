package logging

import (
	"fmt"
	"regexp"
	"strings"

	"go.uber.org/zap/zapcore"
)

var (
	levelNames = []string{"debug", "info", "warn", "error"}
	prefixOK   = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

// fileRoute 一个日志文件前缀及其接收的级别。
type fileRoute struct {
	Prefix string
	Levels map[string]bool
}

// parseRoutes 按 01 第 10–13 条解析分流配置。
func parseRoutes(split, merge string) ([]fileRoute, error) {
	splitLevels, err := parseLevelList(split)
	if err != nil {
		return nil, err
	}
	routes := make([]fileRoute, 0, 4)
	usedLevel := map[string]bool{}
	usedPrefix := map[string]bool{}
	for _, lv := range levelNames {
		if !splitLevels[lv] {
			continue
		}
		routes = append(routes, fileRoute{Prefix: lv, Levels: map[string]bool{lv: true}})
		usedLevel[lv] = true
		usedPrefix[lv] = true
	}

	merge = strings.TrimSpace(merge)
	if merge == "" {
		rest := map[string]bool{}
		for _, lv := range levelNames {
			if !usedLevel[lv] {
				rest[lv] = true
			}
		}
		if len(rest) > 0 {
			if usedPrefix["app"] {
				return nil, fmt.Errorf("log_file_merge 默认前缀 app 与 log_file_split 冲突")
			}
			routes = append(routes, fileRoute{Prefix: "app", Levels: rest})
		}
		return routes, nil
	}

	auto := 0
	for _, group := range strings.Split(merge, "|") {
		group = strings.TrimSpace(group)
		if group == "" {
			return nil, fmt.Errorf("log_file_merge 含空分组")
		}
		prefix, list := "", group
		if i := strings.Index(group, ":"); i >= 0 {
			prefix = strings.TrimSpace(group[:i])
			list = strings.TrimSpace(group[i+1:])
		}
		if prefix == "" {
			for {
				auto++
				if auto == 1 {
					prefix = "app"
				} else {
					prefix = fmt.Sprintf("app%d", auto)
				}
				if !usedPrefix[prefix] {
					break
				}
			}
		}
		if !prefixOK.MatchString(prefix) {
			return nil, fmt.Errorf("日志文件前缀非法: %s", prefix)
		}
		if usedPrefix[prefix] {
			return nil, fmt.Errorf("日志文件前缀重复: %s", prefix)
		}
		levels, err := parseLevelList(list)
		if err != nil {
			return nil, err
		}
		if len(levels) == 0 {
			return nil, fmt.Errorf("log_file_merge 分组 %s 没有级别", prefix)
		}
		for lv := range levels {
			if usedLevel[lv] {
				return nil, fmt.Errorf("日志级别重复分配: %s", lv)
			}
			usedLevel[lv] = true
		}
		usedPrefix[prefix] = true
		routes = append(routes, fileRoute{Prefix: prefix, Levels: levels})
	}
	return routes, nil
}

func parseLevelList(s string) (map[string]bool, error) {
	out := map[string]bool{}
	s = strings.TrimSpace(s)
	if s == "" {
		return out, nil
	}
	for _, part := range strings.Split(s, ",") {
		lv := strings.ToLower(strings.TrimSpace(part))
		if lv == "" {
			continue
		}
		ok := false
		for _, name := range levelNames {
			if lv == name {
				ok = true
				break
			}
		}
		if !ok {
			return nil, fmt.Errorf("未知日志级别: %s", part)
		}
		if out[lv] {
			return nil, fmt.Errorf("日志级别重复: %s", lv)
		}
		out[lv] = true
	}
	return out, nil
}

func levelName(l zapcore.Level) string {
	switch {
	case l <= zapcore.DebugLevel:
		return "debug"
	case l == zapcore.InfoLevel:
		return "info"
	case l == zapcore.WarnLevel:
		return "warn"
	default:
		return "error"
	}
}
