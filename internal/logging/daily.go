package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// dailyWriter 写入 {dir}/{prefix}-{YYYY-mm-dd}.log。
// 跨天换文件；同一天超过 maxBytes 时，把当前文件改名为下一个空闲序号。
type dailyWriter struct {
	mu       sync.Mutex
	dir      string
	prefix   string
	maxBytes int64
	day      string
	file     *os.File
	size     int64
	now      func() time.Time
}

func newDailyWriter(dir, prefix string, maxBytes int64) *dailyWriter {
	return &dailyWriter{dir: dir, prefix: prefix, maxBytes: maxBytes, now: time.Now}
}

func (w *dailyWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	day := w.now().Format("2006-01-02")
	if w.file == nil || day != w.day {
		if err := w.open(day); err != nil {
			return 0, err
		}
	}
	if w.maxBytes > 0 && w.size > 0 && w.size+int64(len(p)) > w.maxBytes {
		if err := w.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *dailyWriter) open(day string) error {
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}
	if err := os.MkdirAll(w.dir, 0755); err != nil {
		return err
	}
	path := filepath.Join(w.dir, w.prefix+"-"+day+".log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	w.file, w.day, w.size = f, day, st.Size()
	return nil
}

func (w *dailyWriter) rotate() error {
	if err := w.file.Close(); err != nil {
		return err
	}
	w.file = nil
	src := filepath.Join(w.dir, w.prefix+"-"+w.day+".log")
	for i := 1; ; i++ {
		dst := filepath.Join(w.dir, fmt.Sprintf("%s-%s.%d.log", w.prefix, w.day, i))
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		if err := os.Rename(src, dst); err != nil {
			return err
		}
		break
	}
	return w.open(w.day)
}

// Sync 把已写入内容刷到磁盘，供 zap WriteSyncer 使用。
func (w *dailyWriter) Sync() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	return w.file.Sync()
}

func (w *dailyWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}
