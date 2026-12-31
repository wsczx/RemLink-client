// Package base 提供客户端自有的基础设施
package base

import (
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

// 相当于枚举，只有小于设置级别的日志才会输出，不区分大小写
// < Info < Warn < Error < Fatal
const (
	_Debug = iota
	_Info
	_Warn
	_Error
	_Fatal
)

var (
	logMu      sync.RWMutex
	baseWriter *logWriter
	baseLogger *log.Logger
	baseLevel  atomic.Int32
	levels     = map[int]string{
		_Debug: "Debug",
		_Info:  "Info",
		_Warn:  "Warn",
		_Error: "Error",
		_Fatal: "Fatal",
	}

	logName   = "vpnagent.log"
	logOutput io.Writer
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
		if err != nil || dir == "" || os.MkdirAll(dir, 0o700) != nil {
			dir = os.TempDir()
		}
		logPath = filepath.Join(dir, "remlink-client.log")
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			logOut = os.Stderr
			return
		}
		logOut = f
	})
}

// 将底层日志导向外部提供的输出（如客户端统一日志文件）
func SetLogOutput(w io.Writer) {
	logMu.Lock()
	defer logMu.Unlock()
	logOutput = w
}

func IsDebug() bool {
	return baseLevel.Load() <= _Debug
}

type logWriter struct {
	UseStdout bool
	FileName  string
	File      *os.File
	NowDate   string
}

// 由 initLog() 中的 log.New 注册调用
func (lw *logWriter) Write(p []byte) (n int, err error) {
	return lw.File.Write(p)
}

// 创建新文件
func (lw *logWriter) newFile() {
	if lw.UseStdout {
		lw.File = os.Stdout
		return
	}
	if Cfg.LogPath() != "" {
		err := os.MkdirAll(Cfg.LogPath(), 0o700)
		if err != nil {
			lw.File = os.Stdout
			Error(err)
			return
		}
	}
	// 客户端不需要内容追加，每次重启客户端或者配置更改重新生成干净日志，即使 root 权限，os.OpenFile 也不能打开其它用户文件，但能删除！
	_ = os.Remove(lw.FileName)
	f, err := os.OpenFile(lw.FileName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		lw.File = os.Stdout
		Error(err)
		return
	}
	lw.File = f
}

func InitLog() {
	logMu.Lock()
	defer logMu.Unlock()
	baseLevel.Store(int32(logLevel2Int(Cfg.LogLevel())))
	if logOutput != nil {
		baseLogger = log.New(logOutput, "", log.LstdFlags|log.Lshortfile)
		return
	}
	baseWriter = &logWriter{
		UseStdout: Cfg.LogPath() == "",
		FileName:  path.Join(Cfg.LogPath(), logName),
	}
	baseWriter.newFile()
	baseLogger = log.New(baseWriter, "", log.LstdFlags|log.Lshortfile)
}

func SetLogLevel(level string) {
	baseLevel.Store(int32(logLevel2Int(level)))
	Cfg.SetLogLevel(level)
}

func logLevel2Int(l string) int {
	lvl := _Info
	for k, v := range levels {
		if strings.EqualFold(strings.ToLower(l), strings.ToLower(v)) {
			lvl = k
		}
	}
	return lvl
}

func output(l int, s ...any) {
	logMu.RLock()
	logger := baseLogger
	logMu.RUnlock()
	if logger == nil {
		logMu.Lock()
		if baseLogger == nil {
			baseLogger = log.New(LogWriter(), "", log.LstdFlags|log.Lshortfile)
		}
		logger = baseLogger
		logMu.Unlock()
	}
	lvl := fmt.Sprintf("[%s] ", levels[l])
	_ = logger.Output(3, lvl+fmt.Sprintln(s...))
}

func enabled(l int) bool { return int(baseLevel.Load()) <= l }

func Debug(v ...any) {
	if enabled(_Debug) {
		output(_Debug, v...)
	}
}

func Info(v ...any) {
	if enabled(_Info) {
		output(_Info, v...)
	}
}

func Warn(v ...any) {
	if enabled(_Warn) {
		output(_Warn, v...)
	}
}

func Error(v ...any) {
	if enabled(_Error) {
		output(_Error, v...)
	}
}

func Fatal(v ...any) {
	if enabled(_Fatal) {
		output(_Fatal, v...)
	}
	os.Exit(1)
}
