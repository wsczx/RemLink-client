//go:build linux && !android

package base

import (
	"os"
	"path/filepath"
	"strings"
)

const desktopName = "remlink-client.desktop"

func desktopPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, "autostart")
	if err := os.MkdirAll(p, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(p, desktopName), nil
}

func GetAutostart() (bool, error) {
	p, err := desktopPath()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(p)
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

func SetAutostart(on bool) error {
	p, err := desktopPath()
	if err != nil {
		return err
	}
	if !on {
		if err := os.Remove(p); os.IsNotExist(err) {
			return nil
		} else {
			return err
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.Abs(exe); err != nil {
		return err
	}
	content := "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=RemLink Client\n" +
		"Comment=RemLink secure remote access\n" +
		"Exec=" + quoteDesktopExec(exe) + "\n" +
		"Terminal=false\n" +
		"X-GNOME-Autostart-enabled=true\n"
	if err := writeFileAtomic(p, []byte(content), 0o600); err != nil {
		return err
	}
	Info("开机自启已启用（XDG autostart）")
	return nil
}

func quoteDesktopExec(exe string) string {
	if strings.ContainsAny(exe, " \t\"\\") {
		return `"` + strings.ReplaceAll(exe, `"`, `\"`) + `"`
	}
	return exe
}

func AutostartMode() string {
	if on, err := GetAutostart(); err == nil && on {
		return "xdg"
	}
	return ""
}
