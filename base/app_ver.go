package base

// 链接期由构建脚本从 version 文件注入
var appVer = "0.0.0"

func Version() string {
	return appVer
}
