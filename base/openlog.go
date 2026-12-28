package base

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

func OpenLog() error {
	p := LogPath()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", strings.ReplaceAll(p, "/", `\`))
	case "darwin":
		cmd = exec.Command("open", p)
	default:
		cmd = exec.Command("xdg-open", p)
	}
	if err := cmd.Start(); err != nil {
		return errors.New("无法打开日志: " + err.Error())
	}
	return nil
}
