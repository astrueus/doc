package logging

import (
	"os"

	"github.com/beego/beego/v2/core/logs"
)

// Flush 排空 beego 异步队列，把剩余日志写到 zap。进程退出前调用。
func Flush() {
	logs.GetBeeLogger().Flush()
}

// Exit 先 Flush 再退出进程，用于记录致命错误之后。
func Exit(code int) {
	Flush()
	os.Exit(code)
}
