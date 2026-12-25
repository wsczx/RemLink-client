// Package base 提供客户端自有的基础设施
package base

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	logOnce sync.Once
	logOut  io.Writer
	logPath string
)

// 返回统一日志输出，供底层协议库复用同一落盘文件
func LogWriter() io.Writer {
	initLog()
	return logOut
}

// 返回客户端诊断日志文件路径
func LogPath() string {
	initLog()
	return logPath
}

// 返回诊断日志末尾 n 行（供界面直接查看）
func LogTail(n int) string {
	data, err := os.ReadFile(LogPath())
	if err != nil {
		return "读取日志失败: " + err.Error()
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if n <= 0 || n > len(lines) {
		n = len(lines)
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}

func initLog() {
	logOnce.Do(func() {
		dir, err := os.UserCacheDir()
		if err != nil || dir == "" {
			dir = os.TempDir()
		}
		logPath = filepath.Join(dir, "remlink-client.log")
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			logOut = os.Stderr
			return
		}
		logOut = f
	})
}

// 启动带 panic 兜底的 goroutine：后台任务 panic 无法被调用方 recover
func SafeGo(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				Error("后台任务 panic:", r)
			}
		}()
		fn()
	}()
}
