package base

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
