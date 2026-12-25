package main

import (
	"fmt"

	"remlink-client/app"
	_ "remlink-client/base"
)

func main() {
	a := app.New()
	if err := a.Init(); err != nil {
		fmt.Println("error:", err)
		return
	}
	if err := a.Start(); err != nil {
		fmt.Println("error:", err)
	}
}
