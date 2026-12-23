package logging

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeLog(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestArchiveLogsZipsOldDay(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.Local)
	writeLog(t, dir, "app-2026-12-10.log", "old")
	writeLog(t, dir, "error-2026-12-10.1.log", "old-err")
	writeLog(t, dir, "app-2026-12-22.log", "today")

	if err := archiveLogs(dir, now, 7, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "app-2026-12-10.log")); !os.IsNotExist(err) {
		t.Fatal("old log should be removed after zip")
	}
	if _, err := os.Stat(filepath.Join(dir, "error-2026-12-10.1.log")); !os.IsNotExist(err) {
		t.Fatal("old sequenced log should be removed after zip")
	}
	zr, err := zip.OpenReader(filepath.Join(dir, "2026-12-10.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	if !names["app-2026-12-10.log"] || !names["error-2026-12-10.1.log"] {
		t.Fatalf("zip names = %v", names)
	}
	if _, err := os.Stat(filepath.Join(dir, "app-2026-12-22.log")); err != nil {
		t.Fatal("today's file must stay")
	}
}

func TestArchiveLogsDeletesExpiredZip(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.Local)
	if err := os.WriteFile(filepath.Join(dir, "2026-11-01.zip"), []byte("zip"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := archiveLogs(dir, now, 7, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "2026-11-01.zip")); !os.IsNotExist(err) {
		t.Fatal("expired zip should be deleted")
	}
}

func TestArchiveLogsNoCompressDeletesExpiredLog(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.Local)
	writeLog(t, dir, "app-2026-11-01.log", "expired")
	writeLog(t, dir, "app-2026-12-10.log", "keep")
	writeLog(t, dir, "app-2026-12-22.log", "today")

	if err := archiveLogs(dir, now, 0, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "2026-11-01.zip")); !os.IsNotExist(err) {
		t.Fatal("compressAfter=0 should not create zip")
	}
	if _, err := os.Stat(filepath.Join(dir, "app-2026-11-01.log")); !os.IsNotExist(err) {
		t.Fatal("expired log should be deleted")
	}
	if _, err := os.Stat(filepath.Join(dir, "app-2026-12-10.log")); err != nil {
		t.Fatal("log within maxDays should stay when not compressing")
	}
	if _, err := os.Stat(filepath.Join(dir, "app-2026-12-22.log")); err != nil {
		t.Fatal("today's file must stay")
	}
}
