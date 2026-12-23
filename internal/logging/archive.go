package logging

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

var logFileName = regexp.MustCompile(`^.+-(\d{4}-\d{2}-\d{2})(?:\.\d+)?\.log$`)
var zipFileName = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})\.zip$`)

// archiveLogs 把早于 compressBefore 的按日 .log 打成 YYYY-mm-dd.zip，并删除早于 keepBefore 的 zip 或 .log。
// compressAfterDays 为 0 时不压缩，过期 .log 直接按 keepBefore 删除。
func archiveLogs(dir string, now time.Time, compressAfterDays, maxDays int) error {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	keepBefore := today.AddDate(0, 0, -maxDays)
	compressBefore := today
	if compressAfterDays > 0 {
		compressBefore = today.AddDate(0, 0, -compressAfterDays)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	byDay := map[string][]string{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if m := logFileName.FindStringSubmatch(name); m != nil {
			byDay[m[1]] = append(byDay[m[1]], name)
			continue
		}
		if m := zipFileName.FindStringSubmatch(name); m != nil {
			day, err := time.ParseInLocation("2006-01-02", m[1], now.Location())
			if err == nil && day.Before(keepBefore) {
				_ = os.Remove(filepath.Join(dir, name))
			}
		}
	}
	for dayStr, names := range byDay {
		day, err := time.ParseInLocation("2006-01-02", dayStr, now.Location())
		if err != nil || !day.Before(today) {
			continue
		}
		if day.Before(keepBefore) {
			for _, name := range names {
				_ = os.Remove(filepath.Join(dir, name))
			}
			_ = os.Remove(filepath.Join(dir, dayStr+".zip"))
			continue
		}
		if compressAfterDays > 0 && day.Before(compressBefore) {
			if err := zipDay(dir, dayStr, names); err != nil {
				return err
			}
		}
	}
	return nil
}

func zipDay(dir, day string, names []string) error {
	final := filepath.Join(dir, day+".zip")
	tmp := final + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	if _, err := os.Stat(final); err == nil {
		if err := copyZipEntries(final, zw, names); err != nil {
			_ = zw.Close()
			_ = f.Close()
			_ = os.Remove(tmp)
			return err
		}
	}
	for _, name := range names {
		if err := addZipFile(zw, filepath.Join(dir, name), name); err != nil {
			_ = zw.Close()
			_ = f.Close()
			_ = os.Remove(tmp)
			return err
		}
	}
	if err := zw.Close(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, final); err != nil {
		_ = os.Remove(final)
		if err2 := os.Rename(tmp, final); err2 != nil {
			_ = os.Remove(tmp)
			return err2
		}
	}
	for _, name := range names {
		_ = os.Remove(filepath.Join(dir, name))
	}
	return nil
}

func copyZipEntries(src string, zw *zip.Writer, skip []string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	skipSet := map[string]bool{}
	for _, name := range skip {
		skipSet[name] = true
	}
	for _, f := range r.File {
		if skipSet[f.Name] {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := zw.Create(f.Name)
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

func addZipFile(zw *zip.Writer, path, name string) error {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return err
}

// startArchiveLoop 启动后先归档一次，再等到下一个本地零点后每天跑一次。
// 返回的 stop 可重复调用。归档失败只打 stderr，不影响继续写日志。
func startArchiveLoop(dir string, compressAfter, maxDays int) func() {
	stop := make(chan struct{})
	var once sync.Once
	go func() {
		run := func() {
			if err := archiveLogs(dir, time.Now(), compressAfter, maxDays); err != nil {
				fmt.Fprintf(os.Stderr, "archive logs: %v\n", err)
			}
		}
		run()
		for {
			now := time.Now()
			next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 1, 0, now.Location())
			timer := time.NewTimer(time.Until(next))
			select {
			case <-stop:
				timer.Stop()
				return
			case <-timer.C:
				run()
			}
		}
	}()
	return func() {
		once.Do(func() { close(stop) })
	}
}
