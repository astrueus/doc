package logging

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDailyWriterUsesLocalDateName(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.Local)
	w := newDailyWriter(dir, "app", 1024*1024)
	w.now = func() time.Time { return now }
	if _, err := w.Write([]byte("hello\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "app-2026-12-22.log")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected %s: %v", path, err)
	}
}

func TestDailyWriterRollsAtMidnight(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 22, 23, 59, 0, 0, time.Local)
	w := newDailyWriter(dir, "info", 1024*1024)
	w.now = func() time.Time { return now }
	if _, err := w.Write([]byte("day1\n")); err != nil {
		t.Fatal(err)
	}
	now = time.Date(2026, 12, 23, 0, 0, 1, 0, time.Local)
	if _, err := w.Write([]byte("day2\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "info-2026-12-22.log")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "info-2026-12-23.log")); err != nil {
		t.Fatal(err)
	}
}

func TestDailyWriterSizeSequence(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.Local)
	w := newDailyWriter(dir, "app", 8)
	w.now = func() time.Time { return now }
	if _, err := w.Write([]byte("12345678")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("abcd")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "app-2026-12-22.1.log")); err != nil {
		t.Fatalf("expected sequenced file: %v", err)
	}
	cur := filepath.Join(dir, "app-2026-12-22.log")
	st, err := os.Stat(cur)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() == 0 {
		t.Fatal("current file should keep writing without sequence suffix")
	}
}
