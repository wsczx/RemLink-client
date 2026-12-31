package main

import (
	"fmt"

	"remlink-client/app"
	_ "remlink-client/base"
	"remlink-client/platform"
)

func main() {
	a := app.New()
	if err := a.Init(); err != nil {
		platform.ReportStartupError("初始化失败: ", err)
		fmt.Println("error:", err)
		return
	}
	if err := a.Start(); err != nil {
		platform.ReportStartupError("启动失败: ", err)
		fmt.Println("error:", err)
	}
}
