package base

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

func OpenLog() error {
	p := LogPath()
	if runtime.GOOS == "windows" {
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", strings.ReplaceAll(p, "/", `\`)).Start()
	}
	if err := exec.Command("xdg-open", p).Start(); err != nil {
		return errors.New("无法打开日志: " + err.Error())
	}
	return nil
}
