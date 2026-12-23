package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"git.itopcms.com/astrueus/doc/internal/config"
)

func TestNewLoggerWritesDailyAppFile(t *testing.T) {
	dir := t.TempDir()
	sec := config.LogSection{Level: "Info", Format: "json", MaxDays: 30}
	logger, err := NewLogger(sec, Options{SuppressConsole: true, LogDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("hello-daily")
	_ = logger.Sync()

	day := time.Now().Format("2006-01-02")
	path := filepath.Join(dir, "app-"+day+".log")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "hello-daily") {
		t.Fatalf("log body = %s", body)
	}
	if _, err := os.Stat(filepath.Join(dir, "log.log")); !os.IsNotExist(err) {
		t.Fatal("should not create log.log")
	}

	_, err = NewLogger(sec, Options{SuppressConsole: true, LogDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	CloseReplaced()
}

func TestNewLoggerSplitError(t *testing.T) {
	dir := t.TempDir()
	sec := config.LogSection{Level: "Debug", Format: "json", FileSplit: "error", MaxDays: 30}
	logger, err := NewLogger(sec, Options{SuppressConsole: true, LogDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("info-line")
	logger.Error("error-line")
	_ = logger.Sync()

	day := time.Now().Format("2006-01-02")
	appBody, err := os.ReadFile(filepath.Join(dir, "app-"+day+".log"))
	if err != nil {
		t.Fatal(err)
	}
	errBody, err := os.ReadFile(filepath.Join(dir, "error-"+day+".log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(appBody), "info-line") || strings.Contains(string(appBody), "error-line") {
		t.Fatalf("app log = %s", appBody)
	}
	if !strings.Contains(string(errBody), "error-line") || strings.Contains(string(errBody), "info-line") {
		t.Fatalf("error log = %s", errBody)
	}

	_, err = NewLogger(sec, Options{SuppressConsole: true, LogDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	CloseReplaced()
}

func TestNewLoggerRejectsBadRoutes(t *testing.T) {
	dir := t.TempDir()
	sec := config.LogSection{FileSplit: "fatal"}
	if _, err := NewLogger(sec, Options{SuppressConsole: true, LogDir: dir}); err == nil {
		t.Fatal("want error for unknown split level")
	}
}
